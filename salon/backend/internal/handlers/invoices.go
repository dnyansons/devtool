package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"salon/internal/auth"
	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
	"salon/internal/subscription"
)

type InvoicesHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type invoiceItemReq struct {
	ServiceID   *int64  `json:"service_id"`
	StaffID     *int64  `json:"staff_id"`
	Description string  `json:"description"`
	Qty         int     `json:"qty"`
	UnitPrice   float64 `json:"unit_price"`
}

type createInvoiceReq struct {
	CustomerID     int64            `json:"customer_id"`
	AppointmentID  *int64           `json:"appointment_id"`
	InvoiceDate    string           `json:"invoice_date"`
	DiscountAmount float64          `json:"discount_amount"`
	TaxPct         float64          `json:"tax_pct"`
	PaidAmount     float64          `json:"paid_amount"`
	PaymentMethod  string           `json:"payment_method"`
	Notes          string           `json:"notes"`
	Items          []invoiceItemReq `json:"items"`
}

type updatePaymentReq struct {
	PaidAmount    float64 `json:"paid_amount"`
	PaymentMethod string  `json:"payment_method"`
	Action        string  `json:"action"` // pay | void
}

func (h *InvoicesHandler) List(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	status := r.URL.Query().Get("status")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	list, err := loadInvoices(h.DB, ac.Salon.ID, status, from, to, 100)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load invoices")
		return
	}
	if q != "" {
		ql := strings.ToLower(q)
		filtered := make([]models.Invoice, 0, len(list))
		for _, inv := range list {
			if strings.Contains(strings.ToLower(inv.InvoiceNumber), ql) ||
				strings.Contains(strings.ToLower(inv.CustomerName), ql) ||
				strings.Contains(strings.ToLower(inv.CustomerPhone), ql) {
				filtered = append(filtered, inv)
			}
		}
		list = filtered
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"invoices": list})
}

func (h *InvoicesHandler) Get(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	inv, err := loadInvoiceByID(h.DB, ac.Salon.ID, id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Invoice not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, inv)
}

