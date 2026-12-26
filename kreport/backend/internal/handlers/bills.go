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
	"kreport/internal/pdf"
)

type BillsHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type billFilter struct {
	Status   string
	ClientID int64
	From     string
	To       string
	Query    string
	Limit    int
}

type BillItemInput struct {
	EntryID     *int64  `json:"entry_id"`
	ServiceID   *int64  `json:"service_id"`
	Description string  `json:"description"`
	ReferenceNo string  `json:"reference_no"`
	Qty         int     `json:"qty"`
	UnitPrice   float64 `json:"unit_price"`
	ExtraCharge float64 `json:"extra_charge"`
}

type CreateBillInput struct {
	ClientID       int64           `json:"client_id"`
	BillDate       string          `json:"bill_date"`
	DiscountAmount float64         `json:"discount_amount"`
	TaxPct         float64         `json:"tax_pct"`
	PaidAmount     float64         `json:"paid_amount"`
	PaymentStatus  string          `json:"payment_status"`
	PaymentMethod  string          `json:"payment_method"`
	Notes          string          `json:"notes"`
	Items          []BillItemInput `json:"items"`
}

type updateBillPaymentReq struct {
	PaidAmount    float64 `json:"paid_amount"`
	PaymentMethod string  `json:"payment_method"`
	PaymentStatus string  `json:"payment_status"`
	Action        string  `json:"action"` // pay | void | status
}

type cleanBillItem struct {
	entryID     *int64
	serviceID   *int64
	description string
	refNo       string
	qty         int
	unitPrice   float64
	extraCharge float64
	lineTotal   float64
}

func normalizeBillItems(tx *sql.Tx, rawItems []BillItemInput) ([]cleanBillItem, float64, int, string, string) {
	items := make([]cleanBillItem, 0, len(rawItems))
	var subtotal float64
	for _, it := range rawItems {
		var svcID *int64
		if it.ServiceID != nil && *it.ServiceID > 0 {
			v := *it.ServiceID
			svcID = &v
		}
		var entID *int64
		if it.EntryID != nil && *it.EntryID > 0 {
			v := *it.EntryID
			entID = &v
		}
		desc := strings.TrimSpace(it.Description)
		if desc == "" && svcID != nil {
			_ = tx.QueryRow(`SELECT name FROM services WHERE id = ?`, *svcID).Scan(&desc)
		}
		if desc == "" {
			return nil, 0, http.StatusBadRequest, "VALIDATION_ERROR", "Each billing line requires a service or description"
		}
		qty := it.Qty
		if qty <= 0 {
			qty = 1
		}
		if it.UnitPrice < 0 || it.ExtraCharge < 0 {
			return nil, 0, http.StatusBadRequest, "VALIDATION_ERROR", "Charges cannot be negative"
		}
		lineTotal := httputil.Round2(float64(qty)*it.UnitPrice + it.ExtraCharge)
		subtotal += lineTotal
		items = append(items, cleanBillItem{
			entryID:     entID,
			serviceID:   svcID,
			description: desc,
			refNo:       strings.TrimSpace(it.ReferenceNo),
			qty:         qty,
			unitPrice:   httputil.Round2(it.UnitPrice),
			extraCharge: httputil.Round2(it.ExtraCharge),
			lineTotal:   lineTotal,
		})
	}
	return items, httputil.Round2(subtotal), 0, "", ""
}

