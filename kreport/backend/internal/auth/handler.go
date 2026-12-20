package auth

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"kreport/internal/db"
	"kreport/internal/httputil"
	"kreport/internal/models"
)

type Handler struct {
	DB        *sql.DB
	JWTSecret string
	Now       func() time.Time
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Mobile   string `json:"mobile"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Email and password are required")
		return
	}

	var user models.User
	var passHash, createdAt string
	var isActive int
	err := h.DB.QueryRow(`
		SELECT id, name, email, mobile, password_hash, role, is_active, created_at
		FROM users WHERE LOWER(email) = ?`, email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Mobile, &passHash, &user.Role, &isActive, &createdAt)
	if err != nil {
		httputil.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		return
	}
	if isActive == 0 {
		httputil.WriteError(w, http.StatusForbidden, "ACCOUNT_DISABLED", "This account has been deactivated")
		return
	}
	if !CheckPassword(passHash, req.Password) {
		httputil.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		return
	}
	user.IsActive = true
	user.CreatedAt = db.ParseTime(createdAt)

	now := h.Now()
	token, err := IssueToken(Claims{
		UserID: user.ID,
		Role:   user.Role,
		Exp:    now.Add(7 * 24 * time.Hour).Unix(),
	}, h.JWTSecret)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "TOKEN_ERROR", "Could not create session")
		return
	}

	profile, _ := db.GetCenterProfile(h.DB)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"token":  token,
		"user":   user,
		"center": profile,
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	mobile := strings.TrimSpace(req.Mobile)
	if name == "" || email == "" || len(req.Password) < 6 {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Name, valid email, and password (min 6 characters) are required")
		return
	}
	if !strings.Contains(email, "@") {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please enter a valid email address")
		return
	}

	var exists int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE LOWER(email) = ?`, email).Scan(&exists); err == nil && exists > 0 {
		httputil.WriteError(w, http.StatusConflict, "EMAIL_EXISTS", "An account with this email already exists")
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "HASH_ERROR", "Could not process password")
		return
	}

	now := h.Now().UTC()
	ts := db.FormatTime(now)
	res, err := h.DB.Exec(`
		INSERT INTO users (name, email, mobile, password_hash, role, is_active, created_at)
		VALUES (?, ?, ?, ?, 'operator', 1, ?)`,
		name, email, mobile, hash, ts,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not create user account")
		return
	}
	id, _ := res.LastInsertId()
	user := models.User{
		ID:        id,
		Name:      name,
		Email:     email,
		Mobile:    mobile,
		Role:      "operator",
		IsActive:  true,
		CreatedAt: now,
	}

	token, err := IssueToken(Claims{
		UserID: user.ID,
		Role:   user.Role,
		Exp:    now.Add(7 * 24 * time.Hour).Unix(),
	}, h.JWTSecret)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "TOKEN_ERROR", "Could not create session")
		return
	}

	profile, _ := db.GetCenterProfile(h.DB)
	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"token":  token,
		"user":   user,
		"center": profile,
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	ac, ok := GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	profile, _ := db.GetCenterProfile(h.DB)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"user":   ac.User,
		"center": profile,
	})
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	ac, ok := GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	if ac.User.Role != "admin" {
		httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Admin access required")
		return
	}
	rows, err := h.DB.Query(`SELECT id, name, email, mobile, role, is_active, created_at FROM users ORDER BY id ASC`)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load operators")
		return
	}
	defer rows.Close()

	list := []models.User{}
	for rows.Next() {
		var u models.User
		var active int
		var created string
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Mobile, &u.Role, &active, &created); err != nil {
			continue
		}
		u.IsActive = active == 1
		u.CreatedAt = db.ParseTime(created)
		list = append(list, u)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"users": list})
}

type toggleUserReq struct {
	IsActive *bool  `json:"is_active"`
	Role     string `json:"role"`
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	if ac.User.Role != "admin" {
		httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Admin access required")
		return
	}
	var req toggleUserReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	if id == ac.User.ID && req.IsActive != nil && !*req.IsActive {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "You cannot deactivate your own active admin account")
		return
	}
	if req.IsActive != nil {
		val := 0
		if *req.IsActive {
			val = 1
		}
		_, _ = h.DB.Exec(`UPDATE users SET is_active = ? WHERE id = ?`, val, id)
	}
	if req.Role == "admin" || req.Role == "operator" {
		_, _ = h.DB.Exec(`UPDATE users SET role = ? WHERE id = ?`, req.Role, id)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
