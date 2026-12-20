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

type ServicesHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type serviceReq struct {
	ServiceCode    string  `json:"service_code"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	Charges        float64 `json:"charges"`
	GSTPct         float64 `json:"gst_pct"`
	TurnaroundDays string  `json:"turnaround_days"`
	Description    string  `json:"description"`
	IsActive       *bool   `json:"is_active"`
}

func (h *ServicesHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	activeOnly := r.URL.Query().Get("active") == "1"
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))

	query := `
		SELECT id, service_code, name, category, charges, gst_pct, turnaround_days, description, is_active, created_at
		FROM services WHERE 1=1`
	var args []interface{}
	if activeOnly {
		query += ` AND is_active = 1`
	}
	if category != "" {
		query += ` AND LOWER(category) = LOWER(?)`
		args = append(args, category)
	}
	query += ` ORDER BY is_active DESC, category ASC, name ASC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load services")
		return
	}
	defer rows.Close()

	list := []models.Service{}
	for rows.Next() {
		var s models.Service
		var active int
		var createdAt string
		if err := rows.Scan(
			&s.ID, &s.ServiceCode, &s.Name, &s.Category, &s.Charges,
			&s.GSTPct, &s.TurnaroundDays, &s.Description, &active, &createdAt,
		); err != nil {
			continue
		}
		s.IsActive = active == 1
		s.CreatedAt = db.ParseTime(createdAt)
		if q != "" {
			if !strings.Contains(strings.ToLower(s.Name), q) &&
				!strings.Contains(strings.ToLower(s.ServiceCode), q) &&
				!strings.Contains(strings.ToLower(s.Category), q) {
				continue
			}
		}
		list = append(list, s)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"services": list})
}

func (h *ServicesHandler) Create(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req serviceReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || req.Charges < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Service name and non-negative charges are required")
		return
	}
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "General"
	}
	code := strings.ToUpper(strings.TrimSpace(req.ServiceCode))
	if code == "" {
		var maxID int64
		_ = h.DB.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM services`).Scan(&maxID)
		code = fmt.Sprintf("SRV-%02d", maxID+1)
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	activeInt := 0
	if active {
		activeInt = 1
	}

	now := h.Now().UTC()
	ts := db.FormatTime(now)
	res, err := h.DB.Exec(`
		INSERT INTO services (service_code, name, category, charges, gst_pct, turnaround_days, description, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, name, category, httputil.Round2(req.Charges), httputil.Round2(req.GSTPct),
		strings.TrimSpace(req.TurnaroundDays), strings.TrimSpace(req.Description), activeInt, ts,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not create service")
		return
	}
	id, _ := res.LastInsertId()
	svc := models.Service{
		ID:             id,
		ServiceCode:    code,
		Name:           name,
		Category:       category,
		Charges:        httputil.Round2(req.Charges),
		GSTPct:         httputil.Round2(req.GSTPct),
		TurnaroundDays: strings.TrimSpace(req.TurnaroundDays),
		Description:    strings.TrimSpace(req.Description),
		IsActive:       active,
		CreatedAt:      now,
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{"service": svc})
}

func (h *ServicesHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req serviceReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || req.Charges < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Service name and non-negative charges are required")
		return
	}
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "General"
	}
	active := 1
	if req.IsActive != nil && !*req.IsActive {
		active = 0
	}

	res, err := h.DB.Exec(`
		UPDATE services
		SET service_code = ?, name = ?, category = ?, charges = ?, gst_pct = ?,
			turnaround_days = ?, description = ?, is_active = ?
		WHERE id = ?`,
		strings.ToUpper(strings.TrimSpace(req.ServiceCode)),
		name, category, httputil.Round2(req.Charges), httputil.Round2(req.GSTPct),
		strings.TrimSpace(req.TurnaroundDays), strings.TrimSpace(req.Description), active, id,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update service")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Service not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *ServicesHandler) Delete(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var usedEntries, usedBills int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM data_entries WHERE service_id = ?`, id).Scan(&usedEntries)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM bill_items WHERE service_id = ?`, id).Scan(&usedBills)
	if usedEntries > 0 || usedBills > 0 {
		_, _ = h.DB.Exec(`UPDATE services SET is_active = 0 WHERE id = ?`, id)
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "archived", "message": "Service has existing records so it was marked inactive"})
		return
	}
	res, err := h.DB.Exec(`DELETE FROM services WHERE id = ?`, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete service")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Service not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
