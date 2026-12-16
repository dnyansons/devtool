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
	"salon/internal/subscription"
)

type CustomersHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type customerReq struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	Gender string `json:"gender"`
	Notes  string `json:"notes"`
}

func (h *CustomersHandler) List(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	search := strings.TrimSpace(r.URL.Query().Get("q"))
	query := `
		SELECT
			c.id, c.salon_id, c.name, c.phone, c.email, c.gender, c.notes, c.created_at,
			COALESCE((SELECT COUNT(*) FROM appointments a WHERE a.customer_id = c.id AND a.salon_id = c.salon_id AND a.status != 'cancelled'), 0) AS total_visits,
			COALESCE((SELECT SUM(i.paid_amount) FROM invoices i WHERE i.customer_id = c.id AND i.salon_id = c.salon_id AND i.payment_status != 'void'), 0) AS total_spent,
			COALESCE((SELECT MAX(a.appointment_date) FROM appointments a WHERE a.customer_id = c.id AND a.salon_id = c.salon_id AND a.status != 'cancelled'), '') AS last_visit
		FROM customers c
		WHERE c.salon_id = ?`
	args := []interface{}{ac.Salon.ID}
	if search != "" {
		like := "%" + search + "%"
		query += ` AND (LOWER(c.name) LIKE LOWER(?) OR LOWER(c.phone) LIKE LOWER(?) OR LOWER(c.email) LIKE LOWER(?))`
		args = append(args, like, like, like)
	}
	query += ` ORDER BY c.name ASC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load customers")
		return
	}
	defer rows.Close()

	showSpend := subscription.HasModule(ac.Subscription, subscription.ModuleBilling)
	list := make([]models.Customer, 0)
	for rows.Next() {
		var c models.Customer
		if err := rows.Scan(&c.ID, &c.SalonID, &c.Name, &c.Phone, &c.Email, &c.Gender, &c.Notes, &c.CreatedAt, &c.TotalVisits, &c.TotalSpent, &c.LastVisit); err != nil {
			continue
		}
		if !showSpend {
			c.TotalSpent = 0
		} else {
			c.TotalSpent = httputil.Round2(c.TotalSpent)
		}
		list = append(list, c)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"customers": list})
}

func (h *CustomersHandler) Detail(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var c models.Customer
	err := h.DB.QueryRow(`
		SELECT
			c.id, c.salon_id, c.name, c.phone, c.email, c.gender, c.notes, c.created_at,
			COALESCE((SELECT COUNT(*) FROM appointments a WHERE a.customer_id = c.id AND a.salon_id = c.salon_id AND a.status != 'cancelled'), 0),
			COALESCE((SELECT SUM(i.paid_amount) FROM invoices i WHERE i.customer_id = c.id AND i.salon_id = c.salon_id AND i.payment_status != 'void'), 0),
			COALESCE((SELECT MAX(a.appointment_date) FROM appointments a WHERE a.customer_id = c.id AND a.salon_id = c.salon_id AND a.status != 'cancelled'), '')
		FROM customers c
		WHERE c.id = ? AND c.salon_id = ?`, id, ac.Salon.ID,
	).Scan(&c.ID, &c.SalonID, &c.Name, &c.Phone, &c.Email, &c.Gender, &c.Notes, &c.CreatedAt, &c.TotalVisits, &c.TotalSpent, &c.LastVisit)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Customer not found")
		return
	}

	appts, err := loadCustomerAppointments(h.DB, ac.Salon.ID, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load customer history")
		return
	}

	invoices := make([]models.Invoice, 0)
	if subscription.HasModule(ac.Subscription, subscription.ModuleBilling) {
		invoices, _ = loadCustomerInvoices(h.DB, ac.Salon.ID, id)
	} else {
		c.TotalSpent = 0
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"customer":     c,
		"appointments": appts,
		"invoices":     invoices,
	})
}

func (h *CustomersHandler) Create(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req customerReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Name == "" || req.Phone == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Customer name and phone number are required")
		return
	}
	now := db.FormatTime(h.Now().UTC())
	res, err := h.DB.Exec(`
		INSERT INTO customers (salon_id, name, phone, email, gender, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ac.Salon.ID, req.Name, req.Phone, strings.TrimSpace(req.Email), strings.TrimSpace(req.Gender), strings.TrimSpace(req.Notes), now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save customer")
		return
	}
	id, _ := res.LastInsertId()
	httputil.WriteJSON(w, http.StatusCreated, models.Customer{
		ID:        id,
		SalonID:   ac.Salon.ID,
		Name:      req.Name,
		Phone:     req.Phone,
		Email:     strings.TrimSpace(req.Email),
		Gender:    strings.TrimSpace(req.Gender),
		Notes:     strings.TrimSpace(req.Notes),
		CreatedAt: now,
	})
}

func (h *CustomersHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req customerReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Name == "" || req.Phone == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Customer name and phone are required")
		return
	}
	res, err := h.DB.Exec(`
		UPDATE customers
		SET name = ?, phone = ?, email = ?, gender = ?, notes = ?
		WHERE id = ? AND salon_id = ?`,
		req.Name, req.Phone, strings.TrimSpace(req.Email), strings.TrimSpace(req.Gender), strings.TrimSpace(req.Notes), id, ac.Salon.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update customer")
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Customer not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"updated": true, "id": id})
}