func resolveBillPayment(total, paidReq float64, requestedStatus, requestedMethod string, allowVoid bool) (float64, string, string, int, string, string) {
	paid := httputil.Round2(paidReq)
	if paid < 0 {
		paid = 0
	}
	if paid > total {
		paid = total
	}
	reqStatus := strings.ToLower(strings.TrimSpace(requestedStatus))
	payMethod := strings.TrimSpace(requestedMethod)

	var status string
	switch reqStatus {
	case "":
		if total == 0 || paid >= total-0.01 {
			status = "paid"
			paid = total
		} else if paid > 0 {
			status = "partial"
		} else {
			status = "unpaid"
		}
	case "paid":
		status = "paid"
		paid = total
	case "unpaid":
		status = "unpaid"
		paid = 0
		payMethod = ""
	case "partial":
		if total == 0 || paid >= total-0.01 {
			status = "paid"
			paid = total
		} else if paid <= 0 {
			status = "unpaid"
			paid = 0
			payMethod = ""
		} else {
			status = "partial"
		}
	case "void":
		if !allowVoid {
			return 0, "", "", http.StatusBadRequest, "VALIDATION_ERROR", "New bill cannot be created with void status"
		}
		status = "void"
	default:
		return 0, "", "", http.StatusBadRequest, "VALIDATION_ERROR", "Invalid payment status"
	}

	if status == "unpaid" {
		payMethod = ""
	} else if (status == "paid" || status == "partial") && payMethod == "" && paid > 0 {
		payMethod = "cash"
	}
	return paid, status, payMethod, 0, "", ""
}

func computeBillTotals(subtotal float64, req CreateBillInput, allowVoid bool) (discount, taxPct, taxAmt, total, paid float64, status, payMethod string, httpStatus int, errCode, errMsg string) {
	discount = httputil.Round2(req.DiscountAmount)
	if discount < 0 {
		discount = 0
	}
	if discount > subtotal {
		discount = subtotal
	}
	taxPct = httputil.Round2(req.TaxPct)
	if taxPct < 0 {
		taxPct = 0
	}
	taxable := subtotal - discount
	taxAmt = httputil.Round2(taxable * taxPct / 100.0)
	total = httputil.Round2(taxable + taxAmt)
	paid, status, payMethod, httpStatus, errCode, errMsg = resolveBillPayment(total, req.PaidAmount, req.PaymentStatus, req.PaymentMethod, allowVoid)
	return
}

func CreateBillTx(tx *sql.Tx, req CreateBillInput, createdBy string, now time.Time) (models.Bill, int, string, string) {
	if req.ClientID <= 0 || len(req.Items) == 0 {
		return models.Bill{}, http.StatusBadRequest, "VALIDATION_ERROR", "Client and at least one billing item are required"
	}
	var clientOK int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM clients WHERE id = ?`, req.ClientID).Scan(&clientOK); err != nil || clientOK == 0 {
		return models.Bill{}, http.StatusBadRequest, "VALIDATION_ERROR", "Selected client does not exist"
	}

	billDate := strings.TrimSpace(req.BillDate)
	if billDate == "" {
		billDate = now.Format("2006-01-02")
	}

	items, subtotal, st, code, msg := normalizeBillItems(tx, req.Items)
	if code != "" {
		return models.Bill{}, st, code, msg
	}
	discount, taxPct, taxAmt, total, paid, status, payMethod, st, code, msg := computeBillTotals(subtotal, req, false)
	if code != "" {
		return models.Bill{}, st, code, msg
	}

	var maxBillID int64
	_ = tx.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM bills`).Scan(&maxBillID)
	billNumber := fmt.Sprintf("KR-%d-%04d", now.Year(), maxBillID+1)
	fbToken := db.RandomToken(12)
	ts := db.FormatTime(now)

	res, err := tx.Exec(`
		INSERT INTO bills (
			bill_number, client_id, bill_date, subtotal, discount_amount, tax_pct, tax_amount,
			total_amount, paid_amount, payment_status, payment_method, feedback_token, notes, created_by, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		billNumber, req.ClientID, billDate, subtotal, discount, taxPct, taxAmt,
		total, paid, status, payMethod, fbToken, strings.TrimSpace(req.Notes), createdBy, ts,
	)
	if err != nil {
		return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not create bill"
	}
	billID, _ := res.LastInsertId()

	var firstService string
	for idx, it := range items {
		if idx == 0 {
			firstService = it.description
		}
		if _, err := tx.Exec(`
			INSERT INTO bill_items (bill_id, entry_id, service_id, description, reference_no, qty, unit_price, extra_charge, line_total)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			billID, it.entryID, it.serviceID, it.description, it.refNo, it.qty, it.unitPrice, it.extraCharge, it.lineTotal,
		); err != nil {
			return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not save bill items"
		}
		if it.entryID != nil && *it.entryID > 0 {
			_, _ = tx.Exec(`UPDATE data_entries SET bill_id = ?, updated_at = ? WHERE id = ? AND client_id = ?`, billID, ts, *it.entryID, req.ClientID)
		}
	}

	_, _ = tx.Exec(`
		INSERT INTO feedback_links (token, client_id, bill_id, service_name, submitted, created_at)
		VALUES (?, ?, ?, ?, 0, ?)`,
		fbToken, req.ClientID, billID, firstService, ts,
	)

	bill, err := loadBillByIDTx(tx, billID)
	if err != nil {
		return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not reload created bill"
	}
	return bill, http.StatusCreated, "", ""
}

