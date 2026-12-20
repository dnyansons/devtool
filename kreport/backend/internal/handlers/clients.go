package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"kreport/internal/auth"
	"kreport/internal/db"
	"kreport/internal/httputil"
	"kreport/internal/models"
)

type ClientsHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type ClientInput struct {
	Name         string `json:"name"`
	Mobile       string `json:"mobile"`
	AltMobile    string `json:"alt_mobile"`
	Email        string `json:"email"`
	AadharNumber string `json:"aadhar_number"`
	PANNumber    string `json:"pan_number"`
	DOB          string `json:"dob"`
	Gender       string `json:"gender"`
	GuardianName string `json:"guardian_name"`
	Occupation   string `json:"occupation"`
	Address      string `json:"address"`
	City         string `json:"city"`
	State        string `json:"state"`
	Pincode      string `json:"pincode"`
	ReferenceBy  string `json:"reference_by"`
	Notes        string `json:"notes"`
}

var panRegex = regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`)

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func NormalizeAndValidateClientInput(req ClientInput) (ClientInput, string) {
	req.Name = strings.TrimSpace(req.Name)
	req.Mobile = strings.TrimSpace(req.Mobile)
	req.AltMobile = strings.TrimSpace(req.AltMobile)
	req.Email = strings.TrimSpace(req.Email)
	req.AadharNumber = digitsOnly(req.AadharNumber)
	req.PANNumber = strings.ToUpper(strings.TrimSpace(req.PANNumber))
	req.DOB = strings.TrimSpace(req.DOB)
	req.Gender = strings.TrimSpace(req.Gender)
	req.GuardianName = strings.TrimSpace(req.GuardianName)
	req.Occupation = strings.TrimSpace(req.Occupation)
	req.Address = strings.TrimSpace(req.Address)
	req.City = strings.TrimSpace(req.City)
	req.State = strings.TrimSpace(req.State)
	req.Pincode = digitsOnly(req.Pincode)
	req.ReferenceBy = strings.TrimSpace(req.ReferenceBy)
	req.Notes = strings.TrimSpace(req.Notes)

	if req.Name == "" {
		return req, "Client name is required"
	}
	mobDigits := digitsOnly(req.Mobile)
	if len(mobDigits) < 10 {
		return req, "Valid 10-digit mobile number is required"
	}
	if len(mobDigits) == 12 && strings.HasPrefix(mobDigits, "91") {
		mobDigits = mobDigits[2:]
	}
	req.Mobile = mobDigits

	if req.AltMobile != "" {
		altDigits := digitsOnly(req.AltMobile)
		if len(altDigits) < 10 {
			return req, "Alternate mobile must be at least 10 digits"
		}
		if len(altDigits) == 12 && strings.HasPrefix(altDigits, "91") {
			altDigits = altDigits[2:]
		}
		req.AltMobile = altDigits
	}

	if req.Email != "" && (!strings.Contains(req.Email, "@") || !strings.Contains(req.Email, ".")) {
		return req, "Please enter a valid email address"
	}
	if req.AadharNumber != "" && len(req.AadharNumber) != 12 {
		return req, "Aadhaar number must be exactly 12 digits"
	}
	if req.PANNumber != "" && !panRegex.MatchString(req.PANNumber) {
		return req, "PAN number must be 10 characters (e.g. ABCDE1234F)"
	}
	if req.Pincode != "" && len(req.Pincode) != 6 {
		return req, "Pincode must be 6 digits"
	}
	return req, ""
}

// CreateClientTx inserts a new client inside an existing transaction and returns the persisted record.
func CreateClientTx(tx *sql.Tx, req ClientInput, now time.Time) (models.Client, int, string, string) {
	clean, errMsg := NormalizeAndValidateClientInput(req)
	if errMsg != "" {
		return models.Client{}, http.StatusBadRequest, "VALIDATION_ERROR", errMsg
	}

	if clean.AadharNumber != "" {
		var existingID int64
		if err := tx.QueryRow(`SELECT id FROM clients WHERE aadhar_number = ? LIMIT 1`, clean.AadharNumber).Scan(&existingID); err == nil && existingID > 0 {
			return models.Client{}, http.StatusConflict, "DUPLICATE_AADHAAR", "A client with this Aadhaar number already exists"
		}
	}

	var maxID int64
	_ = tx.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM clients`).Scan(&maxID)
	code := fmt.Sprintf("CL-%04d", maxID+1)
	ts := db.FormatTime(now)

	res, err := tx.Exec(`
		INSERT INTO clients (
			client_code, name, mobile, alt_mobile, email, aadhar_number, pan_number,
			dob, gender, guardian_name, occupation, address, city, state, pincode,
			reference_by, notes, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, clean.Name, clean.Mobile, clean.AltMobile, clean.Email, clean.AadharNumber, clean.PANNumber,
		clean.DOB, clean.Gender, clean.GuardianName, clean.Occupation, clean.Address, clean.City, clean.State, clean.Pincode,
		clean.ReferenceBy, clean.Notes, ts, ts,
	)
	if err != nil {
		return models.Client{}, http.StatusInternalServerError, "DB_ERROR", "Could not create client"
	}
	id, _ := res.LastInsertId()

	return models.Client{
		ID:           id,
		ClientCode:   code,
		Name:         clean.Name,
		Mobile:       clean.Mobile,
		AltMobile:    clean.AltMobile,
		Email:        clean.Email,
		AadharNumber: clean.AadharNumber,
		PANNumber:    clean.PANNumber,
		DOB:          clean.DOB,
		Gender:       clean.Gender,
		GuardianName: clean.GuardianName,
		Occupation:   clean.Occupation,
		Address:      clean.Address,
		City:         clean.City,
		State:        clean.State,
		Pincode:      clean.Pincode,
		ReferenceBy:  clean.ReferenceBy,
		Notes:        clean.Notes,
		CreatedAt:    now.UTC(),
		UpdatedAt:    now.UTC(),
	}, http.StatusCreated, "", ""
}

func (h *ClientsHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := h.DB.Query(`
		SELECT
			c.id, c.client_code, c.name, c.mobile, c.alt_mobile, c.email,
			c.aadhar_number, c.pan_number, c.dob, c.gender, c.guardian_name,
			c.occupation, c.address, c.city, c.state, c.pincode,
			c.reference_by, c.notes, c.created_at, c.updated_at,
			(SELECT COUNT(*) FROM data_entries e WHERE e.client_id = c.id) AS entry_count,
			(SELECT COUNT(*) FROM bills b WHERE b.client_id = c.id AND b.payment_status != 'void') AS bill_count,
			(SELECT COALESCE(SUM(total_amount), 0) FROM bills b WHERE b.client_id = c.id AND b.payment_status != 'void') AS total_billed,
			(SELECT COALESCE(SUM(paid_amount), 0) FROM bills b WHERE b.client_id = c.id AND b.payment_status != 'void') AS total_paid
		FROM clients c
		ORDER BY c.id DESC`,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load clients")
		return
	}
	defer rows.Close()

	list := []models.Client{}
	ql := strings.ToLower(q)
	qDigits := digitsOnly(q)
	for rows.Next() {
		var c models.Client
		var createdAt, updatedAt string
		if err := rows.Scan(
			&c.ID, &c.ClientCode, &c.Name, &c.Mobile, &c.AltMobile, &c.Email,
			&c.AadharNumber, &c.PANNumber, &c.DOB, &c.Gender, &c.GuardianName,
			&c.Occupation, &c.Address, &c.City, &c.State, &c.Pincode,
			&c.ReferenceBy, &c.Notes, &createdAt, &updatedAt,
			&c.EntryCount, &c.BillCount, &c.TotalBilled, &c.TotalPaid,
		); err != nil {
			continue
		}
		c.CreatedAt = db.ParseTime(createdAt)
		c.UpdatedAt = db.ParseTime(updatedAt)

		if ql != "" {
			matches := strings.Contains(strings.ToLower(c.Name), ql) ||
				strings.Contains(strings.ToLower(c.ClientCode), ql) ||
				strings.Contains(strings.ToLower(c.Email), ql) ||
				strings.Contains(strings.ToLower(c.Address), ql) ||
				strings.Contains(strings.ToLower(c.City), ql) ||
				strings.Contains(strings.ToLower(c.PANNumber), ql) ||
				(qDigits != "" && (strings.Contains(c.Mobile, qDigits) || strings.Contains(c.AltMobile, qDigits) || strings.Contains(c.AadharNumber, qDigits)))
			if !matches {
				continue
			}
		}
		list = append(list, c)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"clients": list})
}

func (h *ClientsHandler) Create(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req ClientInput
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	client, status, code, msg := CreateClientTx(tx, req, h.Now())
	if code != "" {
		httputil.WriteError(w, status, code, msg)
		return
	}
	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save client")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{"client": client})
}

func (h *ClientsHandler) Detail(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	client, err := loadClientByID(h.DB, id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Client not found")
		return
	}

	entries, _ := loadEntries(h.DB, entryFilter{ClientID: id, Limit: 50})
	bills, _ := loadBills(h.DB, billFilter{ClientID: id, Limit: 50})
	feedbacks, _ := loadFeedbacks(h.DB, feedbackFilter{ClientID: id, Limit: 20})

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"client":    client,
		"entries":   entries,
		"bills":     bills,
		"feedbacks": feedbacks,
	})
}

func (h *ClientsHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req ClientInput
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	clean, errMsg := NormalizeAndValidateClientInput(req)
	if errMsg != "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", errMsg)
		return
	}

	if clean.AadharNumber != "" {
		var existingID int64
		if err := h.DB.QueryRow(`SELECT id FROM clients WHERE aadhar_number = ? AND id != ? LIMIT 1`, clean.AadharNumber, id).Scan(&existingID); err == nil && existingID > 0 {
			httputil.WriteError(w, http.StatusConflict, "DUPLICATE_AADHAAR", "Another client already uses this Aadhaar number")
			return
		}
	}

	ts := db.FormatTime(h.Now())
	res, err := h.DB.Exec(`
		UPDATE clients
		SET name = ?, mobile = ?, alt_mobile = ?, email = ?, aadhar_number = ?, pan_number = ?,
			dob = ?, gender = ?, guardian_name = ?, occupation = ?, address = ?, city = ?, state = ?,
			pincode = ?, reference_by = ?, notes = ?, updated_at = ?
		WHERE id = ?`,
		clean.Name, clean.Mobile, clean.AltMobile, clean.Email, clean.AadharNumber, clean.PANNumber,
		clean.DOB, clean.Gender, clean.GuardianName, clean.Occupation, clean.Address, clean.City, clean.State,
		clean.Pincode, clean.ReferenceBy, clean.Notes, ts, id,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update client")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Client not found")
		return
	}
	client, _ := loadClientByID(h.DB, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"client": client})
}

func (h *ClientsHandler) Delete(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var billCnt, entryCnt int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM bills WHERE client_id = ?`, id).Scan(&billCnt)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM data_entries WHERE client_id = ?`, id).Scan(&entryCnt)
	if billCnt > 0 || entryCnt > 0 {
		httputil.WriteError(w, http.StatusConflict, "CLIENT_IN_USE", "Cannot delete a client with existing entries or bills")
		return
	}
	res, err := h.DB.Exec(`DELETE FROM clients WHERE id = ?`, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete client")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Client not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func loadClientByID(conn *sql.DB, id int64) (models.Client, error) {
	var c models.Client
	var createdAt, updatedAt string
	err := conn.QueryRow(`
		SELECT
			c.id, c.client_code, c.name, c.mobile, c.alt_mobile, c.email,
			c.aadhar_number, c.pan_number, c.dob, c.gender, c.guardian_name,
			c.occupation, c.address, c.city, c.state, c.pincode,
			c.reference_by, c.notes, c.created_at, c.updated_at,
			(SELECT COUNT(*) FROM data_entries e WHERE e.client_id = c.id) AS entry_count,
			(SELECT COUNT(*) FROM bills b WHERE b.client_id = c.id AND b.payment_status != 'void') AS bill_count,
			(SELECT COALESCE(SUM(total_amount), 0) FROM bills b WHERE b.client_id = c.id AND b.payment_status != 'void') AS total_billed,
			(SELECT COALESCE(SUM(paid_amount), 0) FROM bills b WHERE b.client_id = c.id AND b.payment_status != 'void') AS total_paid
		FROM clients c WHERE c.id = ?`, id,
	).Scan(
		&c.ID, &c.ClientCode, &c.Name, &c.Mobile, &c.AltMobile, &c.Email,
		&c.AadharNumber, &c.PANNumber, &c.DOB, &c.Gender, &c.GuardianName,
		&c.Occupation, &c.Address, &c.City, &c.State, &c.Pincode,
		&c.ReferenceBy, &c.Notes, &createdAt, &updatedAt,
		&c.EntryCount, &c.BillCount, &c.TotalBilled, &c.TotalPaid,
	)
	if err != nil {
		return c, err
	}
	c.CreatedAt = db.ParseTime(createdAt)
	c.UpdatedAt = db.ParseTime(updatedAt)
	return c, nil
}
