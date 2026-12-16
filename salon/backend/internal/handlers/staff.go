package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"salon/internal/auth"
	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
)

type StaffHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type staffReq struct {
	Name          string  `json:"name"`
	Phone         string  `json:"phone"`
	Email         string  `json:"email"`
	Role          string  `json:"role"`
	CommissionPct float64 `json:"commission_pct"`
	IsActive      *bool   `json:"is_active"`
}

func (h *StaffHandler) List(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	activeOnly := r.URL.Query().Get("active") == "1"
	query := `
		SELECT id, salon_id, name, phone, email, role, commission_pct, is_active, created_at
		FROM staff WHERE salon_id = ?`
	if activeOnly {
		query += ` AND is_active = 1`
	}
	query += ` ORDER BY is_active DESC, name ASC`

	rows, err := h.DB.Query(query, ac.Salon.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load staff")
		return
	}
	defer rows.Close()

	list := make([]models.Staff, 0)
	for rows.Next() {
		var s models.Staff
		var activeInt int
		if err := rows.Scan(&s.ID, &s.SalonID, &s.Name, &s.Phone, &s.Email, &s.Role, &s.CommissionPct, &activeInt, &s.CreatedAt); err != nil {
			continue
		}
		s.IsActive = activeInt == 1
		list = append(list, s)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"staff": list})
}

func (h *StaffHandler) Create(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req staffReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Role = strings.TrimSpace(req.Role)
	if req.Name == "" || req.Phone == "" || req.Role == "" || req.CommissionPct < 0 || req.CommissionPct > 100 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Name, phone, role, and commission % (0-100) are required")
		return
	}
	isActive := 1
	if req.IsActive != nil && !*req.IsActive {
		isActive = 0
	}
	now := db.FormatTime(h.Now().UTC())
	res, err := h.DB.Exec(`
		INSERT INTO staff (salon_id, name, phone, email, role, commission_pct, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ac.Salon.ID, req.Name, req.Phone, strings.TrimSpace(req.Email), req.Role, httputil.Round2(req.CommissionPct), isActive, now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not add staff member")
		return
	}
	id, _ := res.LastInsertId()
	httputil.WriteJSON(w, http.StatusCreated, models.Staff{
		ID:            id,
		SalonID:       ac.Salon.ID,
		Name:          req.Name,
		Phone:         req.Phone,
		Email:         strings.TrimSpace(req.Email),
		Role:          req.Role,
		CommissionPct: httputil.Round2(req.CommissionPct),
		IsActive:      isActive == 1,
		CreatedAt:     now,
	})
}

func (h *StaffHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req staffReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Role = strings.TrimSpace(req.Role)
	if req.Name == "" || req.Phone == "" || req.Role == "" || req.CommissionPct < 0 || req.CommissionPct > 100 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Name, phone, role, and commission % (0-100) are required")
		return
	}
	isActive := 1
	if req.IsActive != nil && !*req.IsActive {
		isActive = 0
	}
	res, err := h.DB.Exec(`
		UPDATE staff
		SET name = ?, phone = ?, email = ?, role = ?, commission_pct = ?, is_active = ?
		WHERE id = ? AND salon_id = ?`,
		req.Name, req.Phone, strings.TrimSpace(req.Email), req.Role, httputil.Round2(req.CommissionPct), isActive, id, ac.Salon.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update staff member")
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Staff member not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"updated": true, "id": id})
}

func (h *StaffHandler) Commissions(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	now := h.Now()
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if len(from) != 10 {
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if len(to) != 10 {
		to = now.Format("2006-01-02")
	}

	rows, err := h.DB.Query(`
		SELECT
			st.id, st.name, st.role, st.commission_pct,
			COALESCE(SUM(CASE WHEN i.id IS NOT NULL AND i.payment_status = 'paid' THEN ii.qty ELSE 0 END), 0) AS services_count,
			COALESCE(SUM(CASE WHEN i.id IS NOT NULL AND i.payment_status = 'paid' THEN ii.line_total ELSE 0 END), 0) AS gross_sales,
			COALESCE(SUM(CASE WHEN i.id IS NOT NULL AND i.payment_status = 'paid' THEN ii.commission_amount ELSE 0 END), 0) AS earned_comm,
			COALESCE(SUM(CASE WHEN i.id IS NOT NULL AND i.payment_status IN ('unpaid', 'partial') THEN ii.line_total ELSE 0 END), 0) AS pending_sales
		FROM staff st
		LEFT JOIN invoice_items ii ON ii.staff_id = st.id
		LEFT JOIN invoices i ON i.id = ii.invoice_id
			AND i.salon_id = st.salon_id
			AND i.invoice_date BETWEEN ? AND ?
			AND i.payment_status != 'void'
		WHERE st.salon_id = ?
		GROUP BY st.id, st.name, st.role, st.commission_pct
		ORDER BY earned_comm DESC, st.name ASC`,
		from, to, ac.Salon.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not calculate staff commissions")
		return
	}
	defer rows.Close()

	summaries := make([]models.StaffCommissionSummary, 0)
	var totalCommission, totalSales float64
	for rows.Next() {
		var s models.StaffCommissionSummary
		if err := rows.Scan(&s.StaffID, &s.StaffName, &s.Role, &s.CommissionPct, &s.ServicesCount, &s.GrossSalesINR, &s.EarnedCommission, &s.PendingSalesINR); err != nil {
			continue
		}
		s.GrossSalesINR = httputil.Round2(s.GrossSalesINR)
		s.EarnedCommission = httputil.Round2(s.EarnedCommission)
		s.PendingSalesINR = httputil.Round2(s.PendingSalesINR)
		totalCommission += s.EarnedCommission
		totalSales += s.GrossSalesINR
		summaries = append(summaries, s)
	}

	type commissionEntry struct {
		InvoiceNumber    string  `json:"invoice_number"`
		InvoiceDate      string  `json:"invoice_date"`
		StaffName        string  `json:"staff_name"`
		ServiceName      string  `json:"service_name"`
		PaymentStatus    string  `json:"payment_status"`
		LineTotal        float64 `json:"line_total"`
		CommissionPct    float64 `json:"commission_pct"`
		CommissionAmount float64 `json:"commission_amount"`
	}
	entries := make([]commissionEntry, 0)
	eRows, err := h.DB.Query(`
		SELECT i.invoice_number, i.invoice_date, st.name, ii.description, i.payment_status, ii.line_total, ii.commission_pct, ii.commission_amount
		FROM invoice_items ii
		JOIN invoices i ON i.id = ii.invoice_id
		JOIN staff st ON st.id = ii.staff_id
		WHERE i.salon_id = ? AND st.salon_id = ? AND i.invoice_date BETWEEN ? AND ? AND i.payment_status != 'void'
		ORDER BY i.invoice_date DESC, i.id DESC
		LIMIT 50`, ac.Salon.ID, ac.Salon.ID, from, to)
	if err == nil {
		defer eRows.Close()
		for eRows.Next() {
			var e commissionEntry
			if err := eRows.Scan(&e.InvoiceNumber, &e.InvoiceDate, &e.StaffName, &e.ServiceName, &e.PaymentStatus, &e.LineTotal, &e.CommissionPct, &e.CommissionAmount); err == nil {
				e.LineTotal = httputil.Round2(e.LineTotal)
				e.CommissionAmount = httputil.Round2(e.CommissionAmount)
				entries = append(entries, e)
			}
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"from":              from,
		"to":                to,
		"total_sales_inr":   httputil.Round2(totalSales),
		"total_commission":  httputil.Round2(totalCommission),
		"summaries":         summaries,
		"recent_entries":    entries,
	})
}