func (h *InvoicesHandler) Create(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req createInvoiceReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	if req.CustomerID <= 0 || len(req.Items) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Customer and at least one billing item are required")
		return
	}
	var custOK int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM customers WHERE id = ? AND salon_id = ?`, req.CustomerID, ac.Salon.ID).Scan(&custOK); err != nil || custOK == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Customer does not belong to this salon")
		return
	}
	if req.AppointmentID != nil && *req.AppointmentID > 0 {
		var apptOK, dupInv int
		_ = h.DB.QueryRow(`SELECT COUNT(*) FROM appointments WHERE id = ? AND salon_id = ?`, *req.AppointmentID, ac.Salon.ID).Scan(&apptOK)
		if apptOK == 0 {
			httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Appointment does not belong to this salon")
			return
		}
		_ = h.DB.QueryRow(`SELECT COUNT(*) FROM invoices WHERE appointment_id = ? AND salon_id = ? AND payment_status != 'void'`, *req.AppointmentID, ac.Salon.ID).Scan(&dupInv)
		if dupInv > 0 {
			httputil.WriteError(w, http.StatusConflict, "INVOICE_EXISTS", "An active invoice already exists for this appointment")
			return
		}
	}

	invDate := req.InvoiceDate
	if invDate == "" {
		invDate = h.Now().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", invDate); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invoice_date must be YYYY-MM-DD")
		return
	}

	staffEnabled := subscription.HasModule(ac.Subscription, subscription.ModuleStaff)
	type resolvedItem struct {
		serviceID     *int64
		staffID       *int64
		description   string
		qty           int
		unitPrice     float64
		lineTotal     float64
		commissionPct float64
	}
	items := make([]resolvedItem, 0, len(req.Items))
	subtotal := 0.0

	for _, raw := range req.Items {
		if raw.Qty <= 0 {
			raw.Qty = 1
		}
		desc := strings.TrimSpace(raw.Description)
		unitPrice := raw.UnitPrice
		if raw.ServiceID != nil && *raw.ServiceID > 0 {
			var sName string
			var sPrice float64
			err := h.DB.QueryRow(`SELECT name, price_inr FROM services WHERE id = ? AND salon_id = ?`, *raw.ServiceID, ac.Salon.ID).Scan(&sName, &sPrice)
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Selected service not found in this salon")
				return
			}
			if desc == "" {
				desc = sName
			}
			if unitPrice <= 0 {
				unitPrice = sPrice
			}
		}
		if desc == "" || unitPrice < 0 {
			httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Each invoice item needs description and valid price")
			return
		}

		var staffID *int64
		commPct := 0.0
		if staffEnabled && raw.StaffID != nil && *raw.StaffID > 0 {
			err := h.DB.QueryRow(`SELECT commission_pct FROM staff WHERE id = ? AND salon_id = ?`, *raw.StaffID, ac.Salon.ID).Scan(&commPct)
			if err != nil {
				httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Selected staff member not found in this salon")
				return
			}
			v := *raw.StaffID
			staffID = &v
		}

		lineTotal := httputil.Round2(float64(raw.Qty) * unitPrice)
		subtotal += lineTotal
		items = append(items, resolvedItem{
			serviceID:     raw.ServiceID,
			staffID:       staffID,
			description:   desc,
			qty:           raw.Qty,
			unitPrice:     httputil.Round2(unitPrice),
			lineTotal:     lineTotal,
			commissionPct: commPct,
		})
	}

	subtotal = httputil.Round2(subtotal)
	discount := req.DiscountAmount
	if discount < 0 {
		discount = 0
	}
	if discount > subtotal {
		discount = subtotal
	}
	discount = httputil.Round2(discount)

	taxPct := req.TaxPct
	if taxPct < 0 || taxPct > 30 {
		taxPct = 0
	}
	taxable := subtotal - discount
	taxAmt := httputil.Round2(taxable * (taxPct / 100.0))
	total := httputil.Round2(taxable + taxAmt)

	paid := req.PaidAmount
	if paid < 0 {
		paid = 0
	}
	if paid > total {
		paid = total
	}
	paid = httputil.Round2(paid)

	payStatus := derivePaymentStatus(paid, total)
	payMethod := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if paid == 0 {
		payMethod = ""
	} else if payMethod == "" {
		payMethod = "cash"
	}

	now := db.FormatTime(h.Now().UTC())
	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start invoice transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	_ = tx.QueryRow(`SELECT COUNT(*) FROM invoices WHERE salon_id = ?`, ac.Salon.ID).Scan(&count)
	invNum := fmt.Sprintf("INV-%s-%04d", invDate[:4], count+1)

	res, err := tx.Exec(`
		INSERT INTO invoices (salon_id, invoice_number, customer_id, appointment_id, invoice_date, subtotal, discount_amount, tax_pct, tax_amount, total_amount, paid_amount, payment_status, payment_method, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ac.Salon.ID, invNum, req.CustomerID, req.AppointmentID, invDate,
		subtotal, discount, taxPct, taxAmt, total, paid, payStatus, payMethod, strings.TrimSpace(req.Notes), now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not create invoice")
		return
	}
	invID, _ := res.LastInsertId()

	discountRatio := 1.0
	if subtotal > 0 && discount > 0 {
		discountRatio = (subtotal - discount) / subtotal
	}
	for _, it := range items {
		commAmt := httputil.Round2((it.lineTotal * discountRatio) * (it.commissionPct / 100.0))
		if _, err := tx.Exec(`
			INSERT INTO invoice_items (invoice_id, service_id, staff_id, description, qty, unit_price, line_total, commission_pct, commission_amount)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			invID, it.serviceID, it.staffID, it.description, it.qty, it.unitPrice, it.lineTotal, it.commissionPct, commAmt,
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save invoice items")
			return
		}
	}

	if req.AppointmentID != nil && *req.AppointmentID > 0 && payStatus == "paid" {
		_, _ = tx.Exec(`
			UPDATE appointments SET status = 'completed'
			WHERE id = ? AND salon_id = ? AND status IN ('scheduled', 'in_progress')`,
			*req.AppointmentID, ac.Salon.ID,
		)
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not commit invoice")
		return
	}

	created, err := loadInvoiceByID(h.DB, ac.Salon.ID, invID)
	if err != nil {
		httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{"id": invID, "invoice_number": invNum})
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *InvoicesHandler) UpdatePayment(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req updatePaymentReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	var totalAmt float64
	var apptID sql.NullInt64
	err := h.DB.QueryRow(`SELECT total_amount, appointment_id FROM invoices WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID).Scan(&totalAmt, &apptID)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Invoice not found")
		return
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "void" {
		_, err = h.DB.Exec(`UPDATE invoices SET payment_status = 'void', paid_amount = 0 WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not void invoice")
			return
		}
		updated, _ := loadInvoiceByID(h.DB, ac.Salon.ID, id)
		httputil.WriteJSON(w, http.StatusOK, updated)
		return
	}

	paid := req.PaidAmount
	if paid < 0 {
		paid = 0
	}
	if paid > totalAmt {
		paid = totalAmt
	}
	paid = httputil.Round2(paid)
	status := derivePaymentStatus(paid, totalAmt)
	method := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if paid == 0 {
		method = ""
	} else if method == "" {
		method = "upi"
	}

	_, err = h.DB.Exec(`
		UPDATE invoices SET paid_amount = ?, payment_status = ?, payment_method = ?
		WHERE id = ? AND salon_id = ?`,
		paid, status, method, id, ac.Salon.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update payment status")
		return
	}
	if apptID.Valid && status == "paid" {
		_, _ = h.DB.Exec(`
			UPDATE appointments SET status = 'completed'
			WHERE id = ? AND salon_id = ? AND status IN ('scheduled', 'in_progress')`,
			apptID.Int64, ac.Salon.ID,
		)
	}

	updated, _ := loadInvoiceByID(h.DB, ac.Salon.ID, id)
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func derivePaymentStatus(paid, total float64) string {
	if total <= 0 {
		return "paid"
	}
	if paid <= 0 {
		return "unpaid"
	}
	if paid >= total-0.005 {
		return "paid"
	}
	return "partial"
}

func loadInvoiceByID(conn *sql.DB, salonID, id int64) (models.Invoice, error) {
	list, err := queryInvoices(conn, `WHERE i.salon_id = ? AND i.id = ?`, []interface{}{salonID, id}, 1)
	if err != nil || len(list) == 0 {
		return models.Invoice{}, sql.ErrNoRows
	}
	return list[0], nil
}

func loadCustomerInvoices(conn *sql.DB, salonID, customerID int64) ([]models.Invoice, error) {
	return queryInvoices(conn, `WHERE i.salon_id = ? AND i.customer_id = ? ORDER BY i.invoice_date DESC, i.id DESC`, []interface{}{salonID, customerID}, 50)
}

func loadInvoices(conn *sql.DB, salonID int64, status, from, to string, limit int) ([]models.Invoice, error) {
	where := `WHERE i.salon_id = ?`
	args := []interface{}{salonID}
	if status != "" {
		where += ` AND i.payment_status = ?`
		args = append(args, status)
	}
	if from != "" {
		where += ` AND i.invoice_date >= ?`
		args = append(args, from)
	}
	if to != "" {
		where += ` AND i.invoice_date <= ?`
		args = append(args, to)
	}
	where += ` ORDER BY i.invoice_date DESC, i.id DESC`
	return queryInvoices(conn, where, args, limit)
}

func queryInvoices(conn *sql.DB, whereAndOrder string, args []interface{}, limit int) ([]models.Invoice, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := conn.Query(`
		SELECT
			i.id, i.salon_id, i.invoice_number, i.customer_id, c.name, c.phone, i.appointment_id,
			i.invoice_date, i.subtotal, i.discount_amount, i.tax_pct, i.tax_amount,
			i.total_amount, i.paid_amount, i.payment_status, i.payment_method, i.notes, i.created_at
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		`+whereAndOrder+fmt.Sprintf(" LIMIT %d", limit), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Invoice, 0)
	idxMap := make(map[int64]int)
	idList := make([]string, 0)

	for rows.Next() {
		var inv models.Invoice
		var apptID sql.NullInt64
		if err := rows.Scan(
			&inv.ID, &inv.SalonID, &inv.InvoiceNumber, &inv.CustomerID, &inv.CustomerName, &inv.CustomerPhone, &apptID,
			&inv.InvoiceDate, &inv.Subtotal, &inv.DiscountAmount, &inv.TaxPct, &inv.TaxAmount,
			&inv.TotalAmount, &inv.PaidAmount, &inv.PaymentStatus, &inv.PaymentMethod, &inv.Notes, &inv.CreatedAt,
		); err != nil {
			continue
		}
		if apptID.Valid {
			v := apptID.Int64
			inv.AppointmentID = &v
		}
		inv.Items = make([]models.InvoiceItem, 0)
		idxMap[inv.ID] = len(list)
		idList = append(idList, strconv.FormatInt(inv.ID, 10))
		list = append(list, inv)
	}

	if len(idList) == 0 {
		return list, nil
	}

	itemRows, err := conn.Query(`
		SELECT ii.id, ii.invoice_id, ii.service_id, ii.staff_id, COALESCE(st.name, ''),
		       ii.description, ii.qty, ii.unit_price, ii.line_total, ii.commission_pct, ii.commission_amount
		FROM invoice_items ii
		LEFT JOIN staff st ON st.id = ii.staff_id
		WHERE ii.invoice_id IN (` + strings.Join(idList, ",") + `)
		ORDER BY ii.id ASC`)
	if err == nil {
		defer itemRows.Close()
		for itemRows.Next() {
			var it models.InvoiceItem
			var svcID, stID sql.NullInt64
			if err := itemRows.Scan(
				&it.ID, &it.InvoiceID, &svcID, &stID, &it.StaffName,
				&it.Description, &it.Qty, &it.UnitPrice, &it.LineTotal, &it.CommissionPct, &it.CommissionAmount,
			); err == nil {
				if svcID.Valid {
					v := svcID.Int64
					it.ServiceID = &v
				}
				if stID.Valid {
					v := stID.Int64
					it.StaffID = &v
				}
				if pos, ok := idxMap[it.InvoiceID]; ok {
					list[pos].Items = append(list[pos].Items, it)
				}
			}
		}
	}

	return list, nil
}
