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

type ServicesHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type serviceReq struct {
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	DurationMin int     `json:"duration_min"`
	PriceINR    float64 `json:"price_inr"`
	Description string  `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type categoryReq struct {
	Name string `json:"name"`
}

func (h *ServicesHandler) List(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	category := strings.TrimSpace(r.URL.Query().Get("category"))
	activeOnly := r.URL.Query().Get("active") == "1"

	query := `
		SELECT id, salon_id, name, category, duration_min, price_inr, description, is_active, created_at
		FROM services WHERE salon_id = ?`
	args := []interface{}{ac.Salon.ID}
	if category != "" {
		query += ` AND LOWER(category) = LOWER(?)`
		args = append(args, category)
	}
	if activeOnly {
		query += ` AND is_active = 1`
	}
	query += ` ORDER BY category ASC, name ASC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load services")
		return
	}
	defer rows.Close()

	list := make([]models.Service, 0)
	for rows.Next() {
		var s models.Service
		var activeInt int
		if err := rows.Scan(&s.ID, &s.SalonID, &s.Name, &s.Category, &s.DurationMin, &s.PriceINR, &s.Description, &activeInt, &s.CreatedAt); err != nil {
			continue
		}
		s.IsActive = activeInt == 1
		list = append(list, s)
	}

	categories, err := loadServiceCategories(h.DB, ac.Salon.ID)
	if err != nil {
		categories = make([]models.ServiceCategory, 0)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"services":   list,
		"categories": categories,
	})
}

func (h *ServicesHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	categories, err := loadServiceCategories(h.DB, ac.Salon.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load service categories")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"categories": categories})
}

func (h *ServicesHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req categoryReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 40 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Category name must be between 2 and 40 characters")
		return
	}

	var dup int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM service_categories WHERE salon_id = ? AND LOWER(name) = LOWER(?)`, ac.Salon.ID, name).Scan(&dup)
	if dup > 0 {
		httputil.WriteError(w, http.StatusConflict, "CATEGORY_EXISTS", "A service category with this name already exists")
		return
	}

	now := db.FormatTime(h.Now().UTC())
	res, err := h.DB.Exec(`
		INSERT INTO service_categories (salon_id, name, created_at)
		VALUES (?, ?, ?)`, ac.Salon.ID, name, now)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not create service category")
		return
	}
	id, _ := res.LastInsertId()
	httputil.WriteJSON(w, http.StatusCreated, models.ServiceCategory{
		ID:        id,
		SalonID:   ac.Salon.ID,
		Name:      name,
		CreatedAt: now,
	})
}

func (h *ServicesHandler) UpdateCategory(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req categoryReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	newName := strings.TrimSpace(req.Name)
	if len(newName) < 2 || len(newName) > 40 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Category name must be between 2 and 40 characters")
		return
	}

	var oldName string
	if err := h.DB.QueryRow(`SELECT name FROM service_categories WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID).Scan(&oldName); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Category not found")
		return
	}

	var dup int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM service_categories WHERE salon_id = ? AND LOWER(name) = LOWER(?) AND id != ?`, ac.Salon.ID, newName, id).Scan(&dup)
	if dup > 0 {
		httputil.WriteError(w, http.StatusConflict, "CATEGORY_EXISTS", "Another category already uses this name")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start category rename")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`UPDATE service_categories SET name = ? WHERE id = ? AND salon_id = ?`, newName, id, ac.Salon.ID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not rename category")
		return
	}
	if _, err := tx.Exec(`UPDATE services SET category = ? WHERE salon_id = ? AND LOWER(category) = LOWER(?)`, newName, ac.Salon.ID, oldName); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update services in category")
		return
	}
	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not finalize category rename")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"updated": true, "id": id, "name": newName})
}

func (h *ServicesHandler) DeleteCategory(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var catName string
	if err := h.DB.QueryRow(`SELECT name FROM service_categories WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID).Scan(&catName); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Category not found")
		return
	}
	var svcCount int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM services WHERE salon_id = ? AND LOWER(category) = LOWER(?)`, ac.Salon.ID, catName).Scan(&svcCount)
	if svcCount > 0 {
		httputil.WriteError(w, http.StatusConflict, "CATEGORY_IN_USE", "Move or remove services in this category before deleting it")
		return
	}
	if _, err := h.DB.Exec(`DELETE FROM service_categories WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete category")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"deleted": true})
}

