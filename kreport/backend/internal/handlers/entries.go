package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"kreport/internal/auth"
	"kreport/internal/db"
	"kreport/internal/httputil"
	"kreport/internal/models"
)

type EntriesHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type entryFilter struct {
	ClientID int64
	Status   string
	From     string
	To       string
	Query    string
	Limit    int
}

type entryLineInput struct {
	ServiceID    *int64  `json:"service_id"`
	ServiceName  string  `json:"service_name"`
	Quantity     int     `json:"quantity"`
	UnitCharges  float64 `json:"unit_charges"`
	ExtraCharges float64 `json:"extra_charges"`
	ReferenceNo  string  `json:"reference_no"`
	Status       string  `json:"status"`
	Remarks      string  `json:"remarks"`
}

type batchEntryReq struct {
	EntryDate      string           `json:"entry_date"`
	ClientID       *int64           `json:"client_id"`
	NewClient      *ClientInput     `json:"new_client"`
	Items          []entryLineInput `json:"items"`
	CreateBill     bool             `json:"create_bill"`
	DiscountAmount float64          `json:"discount_amount"`
	TaxPct         float64          `json:"tax_pct"`
	PaidAmount     float64          `json:"paid_amount"`
	PaymentMethod  string           `json:"payment_method"`
	BillNotes      string           `json:"bill_notes"`
}

type updateEntryReq struct {
	EntryDate    string  `json:"entry_date"`
	ServiceName  string  `json:"service_name"`
	Quantity     int     `json:"quantity"`
	UnitCharges  float64 `json:"unit_charges"`
	ExtraCharges float64 `json:"extra_charges"`
	ReferenceNo  string  `json:"reference_no"`
	Status       string  `json:"status"`
	Remarks      string  `json:"remarks"`
}

type statusPatchReq struct {
	Status string `json:"status"`
}

var validEntryStatuses = map[string]bool{
	"pending":     true,
	"in_progress": true,
	"completed":   true,
	"delivered":   true,
	"cancelled":   true,
}

func (h *EntriesHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	filter := entryFilter{
		Status: strings.TrimSpace(r.URL.Query().Get("status")),
		From:   strings.TrimSpace(r.URL.Query().Get("from")),
		To:     strings.TrimSpace(r.URL.Query().Get("to")),
		Query:  strings.TrimSpace(r.URL.Query().Get("q")),
		Limit:  200,
	}
	entries, err := loadEntries(h.DB, filter)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load data entries")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"entries": entries})
}