func UpdateBillTx(tx *sql.Tx, billID int64, req CreateBillInput, now time.Time) (models.Bill, int, string, string) {
	var existingClientID int64
	var existingDate string
	err := tx.QueryRow(`SELECT client_id, bill_date FROM bills WHERE id = ?`, billID).Scan(&existingClientID, &existingDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Bill{}, http.StatusNotFound, "NOT_FOUND", "Bill not found"
		}
		return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not load bill"
	}
	if len(req.Items) == 0 {
		return models.Bill{}, http.StatusBadRequest, "VALIDATION_ERROR", "At least one billing item is required"
	}

	clientID := req.ClientID
	if clientID <= 0 {
		clientID = existingClientID
	}
	var clientOK int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM clients WHERE id = ?`, clientID).Scan(&clientOK); err != nil || clientOK == 0 {
		return models.Bill{}, http.StatusBadRequest, "VALIDATION_ERROR", "Selected client does not exist"
	}

	billDate := strings.TrimSpace(req.BillDate)
	if billDate == "" {
		billDate = existingDate
	}

	items, subtotal, st, code, msg := normalizeBillItems(tx, req.Items)
	if code != "" {
		return models.Bill{}, st, code, msg
	}
	discount, taxPct, taxAmt, total, paid, status, payMethod, st, code, msg := computeBillTotals(subtotal, req, true)
	if code != "" {
		return models.Bill{}, st, code, msg
	}

	// Verify entry_id links belong to this client and aren't claimed by a different bill.
	for i := range items {
		if items[i].entryID != nil {
			var entryClientID int64
			var existingEntryBill sql.NullInt64
			if err := tx.QueryRow(`SELECT client_id, bill_id FROM data_entries WHERE id = ?`, *items[i].entryID).Scan(&entryClientID, &existingEntryBill); err != nil || entryClientID != clientID || (existingEntryBill.Valid && existingEntryBill.Int64 != billID) {
				items[i].entryID = nil
			}
		}
	}

	if _, err := tx.Exec(`
		UPDATE bills
		SET client_id = ?, bill_date = ?, subtotal = ?, discount_amount = ?, tax_pct = ?, tax_amount = ?,
			total_amount = ?, paid_amount = ?, payment_status = ?, payment_method = ?, notes = ?
		WHERE id = ?`,
		clientID, billDate, subtotal, discount, taxPct, taxAmt,
		total, paid, status, payMethod, strings.TrimSpace(req.Notes), billID,
	); err != nil {
		return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not update bill"
	}

	ts := db.FormatTime(now)
	_, _ = tx.Exec(`UPDATE data_entries SET bill_id = NULL, updated_at = ? WHERE bill_id = ?`, ts, billID)
	if _, err := tx.Exec(`DELETE FROM bill_items WHERE bill_id = ?`, billID); err != nil {
		return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not update bill items"
	}

	var firstService string
	for idx, it := range items {
		if idx == 0 {
			firstService = it.description
		}
		if _, err := tx.Exec(`
			INSERT INTO bill_items (bill_id, entry_id, service_id, description, reference_no, qty, unit_price, extra_charge, line_total)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			billID, it.entryID, it.serviceID, it.description, it.refNo, it.qty, it.unitPrice, it.extraCharge, it.lineTotal,
		); err != nil {
			return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not save bill items"
		}
		if status != "void" && it.entryID != nil && *it.entryID > 0 {
			_, _ = tx.Exec(`
				UPDATE data_entries
				SET service_id = ?, service_name = ?, quantity = ?, unit_charges = ?, extra_charges = ?,
					total_charges = ?, reference_no = ?, bill_id = ?, updated_at = ?
				WHERE id = ? AND client_id = ?`,
				it.serviceID, it.description, it.qty, it.unitPrice, it.extraCharge,
				it.lineTotal, it.refNo, billID, ts, *it.entryID, clientID,
			)
		}
	}

	_, _ = tx.Exec(`UPDATE feedback_links SET client_id = ?, service_name = ? WHERE bill_id = ?`, clientID, firstService, billID)

	bill, err := loadBillByIDTx(tx, billID)
	if err != nil {
		return models.Bill{}, http.StatusInternalServerError, "DB_ERROR", "Could not reload updated bill"
	}
	return bill, http.StatusOK, "", ""
}