func (h *ServicesHandler) Create(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req serviceReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	cat := strings.TrimSpace(req.Category)
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(cat) < 2 || len(cat) > 40 || req.DurationMin <= 0 || req.PriceINR < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Name, category (2-40 chars), duration > 0, and non-negative price are required")
		return
	}

	now := db.FormatTime(h.Now().UTC())
	resolvedCat, err := resolveOrCreateCategory(h.DB, ac.Salon.ID, cat, now)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not resolve service category")
		return
	}

	isActive := 1
	if req.IsActive != nil && !*req.IsActive {
		isActive = 0
	}
	res, err := h.DB.Exec(`
		INSERT INTO services (salon_id, name, category, duration_min, price_inr, description, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ac.Salon.ID, req.Name, resolvedCat, req.DurationMin, httputil.Round2(req.PriceINR), strings.TrimSpace(req.Description), isActive, now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not create service")
		return
	}
	id, _ := res.LastInsertId()
	httputil.WriteJSON(w, http.StatusCreated, models.Service{
		ID:          id,
		SalonID:     ac.Salon.ID,
		Name:        req.Name,
		Category:    resolvedCat,
		DurationMin: req.DurationMin,
		PriceINR:    httputil.Round2(req.PriceINR),
		Description: strings.TrimSpace(req.Description),
		IsActive:    isActive == 1,
		CreatedAt:   now,
	})
}

func (h *ServicesHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req serviceReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	cat := strings.TrimSpace(req.Category)
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(cat) < 2 || len(cat) > 40 || req.DurationMin <= 0 || req.PriceINR < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Valid service name, category (2-40 chars), duration, and price are required")
		return
	}

	now := db.FormatTime(h.Now().UTC())
	resolvedCat, err := resolveOrCreateCategory(h.DB, ac.Salon.ID, cat, now)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not resolve service category")
		return
	}

	isActive := 1
	if req.IsActive != nil && !*req.IsActive {
		isActive = 0
	}

	res, err := h.DB.Exec(`
		UPDATE services
		SET name = ?, category = ?, duration_min = ?, price_inr = ?, description = ?, is_active = ?
		WHERE id = ? AND salon_id = ?`,
		req.Name, resolvedCat, req.DurationMin, httputil.Round2(req.PriceINR), strings.TrimSpace(req.Description), isActive, id, ac.Salon.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update service")
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Service not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"updated": true, "id": id, "category": resolvedCat})
}

func (h *ServicesHandler) Delete(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var refs int
	_ = h.DB.QueryRow(`
		SELECT COUNT(*) FROM appointment_services aps
		JOIN appointments a ON a.id = aps.appointment_id
		WHERE aps.service_id = ? AND a.salon_id = ?`, id, ac.Salon.ID).Scan(&refs)
	if refs > 0 {
		res, err := h.DB.Exec(`UPDATE services SET is_active = 0 WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not archive service")
			return
		}
		aff, _ := res.RowsAffected()
		if aff == 0 {
			httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Service not found")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"archived": true, "deleted": false})
		return
	}

	res, err := h.DB.Exec(`DELETE FROM services WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete service")
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Service not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"deleted": true})
}

func resolveOrCreateCategory(conn *sql.DB, salonID int64, rawCat, now string) (string, error) {
	var existing string
	err := conn.QueryRow(`SELECT name FROM service_categories WHERE salon_id = ? AND LOWER(name) = LOWER(?)`, salonID, rawCat).Scan(&existing)
	if err == nil {
		return existing, nil
	}
	if _, err := conn.Exec(`INSERT OR IGNORE INTO service_categories (salon_id, name, created_at) VALUES (?, ?, ?)`, salonID, rawCat, now); err != nil {
		return "", err
	}
	return rawCat, nil
}

func loadServiceCategories(conn *sql.DB, salonID int64) ([]models.ServiceCategory, error) {
	rows, err := conn.Query(`
		SELECT sc.id, sc.salon_id, sc.name,
		       COALESCE((SELECT COUNT(*) FROM services s WHERE s.salon_id = sc.salon_id AND LOWER(s.category) = LOWER(sc.name)), 0) AS svc_cnt,
		       sc.created_at
		FROM service_categories sc
		WHERE sc.salon_id = ?
		ORDER BY sc.id ASC`, salonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.ServiceCategory, 0)
	for rows.Next() {
		var c models.ServiceCategory
		if err := rows.Scan(&c.ID, &c.SalonID, &c.Name, &c.ServiceCount, &c.CreatedAt); err == nil {
			list = append(list, c)
		}
	}
	return list, nil
}