func (h *EntriesHandler) CreateBatch(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req batchEntryReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	if len(req.Items) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "At least one service entry line is required")
		return
	}

	now := h.Now()
	entryDate := strings.TrimSpace(req.EntryDate)
	if entryDate == "" {
		entryDate = now.Format("2006-01-02")
	}
	ts := db.FormatTime(now)

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var client models.Client
	if req.ClientID != nil && *req.ClientID > 0 {
		err := tx.QueryRow(`SELECT id, client_code, name, mobile, email, aadhar_number, address FROM clients WHERE id = ?`, *req.ClientID).
			Scan(&client.ID, &client.ClientCode, &client.Name, &client.Mobile, &client.Email, &client.AadharNumber, &client.Address)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Selected client was not found")
			return
		}
	} else if req.NewClient != nil {
		created, status, code, msg := CreateClientTx(tx, *req.NewClient, now)
		if code != "" {
			httputil.WriteError(w, status, code, msg)
			return
		}
		client = created
	} else {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please select an existing client or enter new client details")
		return
	}

	var maxEntryID int64
	_ = tx.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM data_entries`).Scan(&maxEntryID)

	createdEntries := make([]models.DataEntry, 0, len(req.Items))
	billItems := make([]BillItemInput, 0, len(req.Items))

	for idx, it := range req.Items {
		svcName := strings.TrimSpace(it.ServiceName)
		unitChg := it.UnitCharges
		if it.ServiceID != nil && *it.ServiceID > 0 {
			var dbName string
			var dbCharges float64
			if err := tx.QueryRow(`SELECT name, charges FROM services WHERE id = ?`, *it.ServiceID).Scan(&dbName, &dbCharges); err == nil {
				if svcName == "" {
					svcName = dbName
				}
				if unitChg == 0 && it.UnitCharges == 0 {
					unitChg = dbCharges
				}
			}
		}
		if svcName == "" {
			httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Service name is required on each data entry row")
			return
		}
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		if unitChg < 0 || it.ExtraCharges < 0 {
			httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Charges cannot be negative")
			return
		}
		status := strings.TrimSpace(it.Status)
		if status == "" {
			status = "pending"
		}
		if !validEntryStatuses[status] {
			httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid status value")
			return
		}

		totalChg := httputil.Round2(float64(qty)*unitChg + it.ExtraCharges)
		entNo := fmt.Sprintf("ENT-%d-%04d", now.Year(), maxEntryID+int64(idx)+1)
		refNo := strings.TrimSpace(it.ReferenceNo)
		remarks := strings.TrimSpace(it.Remarks)

		res, err := tx.Exec(`
			INSERT INTO data_entries (
				entry_number, entry_date, client_id, service_id, service_name, quantity,
				unit_charges, extra_charges, total_charges, reference_no, status, remarks,
				bill_id, created_by, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, ?)`,
			entNo, entryDate, client.ID, it.ServiceID, svcName, qty,
			httputil.Round2(unitChg), httputil.Round2(it.ExtraCharges), totalChg,
			refNo, status, remarks, ac.User.Name, ts, ts,
		)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save data entry")
			return
		}
		entID, _ := res.LastInsertId()

		createdEntries = append(createdEntries, models.DataEntry{
			ID:           entID,
			EntryNumber:  entNo,
			EntryDate:    entryDate,
			ClientID:     client.ID,
			ClientCode:   client.ClientCode,
			ClientName:   client.Name,
			ClientMobile: client.Mobile,
			ClientAadhar: client.AadharNumber,
			ServiceID:    it.ServiceID,
			ServiceName:  svcName,
			Quantity:     qty,
			UnitCharges:  httputil.Round2(unitChg),
			ExtraCharges: httputil.Round2(it.ExtraCharges),
			TotalCharges: totalChg,
			ReferenceNo:  refNo,
			Status:       status,
			Remarks:      remarks,
			CreatedBy:    ac.User.Name,
			CreatedAt:    now.UTC(),
			UpdatedAt:    now.UTC(),
		})

		eid := entID
		billItems = append(billItems, BillItemInput{
			EntryID:     &eid,
			ServiceID:   it.ServiceID,
			Description: svcName,
			ReferenceNo: refNo,
			Qty:         qty,
			UnitPrice:   httputil.Round2(unitChg),
			ExtraCharge: httputil.Round2(it.ExtraCharges),
		})
	}

	var createdBill *models.Bill
	if req.CreateBill {
		bill, status, code, msg := CreateBillTx(tx, CreateBillInput{
			ClientID:       client.ID,
			BillDate:       entryDate,
			DiscountAmount: req.DiscountAmount,
			TaxPct:         req.TaxPct,
			PaidAmount:     req.PaidAmount,
			PaymentMethod:  req.PaymentMethod,
			Notes:          req.BillNotes,
			Items:          billItems,
		}, ac.User.Name, now)
		if code != "" {
			httputil.WriteError(w, status, code, msg)
			return
		}
		createdBill = &bill
		for i := range createdEntries {
			bid := bill.ID
			createdEntries[i].BillID = &bid
			createdEntries[i].BillNumber = bill.BillNumber
			createdEntries[i].PaymentStatus = bill.PaymentStatus
			createdEntries[i].FeedbackToken = bill.FeedbackToken
		}
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not commit data entry")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"client":  client,
		"entries": createdEntries,
		"bill":    createdBill,
	})
}

func (h *EntriesHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req updateEntryReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	svcName := strings.TrimSpace(req.ServiceName)
	if svcName == "" || req.UnitCharges < 0 || req.ExtraCharges < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Service name and non-negative charges are required")
		return
	}
	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}
	status := strings.TrimSpace(req.Status)
	if !validEntryStatuses[status] {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid entry status")
		return
	}
	totalChg := httputil.Round2(float64(qty)*req.UnitCharges + req.ExtraCharges)
	ts := db.FormatTime(h.Now())

	res, err := h.DB.Exec(`
		UPDATE data_entries
		SET entry_date = ?, service_name = ?, quantity = ?, unit_charges = ?, extra_charges = ?,
			total_charges = ?, reference_no = ?, status = ?, remarks = ?, updated_at = ?
		WHERE id = ?`,
		strings.TrimSpace(req.EntryDate), svcName, qty, httputil.Round2(req.UnitCharges),
		httputil.Round2(req.ExtraCharges), totalChg, strings.TrimSpace(req.ReferenceNo),
		status, strings.TrimSpace(req.Remarks), ts, id,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update entry")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Entry not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *EntriesHandler) UpdateStatus(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req statusPatchReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	if !validEntryStatuses[req.Status] {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid status")
		return
	}
	ts := db.FormatTime(h.Now())
	res, err := h.DB.Exec(`UPDATE data_entries SET status = ?, updated_at = ? WHERE id = ?`, req.Status, ts, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update status")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Entry not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

func (h *EntriesHandler) Delete(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var billID sql.NullInt64
	if err := h.DB.QueryRow(`SELECT bill_id FROM data_entries WHERE id = ?`, id).Scan(&billID); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Entry not found")
		return
	}
	if billID.Valid && billID.Int64 > 0 {
		httputil.WriteError(w, http.StatusConflict, "ENTRY_BILLED", "Billed entries cannot be deleted; void the bill first")
		return
	}
	_, err := h.DB.Exec(`DELETE FROM data_entries WHERE id = ?`, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete entry")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func loadEntries(conn *sql.DB, filter entryFilter) ([]models.DataEntry, error) {
	query := `
		SELECT
			e.id, e.entry_number, e.entry_date, e.client_id, c.client_code, c.name, c.mobile, c.aadhar_number,
			e.service_id, e.service_name, e.quantity, e.unit_charges, e.extra_charges, e.total_charges,
			e.reference_no, e.status, e.remarks, e.bill_id, COALESCE(b.bill_number, ''), COALESCE(b.payment_status, ''), COALESCE(b.feedback_token, ''),
			e.created_by, e.created_at, e.updated_at
		FROM data_entries e
		JOIN clients c ON c.id = e.client_id
		LEFT JOIN bills b ON b.id = e.bill_id
		WHERE 1=1`
	var args []interface{}
	if filter.ClientID > 0 {
		query += ` AND e.client_id = ?`
		args = append(args, filter.ClientID)
	}
	if filter.Status != "" {
		query += ` AND e.status = ?`
		args = append(args, filter.Status)
	}
	if filter.From != "" {
		query += ` AND e.entry_date >= ?`
		args = append(args, filter.From)
	}
	if filter.To != "" {
		query += ` AND e.entry_date <= ?`
		args = append(args, filter.To)
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 200
	}
	query += ` ORDER BY e.entry_date DESC, e.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.DataEntry{}
	ql := strings.ToLower(strings.TrimSpace(filter.Query))
	qDigits := digitsOnly(filter.Query)
	for rows.Next() {
		var e models.DataEntry
		var svcID, billID sql.NullInt64
		var createdAt, updatedAt string
		if err := rows.Scan(
			&e.ID, &e.EntryNumber, &e.EntryDate, &e.ClientID, &e.ClientCode, &e.ClientName, &e.ClientMobile, &e.ClientAadhar,
			&svcID, &e.ServiceName, &e.Quantity, &e.UnitCharges, &e.ExtraCharges, &e.TotalCharges,
			&e.ReferenceNo, &e.Status, &e.Remarks, &billID, &e.BillNumber, &e.PaymentStatus, &e.FeedbackToken,
			&e.CreatedBy, &createdAt, &updatedAt,
		); err != nil {
			continue
		}
		if svcID.Valid {
			v := svcID.Int64
			e.ServiceID = &v
		}
		if billID.Valid {
			v := billID.Int64
			e.BillID = &v
		}
		e.CreatedAt = db.ParseTime(createdAt)
		e.UpdatedAt = db.ParseTime(updatedAt)

		if ql != "" {
			match := strings.Contains(strings.ToLower(e.EntryNumber), ql) ||
				strings.Contains(strings.ToLower(e.ClientName), ql) ||
				strings.Contains(strings.ToLower(e.ClientCode), ql) ||
				strings.Contains(strings.ToLower(e.ServiceName), ql) ||
				strings.Contains(strings.ToLower(e.ReferenceNo), ql) ||
				strings.Contains(strings.ToLower(e.BillNumber), ql) ||
				(qDigits != "" && (strings.Contains(e.ClientMobile, qDigits) || strings.Contains(e.ClientAadhar, qDigits)))
			if !match {
				continue
			}
		}
		list = append(list, e)
	}
	return list, nil
}