func (h *BillsHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	filter := billFilter{
		Status: strings.TrimSpace(r.URL.Query().Get("status")),
		From:   strings.TrimSpace(r.URL.Query().Get("from")),
		To:     strings.TrimSpace(r.URL.Query().Get("to")),
		Query:  strings.TrimSpace(r.URL.Query().Get("q")),
		Limit:  150,
	}
	list, err := loadBills(h.DB, filter)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load bills")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"bills": list})
}

func (h *BillsHandler) Get(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	bill, err := loadBillByID(h.DB, id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Bill not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, bill)
}

func (h *BillsHandler) Create(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req CreateBillInput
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

	bill, status, code, msg := CreateBillTx(tx, req, ac.User.Name, h.Now())
	if code != "" {
		httputil.WriteError(w, status, code, msg)
		return
	}
	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save bill")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{"bill": bill})
}

func (h *BillsHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req CreateBillInput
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

	bill, status, code, msg := UpdateBillTx(tx, id, req, h.Now())
	if code != "" {
		httputil.WriteError(w, status, code, msg)
		return
	}
	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update bill")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"bill": bill})
}

func (h *BillsHandler) UpdatePayment(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req updateBillPaymentReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	var clientID int64
	var totalAmount float64
	var currentStatus, currentMethod string
	err := h.DB.QueryRow(`SELECT client_id, total_amount, payment_status, payment_method FROM bills WHERE id = ?`, id).
		Scan(&clientID, &totalAmount, &currentStatus, &currentMethod)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Bill not found")
		return
	}

	ts := db.FormatTime(h.Now())
	if req.Action == "void" || strings.EqualFold(strings.TrimSpace(req.PaymentStatus), "void") {
		_, _ = h.DB.Exec(`UPDATE bills SET payment_status = 'void' WHERE id = ?`, id)
		_, _ = h.DB.Exec(`UPDATE data_entries SET bill_id = NULL, updated_at = ? WHERE bill_id = ?`, ts, id)
		bill, _ := loadBillByID(h.DB, id)
		httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"bill": bill})
		return
	}

	if strings.TrimSpace(req.PaymentStatus) == "" && currentStatus == "void" {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_STATE", "Voided bills cannot be paid")
		return
	}

	methodInput := strings.TrimSpace(req.PaymentMethod)
	if methodInput == "" {
		methodInput = currentMethod
	}
	paid, status, method, httpStatus, code, msg := resolveBillPayment(totalAmount, req.PaidAmount, req.PaymentStatus, methodInput, true)
	if code != "" {
		httputil.WriteError(w, httpStatus, code, msg)
		return
	}

	_, err = h.DB.Exec(`UPDATE bills SET paid_amount = ?, payment_status = ?, payment_method = ? WHERE id = ?`,
		paid, status, method, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update payment")
		return
	}
	if currentStatus == "void" && status != "void" {
		_, _ = h.DB.Exec(`
			UPDATE data_entries
			SET bill_id = ?, updated_at = ?
			WHERE client_id = ? AND bill_id IS NULL
			  AND id IN (SELECT entry_id FROM bill_items WHERE bill_id = ? AND entry_id IS NOT NULL)`,
			id, ts, clientID, id,
		)
	}
	bill, _ := loadBillByID(h.DB, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"bill": bill})
}

