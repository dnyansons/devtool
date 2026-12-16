package auth

import (
	"database/sql"
	"net/http"
	"regexp"
	"strings"
	"time"

	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
	"salon/internal/subscription"
)

var slugRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)

func IsValidSlug(slug string) bool {
	return slugRegex.MatchString(slug)
}

func SeedStarterCatalogTx(tx *sql.Tx, salonID int64, now time.Time) error {
	for _, catName := range []string{"Haircut", "Facial", "Grooming"} {
		if _, err := tx.Exec(`
			INSERT OR IGNORE INTO service_categories (salon_id, name, created_at)
			VALUES (?, ?, ?)`, salonID, catName, db.FormatTime(now)); err != nil {
			return err
		}
	}
	starter := []struct {
		name, category, desc string
		dur                  int
		price                float64
	}{
		{"Classic Haircut & Styling", "Haircut", "Precision haircut with wash & finish", 45, 500},
		{"Signature Glow Facial", "Facial", "Deep cleansing & hydrating facial", 50, 1200},
		{"Beard Trim & Grooming", "Grooming", "Hot towel & sharp line-up", 30, 350},
	}
	for _, s := range starter {
		if _, err := tx.Exec(`
			INSERT INTO services (salon_id, name, category, duration_min, price_inr, description, is_active, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?)`,
			salonID, s.name, s.category, s.dur, s.price, s.desc, db.FormatTime(now),
		); err != nil {
			return err
		}
	}
	return nil
}

type Handler struct {
	DB        *sql.DB
	JWTSecret string
	Now       func() time.Time
}

type RegisterRequest struct {
	SalonName string `json:"salon_name"`
	SalonSlug string `json:"salon_slug"`
	OwnerName string `json:"owner_name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Address   string `json:"address"`
	City      string `json:"city"`
	PlanCode  string `json:"plan_code"`
}

type LoginRequest struct {
	SalonSlug string `json:"salon_slug"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type AuthResponse struct {
	Token        string                  `json:"token"`
	Salon        models.Salon            `json:"salon"`
	User         models.User             `json:"user"`
	Subscription models.SubscriptionInfo `json:"subscription"`
}

func (h *Handler) PublicPlans(w http.ResponseWriter, r *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"trial_days": 7,
		"plans":      subscription.OrderedPlans(),
	})
}