func (h *BillsHandler) DownloadPDFReceipt(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	bill, err := loadBillByID(h.DB, id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Bill not found")
		return
	}
	center, err := db.GetCenterProfile(h.DB)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load center profile")
		return
	}

	pdfBytes := pdf.BuildReceiptPDF(bill, center)
	disposition := "attachment"
	if r.URL.Query().Get("inline") == "1" {
		disposition = "inline"
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="Receipt-%s.pdf"`, disposition, bill.BillNumber))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

func loadBills(conn *sql.DB, filter billFilter) ([]models.Bill, error) {
	query := `
		SELECT
			b.id, b.bill_number, b.client_id, c.client_code, c.name, c.mobile, c.email, c.aadhar_number,
			TRIM(COALESCE(c.address, '') || CASE WHEN c.city != '' THEN ', ' || c.city ELSE '' END || CASE WHEN c.pincode != '' THEN ' - ' || c.pincode ELSE '' END, ', '),
			b.bill_date, b.subtotal, b.discount_amount, b.tax_pct, b.tax_amount,
			b.total_amount, b.paid_amount, b.payment_status, b.payment_method, b.feedback_token, b.notes, b.created_by, b.created_at,
			EXISTS(SELECT 1 FROM feedbacks f WHERE f.bill_id = b.id) AS fb_sub
		FROM bills b
		JOIN clients c ON c.id = b.client_id
		WHERE 1=1`
	var args []interface{}
	if filter.ClientID > 0 {
		query += ` AND b.client_id = ?`
		args = append(args, filter.ClientID)
	}
	if filter.Status != "" {
		query += ` AND b.payment_status = ?`
		args = append(args, filter.Status)
	}
	if filter.From != "" {
		query += ` AND b.bill_date >= ?`
		args = append(args, filter.From)
	}
	if filter.To != "" {
		query += ` AND b.bill_date <= ?`
		args = append(args, filter.To)
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	query += ` ORDER BY b.bill_date DESC, b.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Bill{}
	ql := strings.ToLower(strings.TrimSpace(filter.Query))
	qDigits := digitsOnly(filter.Query)
	for rows.Next() {
		var b models.Bill
		var createdAt string
		var fbSub int
		if err := rows.Scan(
			&b.ID, &b.BillNumber, &b.ClientID, &b.ClientCode, &b.ClientName, &b.ClientMobile,
			&b.ClientEmail, &b.ClientAadhar, &b.ClientAddress,
			&b.BillDate, &b.Subtotal, &b.DiscountAmount, &b.TaxPct, &b.TaxAmount,
			&b.TotalAmount, &b.PaidAmount, &b.PaymentStatus, &b.PaymentMethod,
			&b.FeedbackToken, &b.Notes, &b.CreatedBy, &createdAt, &fbSub,
		); err != nil {
			continue
		}
		b.CreatedAt = db.ParseTime(createdAt)
		b.FeedbackSubmitted = fbSub == 1
		if ql != "" {
			match := strings.Contains(strings.ToLower(b.BillNumber), ql) ||
				strings.Contains(strings.ToLower(b.ClientName), ql) ||
				strings.Contains(strings.ToLower(b.ClientCode), ql) ||
				(qDigits != "" && (strings.Contains(b.ClientMobile, qDigits) || strings.Contains(b.ClientAadhar, qDigits)))
			if !match {
				continue
			}
		}
		list = append(list, b)
	}
	for i := range list {
		list[i].Items, _ = loadBillItems(conn, list[i].ID)
	}
	return list, nil
}