func (h *Handler) PublicSalonLookup(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/api/public/salon/"))
	slug = strings.ToLower(slug)
	if slug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_SLUG", "Salon ID is required")
		return
	}
	salon, err := db.GetSalonBySlug(h.DB, slug)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "SALON_NOT_FOUND", "No salon found with that Salon ID")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"slug":          salon.Slug,
		"name":          salon.Name,
		"city":          salon.City,
		"tagline":       salon.Tagline,
		"opening_hours": salon.OpeningHours,
		"logo_url":      salon.LogoURL,
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	req.SalonName = strings.TrimSpace(req.SalonName)
	req.SalonSlug = NormalizeSlug(req.SalonSlug, req.SalonName)
	req.OwnerName = strings.TrimSpace(req.OwnerName)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.City = strings.TrimSpace(req.City)
	req.Address = strings.TrimSpace(req.Address)
	req.PlanCode = strings.ToLower(strings.TrimSpace(req.PlanCode))
	if req.PlanCode == "" {
		req.PlanCode = subscription.PlanPremium
	}

	if req.SalonName == "" || req.OwnerName == "" || req.Phone == "" || req.Email == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Salon name, owner name, phone, and email are required")
		return
	}
	if !IsValidSlug(req.SalonSlug) {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_SLUG", "Salon ID must be 3-40 lowercase letters, numbers, or hyphens")
		return
	}
	if len(req.Password) < 6 {
		httputil.WriteError(w, http.StatusBadRequest, "WEAK_PASSWORD", "Password must be at least 6 characters")
		return
	}
	if !subscription.IsValidPlan(req.PlanCode) {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_PLAN", "Choose basic, standard, or premium plan")
		return
	}

	if _, err := db.GetSalonBySlug(h.DB, req.SalonSlug); err == nil {
		httputil.WriteError(w, http.StatusConflict, "SLUG_TAKEN", "This Salon ID is already taken. Please pick another.")
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "SERVER_ERROR", "Could not secure password")
		return
	}

	now := h.Now().UTC()
	trialEnds := now.Add(subscription.TrialDuration)

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to start transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO salons (slug, name, owner_name, phone, email, address, city, plan_code, subscription_status, trial_started_at, trial_ends_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'trialing', ?, ?, ?)`,
		req.SalonSlug, req.SalonName, req.OwnerName, req.Phone, req.Email, req.Address, req.City,
		req.PlanCode, db.FormatTime(now), db.FormatTime(trialEnds), db.FormatTime(now),
	)
	if err != nil {
		httputil.WriteError(w, http.StatusConflict, "REGISTRATION_FAILED", "Could not create salon workspace")
		return
	}
	salonID, _ := res.LastInsertId()

	uRes, err := tx.Exec(`
		INSERT INTO users (salon_id, name, email, password_hash, role, is_active, created_at)
		VALUES (?, ?, ?, ?, 'owner', 1, ?)`,
		salonID, req.OwnerName, req.Email, hash, db.FormatTime(now),
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "USER_CREATE_FAILED", "Could not create owner login")
		return
	}
	userID, _ := uRes.LastInsertId()

	if err := SeedStarterCatalogTx(tx, salonID, now); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "SEED_ERROR", "Could not initialize starter services")
		return
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not finalize registration")
		return
	}

	salon, _ := db.GetSalonByID(h.DB, salonID)
	subInfo := subscription.EvaluateAccess(salon, now)
	token, err := IssueToken(Claims{
		UserID:    userID,
		SalonID:   salonID,
		SalonSlug: salon.Slug,
		Role:      "owner",
		Exp:       now.Add(72 * time.Hour).Unix(),
	}, h.JWTSecret)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "TOKEN_ERROR", "Could not create session")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, AuthResponse{
		Token: token,
		Salon: salon,
		User: models.User{
			ID:        userID,
			SalonID:   salonID,
			Name:      req.OwnerName,
			Email:     req.Email,
			Role:      "owner",
			IsActive:  true,
			CreatedAt: now,
		},
		Subscription: subInfo,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.SalonSlug = strings.ToLower(strings.TrimSpace(req.SalonSlug))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.SalonSlug == "" || req.Email == "" || req.Password == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Salon ID, email, and password are required")
		return
	}

	salon, err := db.GetSalonBySlug(h.DB, req.SalonSlug)
	if err != nil {
		httputil.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid salon ID, email, or password")
		return
	}

	var user models.User
	var isActive int
	var createdAt string
	err = h.DB.QueryRow(`
		SELECT id, salon_id, name, email, password_hash, role, is_active, created_at
		FROM users
		WHERE salon_id = ? AND LOWER(email) = LOWER(?)`,
		salon.ID, req.Email,
	).Scan(&user.ID, &user.SalonID, &user.Name, &user.Email, &user.PasswordHash, &user.Role, &isActive, &createdAt)
	if err != nil || isActive == 0 || !CheckPassword(user.PasswordHash, req.Password) {
		httputil.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid salon ID, email, or password")
		return
	}
	user.IsActive = true
	user.CreatedAt = db.ParseTime(createdAt)

	now := h.Now().UTC()
	subInfo := subscription.EvaluateAccess(salon, now)
	token, err := IssueToken(Claims{
		UserID:    user.ID,
		SalonID:   salon.ID,
		SalonSlug: salon.Slug,
		Role:      user.Role,
		Exp:       now.Add(72 * time.Hour).Unix(),
	}, h.JWTSecret)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "TOKEN_ERROR", "Could not generate session token")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, AuthResponse{
		Token:        token,
		Salon:        salon,
		User:         user,
		Subscription: subInfo,
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	ac, ok := GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"salon":        ac.Salon,
		"user":         ac.User,
		"subscription": ac.Subscription,
	})
}

func NormalizeSlug(input, fallbackName string) string {
	raw := strings.TrimSpace(input)
	if raw == "" {
		raw = fallbackName
	}
	raw = strings.ToLower(raw)
	var b strings.Builder
	prevDash := false
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteRune('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