type queryable interface {
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

func loadBillByID(conn *sql.DB, id int64) (models.Bill, error) {
	return loadBillByIDWith(conn, id)
}

func loadBillByIDTx(tx *sql.Tx, id int64) (models.Bill, error) {
	return loadBillByIDWith(tx, id)
}

func loadBillByIDWith(q queryable, id int64) (models.Bill, error) {
	var b models.Bill
	var createdAt string
	var fbSub int
	err := q.QueryRow(`
		SELECT
			b.id, b.bill_number, b.client_id, c.client_code, c.name, c.mobile, c.email, c.aadhar_number,
			TRIM(COALESCE(c.address, '') || CASE WHEN c.city != '' THEN ', ' || c.city ELSE '' END || CASE WHEN c.pincode != '' THEN ' - ' || c.pincode ELSE '' END, ', '),
			b.bill_date, b.subtotal, b.discount_amount, b.tax_pct, b.tax_amount,
			b.total_amount, b.paid_amount, b.payment_status, b.payment_method, b.feedback_token, b.notes, b.created_by, b.created_at,
			EXISTS(SELECT 1 FROM feedbacks f WHERE f.bill_id = b.id) AS fb_sub
		FROM bills b
		JOIN clients c ON c.id = b.client_id
		WHERE b.id = ?`, id,
	).Scan(
		&b.ID, &b.BillNumber, &b.ClientID, &b.ClientCode, &b.ClientName, &b.ClientMobile,
		&b.ClientEmail, &b.ClientAadhar, &b.ClientAddress,
		&b.BillDate, &b.Subtotal, &b.DiscountAmount, &b.TaxPct, &b.TaxAmount,
		&b.TotalAmount, &b.PaidAmount, &b.PaymentStatus, &b.PaymentMethod,
		&b.FeedbackToken, &b.Notes, &b.CreatedBy, &createdAt, &fbSub,
	)
	if err != nil {
		return b, err
	}
	b.CreatedAt = db.ParseTime(createdAt)
	b.FeedbackSubmitted = fbSub == 1
	b.Items, _ = loadBillItemsWith(q, b.ID)
	return b, nil
}

func loadBillItems(conn *sql.DB, billID int64) ([]models.BillItem, error) {
	return loadBillItemsWith(conn, billID)
}

func loadBillItemsWith(q queryable, billID int64) ([]models.BillItem, error) {
	rows, err := q.Query(`
		SELECT id, bill_id, entry_id, service_id, description, reference_no, qty, unit_price, extra_charge, line_total
		FROM bill_items WHERE bill_id = ? ORDER BY id ASC`, billID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.BillItem{}
	for rows.Next() {
		var it models.BillItem
		var entryID, serviceID sql.NullInt64
		if err := rows.Scan(&it.ID, &it.BillID, &entryID, &serviceID, &it.Description, &it.ReferenceNo, &it.Qty, &it.UnitPrice, &it.ExtraCharge, &it.LineTotal); err != nil {
			continue
		}
		if entryID.Valid {
			v := entryID.Int64
			it.EntryID = &v
		}
		if serviceID.Valid {
			v := serviceID.Int64
			it.ServiceID = &v
		}
		items = append(items, it)
	}
	return items, nil
}
