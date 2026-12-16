package handlers

import (
	"crypto/subtle"
	"database/sql"
	"encoding/csv"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"salon/internal/auth"
	"salon/internal/config"
	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
	"salon/internal/subscription"
)

type AdminHandler struct {
	DB     *sql.DB
	Config config.Config
	Now    func() time.Time
}

type adminLoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type adminSalonStats struct {
	Customers           int     `json:"customers"`
	Appointments        int     `json:"appointments"`
	Invoices            int     `json:"invoices"`
	Services            int     `json:"services"`
	Staff               int     `json:"staff"`
	PaidSalesINR        float64 `json:"paid_sales_inr"`
	SubscriptionPaidINR int     `json:"subscription_paid_inr"`
}

type adminSalonRow struct {
	Salon        models.Salon            `json:"salon"`
	Subscription models.SubscriptionInfo `json:"subscription"`
	Stats        adminSalonStats         `json:"stats"`
}

func (h *AdminHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req adminLoginReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	expectedEmail := strings.ToLower(strings.TrimSpace(h.Config.AdminEmail))

	emailMatch := subtle.ConstantTimeCompare([]byte(email), []byte(expectedEmail)) == 1
	passMatch := subtle.ConstantTimeCompare([]byte(req.Password), []byte(h.Config.AdminPassword)) == 1
	if !emailMatch || !passMatch {
		httputil.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid DnyansonsDesk admin email or password")
		return
	}

	now := h.Now().UTC()
	token, err := auth.IssueAdminToken(auth.AdminClaims{
		Email: expectedEmail,
		Scope: "platform_admin",
		Exp:   now.Add(24 * time.Hour).Unix(),
	}, h.Config.JWTSecret)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "TOKEN_ERROR", "Could not issue admin token")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"admin": map[string]string{
			"email": expectedEmail,
			"role":  "platform_admin",
		},
	})
}

func (h *AdminHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetAdmin(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "Platform admin authorization required")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"admin": map[string]string{
			"email": claims.Email,
			"role":  "platform_admin",
		},
	})
}

func (h *AdminHandler) ListSalons(w http.ResponseWriter, r *http.Request) {
	now := h.Now().UTC()
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	planFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("plan")))
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))

	rows, err := h.DB.Query(`
		SELECT ` + salonAdminCols() + `
		FROM salons
		ORDER BY id DESC`)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not list salons")
		return
	}
	defer rows.Close()

	allSalons := make([]models.Salon, 0)
	for rows.Next() {
		s, err := scanSalonRow(rows)
		if err == nil {
			allSalons = append(allSalons, s)
		}
	}

	var totalSalons, activeSalons, trialingSalons, expiredSalons int
	var mrrINR, collectedTotalINR int
	var totalCustomers, totalAppts, totalInvoices int
	filtered := make([]adminSalonRow, 0, len(allSalons))

	for _, s := range allSalons {
		sub := subscription.EvaluateAccess(s, now)
		stats := loadSalonStats(h.DB, s.ID)

		totalSalons++
		totalCustomers += stats.Customers
		totalAppts += stats.Appointments
		totalInvoices += stats.Invoices
		collectedTotalINR += stats.SubscriptionPaidINR

		switch sub.EffectiveStatus {
		case subscription.StatusActive:
			activeSalons++
			mrrINR += sub.MonthlyPriceINR
		case subscription.StatusTrialing:
			trialingSalons++
		default:
			expiredSalons++
		}

		if planFilter != "" && s.PlanCode != planFilter {
			continue
		}
		if statusFilter != "" && sub.EffectiveStatus != statusFilter {
			continue
		}
		if q != "" {
			hay := strings.ToLower(strings.Join([]string{s.Name, s.Slug, s.OwnerName, s.Email, s.Phone, s.City}, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}

		filtered = append(filtered, adminSalonRow{
			Salon:        s,
			Subscription: sub,
			Stats:        stats,
		})
	}

	var pendingRequests int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM subscription_requests WHERE status = 'pending'`).Scan(&pendingRequests)

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"overview": map[string]interface{}{
			"total_salons":          totalSalons,
			"active_salons":         activeSalons,
			"trialing_salons":       trialingSalons,
			"expired_salons":        expiredSalons,
			"mrr_inr":               mrrINR,
			"collected_revenue_inr": collectedTotalINR,
			"total_customers":       totalCustomers,
			"total_appointments":    totalAppts,
			"total_invoices":        totalInvoices,
			"pending_requests":      pendingRequests,
		},
		"salons": filtered,
	})
}

func (h *AdminHandler) GetSalon(w http.ResponseWriter, r *http.Request, id int64) {
	salon, err := db.GetSalonByID(h.DB, id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Salon not found")
		return
	}
	sub := subscription.EvaluateAccess(salon, h.Now().UTC())
	stats := loadSalonStats(h.DB, id)

	var owner models.User
	var isActiveInt int
	var createdAt string
	_ = h.DB.QueryRow(`
		SELECT id, salon_id, name, email, role, is_active, created_at
		FROM users WHERE salon_id = ? ORDER BY id ASC LIMIT 1`, id,
	).Scan(&owner.ID, &owner.SalonID, &owner.Name, &owner.Email, &owner.Role, &isActiveInt, &createdAt)
	owner.IsActive = isActiveInt == 1
	owner.CreatedAt = db.ParseTime(createdAt)

	pRows, err := h.DB.Query(`
		SELECT id, salon_id, plan_code, amount_inr, payment_method, reference_id, period_start, period_end, created_at
		FROM subscription_payments
		WHERE salon_id = ?
		ORDER BY id DESC LIMIT 20`, id)
	payments := make([]models.SubscriptionPayment, 0)
	if err == nil {
		defer pRows.Close()
		for pRows.Next() {
			var p models.SubscriptionPayment
			var ps, pe, ca string
			if pRows.Scan(&p.ID, &p.SalonID, &p.PlanCode, &p.AmountINR, &p.PaymentMethod, &p.ReferenceID, &ps, &pe, &ca) == nil {
				p.PeriodStart = db.ParseTime(ps)
				p.PeriodEnd = db.ParseTime(pe)
				p.CreatedAt = db.ParseTime(ca)
				payments = append(payments, p)
			}
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"salon":        salon,
		"subscription": sub,
		"stats":        stats,
		"owner":        owner,
		"payments":     payments,
	})
}

type adminCreateSalonReq struct {
	SalonName  string `json:"salon_name"`
	SalonSlug  string `json:"salon_slug"`
	OwnerName  string `json:"owner_name"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	City       string `json:"city"`
	Address    string `json:"address"`
	PlanCode   string `json:"plan_code"`
	StartMode  string `json:"start_mode"` // trial | active
}

func (h *AdminHandler) CreateSalon(w http.ResponseWriter, r *http.Request) {
	var req adminCreateSalonReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.SalonName = strings.TrimSpace(req.SalonName)
	req.SalonSlug = auth.NormalizeSlug(req.SalonSlug, req.SalonName)
	req.OwnerName = strings.TrimSpace(req.OwnerName)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.PlanCode = strings.ToLower(strings.TrimSpace(req.PlanCode))
	if req.PlanCode == "" {
		req.PlanCode = subscription.PlanPremium
	}
	req.StartMode = strings.ToLower(strings.TrimSpace(req.StartMode))
	if req.StartMode == "" {
		req.StartMode = "trial"
	}

	if req.SalonName == "" || req.OwnerName == "" || req.Phone == "" || req.Email == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Salon name, owner name, phone, and email are required")
		return
	}
	if !auth.IsValidSlug(req.SalonSlug) {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_SLUG", "Salon ID must be 3-40 lowercase letters, numbers, or hyphens")
		return
	}
	if len(req.Password) < 6 {
		httputil.WriteError(w, http.StatusBadRequest, "WEAK_PASSWORD", "Password must be at least 6 characters")
		return
	}
	if !subscription.IsValidPlan(req.PlanCode) {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_PLAN", "Plan must be basic, standard, or premium")
		return
	}
	if _, err := db.GetSalonBySlug(h.DB, req.SalonSlug); err == nil {
		httputil.WriteError(w, http.StatusConflict, "SLUG_TAKEN", "Salon ID is already taken")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "SERVER_ERROR", "Could not hash password")
		return
	}

	now := h.Now().UTC()
	trialEnds := now.Add(subscription.TrialDuration)
	status := subscription.StatusTrialing
	var ps, pe interface{}
	if req.StartMode == "active" {
		status = subscription.StatusActive
		trialEnds = now
		ps = db.FormatTime(now)
		pe = db.FormatTime(now.Add(subscription.SubscriptionDuration))
	}

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to start onboarding transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO salons (slug, name, owner_name, phone, email, address, city, plan_code, subscription_status, trial_started_at, trial_ends_at, current_period_start, current_period_end, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.SalonSlug, req.SalonName, req.OwnerName, req.Phone, req.Email, strings.TrimSpace(req.Address), strings.TrimSpace(req.City),
		req.PlanCode, status, db.FormatTime(now), db.FormatTime(trialEnds), ps, pe, db.FormatTime(now),
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not create salon")
		return
	}
	salonID, _ := res.LastInsertId()

	if _, err := tx.Exec(`
		INSERT INTO users (salon_id, name, email, password_hash, role, is_active, created_at)
		VALUES (?, ?, ?, ?, 'owner', 1, ?)`,
		salonID, req.OwnerName, req.Email, hash, db.FormatTime(now),
	); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not create owner account")
		return
	}

	if req.StartMode == "active" {
		spec := subscription.Plans[req.PlanCode]
		refID := fmt.Sprintf("ADM-%d-%d", salonID, now.Unix())
		if _, err := tx.Exec(`
			INSERT INTO subscription_payments (salon_id, plan_code, amount_inr, payment_method, reference_id, period_start, period_end, created_at)
			VALUES (?, ?, ?, 'admin', ?, ?, ?, ?)`,
			salonID, req.PlanCode, spec.MonthlyPriceINR, refID, ps, pe, db.FormatTime(now),
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not record initial payment")
			return
		}
	}

	if err := auth.SeedStarterCatalogTx(tx, salonID, now); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not seed starter services")
		return
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to save onboarded salon")
		return
	}

	created, _ := db.GetSalonByID(h.DB, salonID)
	httputil.WriteJSON(w, http.StatusCreated, adminSalonRow{
		Salon:        created,
		Subscription: subscription.EvaluateAccess(created, now),
		Stats:        loadSalonStats(h.DB, salonID),
	})
}

type adminUpdateSalonReq struct {
	Name        string `json:"name"`
	OwnerName   string `json:"owner_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	City        string `json:"city"`
	Address     string `json:"address"`
	UPIID       string `json:"upi_id"`
	NewPassword string `json:"new_password"`
}

func (h *AdminHandler) UpdateSalon(w http.ResponseWriter, r *http.Request, id int64) {
	salon, err := db.GetSalonByID(h.DB, id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Salon not found")
		return
	}

	var req adminUpdateSalonReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	name := strings.TrimSpace(req.Name)
	ownerName := strings.TrimSpace(req.OwnerName)
	phone := strings.TrimSpace(req.Phone)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if name == "" {
		name = salon.Name
	}
	if ownerName == "" {
		ownerName = salon.OwnerName
	}
	if phone == "" {
		phone = salon.Phone
	}
	if email == "" {
		email = salon.Email
	}
	upiID := strings.ToLower(strings.TrimSpace(req.UPIID))
	if upiID != "" && !strings.Contains(upiID, "@") {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid UPI ID format")
		return
	}

	var passHash string
	if req.NewPassword != "" {
		if len(req.NewPassword) < 6 {
			httputil.WriteError(w, http.StatusBadRequest, "WEAK_PASSWORD", "New password must be at least 6 characters")
			return
		}
		hVal, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "SERVER_ERROR", "Could not hash password")
			return
		}
		passHash = hVal
	}

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start update")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`
		UPDATE salons
		SET name = ?, owner_name = ?, phone = ?, email = ?, city = ?, address = ?, upi_id = ?
		WHERE id = ?`,
		name, ownerName, phone, email, strings.TrimSpace(req.City), strings.TrimSpace(req.Address), upiID, id,
	); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update salon")
		return
	}

	if passHash != "" {
		if _, err := tx.Exec(`
			UPDATE users SET name = ?, email = ?, password_hash = ?
			WHERE id = (SELECT id FROM users WHERE salon_id = ? ORDER BY id ASC LIMIT 1)`,
			ownerName, email, passHash, id,
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not reset owner login")
			return
		}
	} else {
		_, _ = tx.Exec(`
			UPDATE users SET name = ?, email = ?
			WHERE id = (SELECT id FROM users WHERE salon_id = ? ORDER BY id ASC LIMIT 1)`,
			ownerName, email, id,
		)
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to save salon updates")
		return
	}

	updated, _ := db.GetSalonByID(h.DB, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message":      "Salon details updated",
		"salon":        updated,
		"subscription": subscription.EvaluateAccess(updated, h.Now().UTC()),
	})
}

type adminSubReq struct {
	Action           string `json:"action"` // change_plan | extend_trial | activate | expire
	PlanCode         string `json:"plan_code"`
	ExtendTrialDays  int    `json:"extend_trial_days"`
	SubscriptionDays int    `json:"subscription_days"`
	PaymentMethod    string `json:"payment_method"`
	ReferenceID      string `json:"reference_id"`
}

func activateSalonSubscriptionTx(tx *sql.Tx, salonID int64, planCode string, days int, method, refID string, now time.Time) error {
	if days <= 0 || days > 365 {
		days = 30
	}
	method = strings.ToLower(strings.TrimSpace(method))
	if method == "" {
		method = "admin"
	}
	refID = strings.TrimSpace(refID)
	if refID == "" {
		refID = fmt.Sprintf("ADM-%d-%d", salonID, now.Unix())
	}
	periodStart := now
	periodEnd := now.Add(time.Duration(days) * 24 * time.Hour)
	if _, err := tx.Exec(`
		UPDATE salons SET plan_code = ?, subscription_status = 'active', current_period_start = ?, current_period_end = ?
		WHERE id = ?`, planCode, db.FormatTime(periodStart), db.FormatTime(periodEnd), salonID); err != nil {
		return fmt.Errorf("update salon subscription: %w", err)
	}
	spec := subscription.Plans[planCode]
	if _, err := tx.Exec(`
		INSERT INTO subscription_payments (salon_id, plan_code, amount_inr, payment_method, reference_id, period_start, period_end, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		salonID, planCode, spec.MonthlyPriceINR, method, refID, db.FormatTime(periodStart), db.FormatTime(periodEnd), db.FormatTime(now),
	); err != nil {
		return fmt.Errorf("record payment: %w", err)
	}
	return nil
}

func (h *AdminHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request, id int64) {
	salon, err := db.GetSalonByID(h.DB, id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Salon not found")
		return
	}

	var req adminSubReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	plan := strings.ToLower(strings.TrimSpace(req.PlanCode))
	if plan == "" {
		plan = salon.PlanCode
	}
	if !subscription.IsValidPlan(plan) {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_PLAN", "Plan must be basic, standard, or premium")
		return
	}

	now := h.Now().UTC()
	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start subscription update")
		return
	}
	defer func() { _ = tx.Rollback() }()

	switch action {
	case "change_plan":
		if _, err := tx.Exec(`UPDATE salons SET plan_code = ? WHERE id = ?`, plan, id); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not change plan")
			return
		}
	case "extend_trial":
		days := req.ExtendTrialDays
		if days <= 0 || days > 90 {
			days = 7
		}
		base := now
		if salon.TrialEndsAt.After(base) {
			base = salon.TrialEndsAt
		}
		newTrialEnd := base.Add(time.Duration(days) * 24 * time.Hour)
		if _, err := tx.Exec(`
			UPDATE salons SET plan_code = ?, subscription_status = 'trialing', trial_ends_at = ?
			WHERE id = ?`, plan, db.FormatTime(newTrialEnd), id); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not extend trial")
			return
		}
	case "activate":
		if err := activateSalonSubscriptionTx(tx, id, plan, req.SubscriptionDays, req.PaymentMethod, req.ReferenceID, now); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not activate subscription")
			return
		}
	case "expire":
		past := db.FormatTime(now.Add(-time.Minute))
		if _, err := tx.Exec(`
			UPDATE salons SET subscription_status = 'expired', trial_ends_at = ?, current_period_end = ?
			WHERE id = ?`, past, past, id); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not expire salon")
			return
		}
	default:
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_ACTION", "Action must be change_plan, extend_trial, activate, or expire")
		return
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not commit subscription update")
		return
	}

	updated, _ := db.GetSalonByID(h.DB, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message":      "Subscription updated",
		"salon":        updated,
		"subscription": subscription.EvaluateAccess(updated, now),
	})
}

func (h *AdminHandler) DeleteSalon(w http.ResponseWriter, r *http.Request, id int64) {
	if _, err := db.GetSalonByID(h.DB, id); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Salon not found")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start deletion")
		return
	}
	defer func() { _ = tx.Rollback() }()

	// Delete in foreign-key order because invoices/appointments have ON DELETE RESTRICT on customers.
	stmts := []string{
		`DELETE FROM invoices WHERE salon_id = ?`,
		`DELETE FROM appointments WHERE salon_id = ?`,
		`DELETE FROM customers WHERE salon_id = ?`,
		`DELETE FROM services WHERE salon_id = ?`,
		`DELETE FROM service_categories WHERE salon_id = ?`,
		`DELETE FROM staff WHERE salon_id = ?`,
		`DELETE FROM subscription_payments WHERE salon_id = ?`,
		`DELETE FROM users WHERE salon_id = ?`,
		`DELETE FROM salons WHERE id = ?`,
	}
	for _, st := range stmts {
		if _, err := tx.Exec(st, id); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete salon data")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to finalize salon deletion")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"deleted": true, "id": id})
}

type adminPaymentItem struct {
	ID            int64  `json:"id"`
	SalonID       int64  `json:"salon_id"`
	SalonName     string `json:"salon_name"`
	SalonSlug     string `json:"salon_slug"`
	PlanCode      string `json:"plan_code"`
	AmountINR     int    `json:"amount_inr"`
	PaymentMethod string `json:"payment_method"`
	ReferenceID   string `json:"reference_id"`
	PeriodStart   string `json:"period_start"`
	PeriodEnd     string `json:"period_end"`
	CreatedAt     string `json:"created_at"`
	PaidDate      string `json:"paid_date"`
}

func (h *AdminHandler) PaymentReport(w http.ResponseWriter, r *http.Request) {
	now := h.Now().UTC()
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if len(to) != 10 {
		to = now.Format("2006-01-02")
	}
	if len(from) != 10 {
		from = now.AddDate(0, 0, -90).Format("2006-01-02")
	}
	planFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("plan")))
	methodFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("method")))
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))

	// Current active MRR across all salons
	var mrrINR, activeCount int
	sRows, err := h.DB.Query(`SELECT ` + salonAdminCols() + ` FROM salons`)
	if err == nil {
		defer sRows.Close()
		for sRows.Next() {
			s, err := scanSalonRow(sRows)
			if err != nil {
				continue
			}
			sub := subscription.EvaluateAccess(s, now)
			if sub.EffectiveStatus == subscription.StatusActive {
				activeCount++
				mrrINR += sub.MonthlyPriceINR
			}
		}
	}

	query := `
		SELECT sp.id, sp.salon_id, s.name, s.slug, sp.plan_code, sp.amount_inr,
		       sp.payment_method, sp.reference_id, sp.period_start, sp.period_end, sp.created_at
		FROM subscription_payments sp
		JOIN salons s ON s.id = sp.salon_id
		WHERE substr(sp.created_at, 1, 10) BETWEEN ? AND ?`
	args := []interface{}{from, to}
	if planFilter != "" {
		query += ` AND LOWER(sp.plan_code) = LOWER(?)`
		args = append(args, planFilter)
	}
	if methodFilter != "" {
		query += ` AND LOWER(sp.payment_method) = LOWER(?)`
		args = append(args, methodFilter)
	}
	query += ` ORDER BY sp.created_at DESC, sp.id DESC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load admin payment report")
		return
	}
	defer rows.Close()

	payments := make([]adminPaymentItem, 0)
	planTotals := map[string]struct {
		cnt int
		amt int
	}{}
	methodTotals := map[string]struct {
		cnt int
		amt int
	}{}
	monthTotals := map[string]struct {
		cnt int
		amt int
	}{}
	totalCollected := 0

	for rows.Next() {
		var p adminPaymentItem
		if err := rows.Scan(
			&p.ID, &p.SalonID, &p.SalonName, &p.SalonSlug, &p.PlanCode, &p.AmountINR,
			&p.PaymentMethod, &p.ReferenceID, &p.PeriodStart, &p.PeriodEnd, &p.CreatedAt,
		); err != nil {
			continue
		}
		if len(p.CreatedAt) >= 10 {
			p.PaidDate = p.CreatedAt[:10]
		}
		if q != "" {
			hay := strings.ToLower(p.SalonName + " " + p.SalonSlug + " " + p.ReferenceID)
			if !strings.Contains(hay, q) {
				continue
			}
		}

		payments = append(payments, p)
		totalCollected += p.AmountINR

		pt := planTotals[p.PlanCode]
		pt.cnt++
		pt.amt += p.AmountINR
		planTotals[p.PlanCode] = pt

		mt := methodTotals[p.PaymentMethod]
		mt.cnt++
		mt.amt += p.AmountINR
		methodTotals[p.PaymentMethod] = mt

		if len(p.PaidDate) >= 7 {
			ym := p.PaidDate[:7]
			mAgg := monthTotals[ym]
			mAgg.cnt++
			mAgg.amt += p.AmountINR
			monthTotals[ym] = mAgg
		}
	}

	if r.URL.Query().Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"admin-payment-report-%s-to-%s.csv\"", from, to))
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"Paid Date", "Reference ID", "Salon Name", "Salon ID", "Plan", "Method", "Amount (INR)", "Period Start", "Period End"})
		for _, p := range payments {
			_ = cw.Write([]string{
				p.PaidDate,
				p.ReferenceID,
				p.SalonName,
				p.SalonSlug,
				p.PlanCode,
				p.PaymentMethod,
				strconv.Itoa(p.AmountINR),
				p.PeriodStart,
				p.PeriodEnd,
			})
		}
		cw.Flush()
		return
	}

	type planBreakdownRow struct {
		PlanCode     string `json:"plan_code"`
		PlanName     string `json:"plan_name"`
		Transactions int    `json:"transactions"`
		AmountINR    int    `json:"amount_inr"`
	}
	byPlan := make([]planBreakdownRow, 0, 3)
	for _, spec := range subscription.OrderedPlans() {
		agg := planTotals[spec.Code]
		byPlan = append(byPlan, planBreakdownRow{
			PlanCode:     spec.Code,
			PlanName:     spec.Name,
			Transactions: agg.cnt,
			AmountINR:    agg.amt,
		})
	}

	type methodBreakdownRow struct {
		Method       string `json:"method"`
		Transactions int    `json:"transactions"`
		AmountINR    int    `json:"amount_inr"`
	}
	byMethod := make([]methodBreakdownRow, 0, len(methodTotals))
	for m, agg := range methodTotals {
		byMethod = append(byMethod, methodBreakdownRow{
			Method:       m,
			Transactions: agg.cnt,
			AmountINR:    agg.amt,
		})
	}
	sort.Slice(byMethod, func(i, j int) bool {
		return byMethod[i].AmountINR > byMethod[j].AmountINR
	})

	type monthRow struct {
		Month        string `json:"month"`
		MonthLabel   string `json:"month_label"`
		Transactions int    `json:"transactions"`
		AmountINR    int    `json:"amount_inr"`
	}
	monthKeys := make([]string, 0, len(monthTotals))
	for k := range monthTotals {
		monthKeys = append(monthKeys, k)
	}
	sort.Strings(monthKeys)
	byMonth := make([]monthRow, 0, len(monthKeys))
	for _, ym := range monthKeys {
		agg := monthTotals[ym]
		label := ym
		if t, err := time.Parse("2006-01", ym); err == nil {
			label = t.Format("Jan 2006")
		}
		byMonth = append(byMonth, monthRow{
			Month:        ym,
			MonthLabel:   label,
			Transactions: agg.cnt,
			AmountINR:    agg.amt,
		})
	}

	avgPayment := 0.0
	if len(payments) > 0 {
		avgPayment = httputil.Round2(float64(totalCollected) / float64(len(payments)))
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"from": from,
		"to":   to,
		"summary": map[string]interface{}{
			"total_transactions":  len(payments),
			"total_collected_inr": totalCollected,
			"avg_payment_inr":     avgPayment,
			"mrr_inr":             mrrINR,
			"active_paid_salons":  activeCount,
		},
		"by_plan":   byPlan,
		"by_method": byMethod,
		"by_month":  byMonth,
		"payments":  payments,
	})
}

func loadSalonStats(conn *sql.DB, salonID int64) adminSalonStats {
	var st adminSalonStats
	_ = conn.QueryRow(`SELECT COUNT(*) FROM customers WHERE salon_id = ?`, salonID).Scan(&st.Customers)
	_ = conn.QueryRow(`SELECT COUNT(*) FROM appointments WHERE salon_id = ?`, salonID).Scan(&st.Appointments)
	_ = conn.QueryRow(`SELECT COUNT(*), COALESCE(SUM(CASE WHEN payment_status != 'void' THEN paid_amount ELSE 0 END), 0) FROM invoices WHERE salon_id = ?`, salonID).Scan(&st.Invoices, &st.PaidSalesINR)
	_ = conn.QueryRow(`SELECT COUNT(*) FROM services WHERE salon_id = ?`, salonID).Scan(&st.Services)
	_ = conn.QueryRow(`SELECT COUNT(*) FROM staff WHERE salon_id = ?`, salonID).Scan(&st.Staff)
	_ = conn.QueryRow(`SELECT COALESCE(SUM(amount_inr), 0) FROM subscription_payments WHERE salon_id = ?`, salonID).Scan(&st.SubscriptionPaidINR)
	st.PaidSalesINR = httputil.Round2(st.PaidSalesINR)
	return st
}

func salonAdminCols() string {
	return `id, slug, name, owner_name, phone, email, address, city,
	state, pincode, tagline, gst_number, opening_hours, website, instagram, about, logo_url, upi_id,
	plan_code, subscription_status, trial_started_at, trial_ends_at,
	current_period_start, current_period_end, created_at`
}

func scanSalonRow(rows *sql.Rows) (models.Salon, error) {
	var s models.Salon
	var trialStart, trialEnd, createdAt string
	var periodStart, periodEnd sql.NullString

	err := rows.Scan(
		&s.ID, &s.Slug, &s.Name, &s.OwnerName, &s.Phone, &s.Email, &s.Address, &s.City,
		&s.State, &s.Pincode, &s.Tagline, &s.GSTNumber, &s.OpeningHours, &s.Website, &s.Instagram, &s.About, &s.LogoURL, &s.UPIID,
		&s.PlanCode, &s.SubscriptionStatus, &trialStart, &trialEnd,
		&periodStart, &periodEnd, &createdAt,
	)
	if err != nil {
		return s, err
	}
	s.TrialStartedAt = db.ParseTime(trialStart)
	s.TrialEndsAt = db.ParseTime(trialEnd)
	s.CreatedAt = db.ParseTime(createdAt)
	if periodStart.Valid && periodStart.String != "" {
		t := db.ParseTime(periodStart.String)
		s.CurrentPeriodStart = &t
	}
	if periodEnd.Valid && periodEnd.String != "" {
		t := db.ParseTime(periodEnd.String)
		s.CurrentPeriodEnd = &t
	}
	return s, nil
}

func (h *AdminHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"collection": db.GetPlatformCollectionSettings(h.DB),
	})
}

func (h *AdminHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req models.PlatformCollectionSettings
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.UPIName) == "" {
		req.UPIName = "DnyansonsDesk"
	}
	if strings.TrimSpace(req.WhatsAppNumber) == "" {
		req.WhatsAppNumber = "918459504084"
	}
	if err := db.SavePlatformCollectionSettings(h.DB, req, h.Now().UTC()); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save collection settings")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message":    "Collection settings updated",
		"collection": db.GetPlatformCollectionSettings(h.DB),
	})
}

func (h *AdminHandler) ListSubscriptionRequests(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	rows, err := h.DB.Query(`
		SELECT sr.id, sr.salon_id, s.name, s.slug, s.owner_name, s.phone,
		       sr.plan_code, sr.amount_inr, sr.payment_method, sr.reference_id,
		       sr.note, sr.status, sr.admin_note, sr.created_at, sr.reviewed_at
		FROM subscription_requests sr
		JOIN salons s ON s.id = sr.salon_id
		ORDER BY CASE WHEN sr.status = 'pending' THEN 0 ELSE 1 END, sr.id DESC
		LIMIT 150`)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load payment requests")
		return
	}
	defer rows.Close()

	requests := make([]models.SubscriptionRequest, 0)
	pendingCount := 0
	for rows.Next() {
		var rq models.SubscriptionRequest
		var ca string
		var ra sql.NullString
		if rows.Scan(
			&rq.ID, &rq.SalonID, &rq.SalonName, &rq.SalonSlug, &rq.OwnerName, &rq.OwnerPhone,
			&rq.PlanCode, &rq.AmountINR, &rq.PaymentMethod, &rq.ReferenceID,
			&rq.Note, &rq.Status, &rq.AdminNote, &ca, &ra,
		) != nil {
			continue
		}
		rq.CreatedAt = db.ParseTime(ca)
		if ra.Valid && ra.String != "" {
			t := db.ParseTime(ra.String)
			rq.ReviewedAt = &t
		}
		if rq.Status == "pending" {
			pendingCount++
		}
		if statusFilter != "" && rq.Status != statusFilter {
			continue
		}
		requests = append(requests, rq)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"pending_count": pendingCount,
		"requests":      requests,
	})
}

type reviewSubRequestBody struct {
	Action        string `json:"action"` // approve | reject
	Days          int    `json:"days"`
	PaymentMethod string `json:"payment_method"`
	ReferenceID   string `json:"reference_id"`
	AdminNote     string `json:"admin_note"`
}

func (h *AdminHandler) ReviewSubscriptionRequest(w http.ResponseWriter, r *http.Request, reqID int64) {
	var body reviewSubRequestBody
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	action := strings.ToLower(strings.TrimSpace(body.Action))
	if action != "approve" && action != "reject" {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_ACTION", "Action must be approve or reject")
		return
	}

	var rq models.SubscriptionRequest
	var ca string
	err := h.DB.QueryRow(`
		SELECT id, salon_id, plan_code, amount_inr, payment_method, reference_id, note, status, created_at
		FROM subscription_requests WHERE id = ?`, reqID,
	).Scan(&rq.ID, &rq.SalonID, &rq.PlanCode, &rq.AmountINR, &rq.PaymentMethod, &rq.ReferenceID, &rq.Note, &rq.Status, &ca)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Subscription request not found")
		return
	}
	if rq.Status != "pending" {
		httputil.WriteError(w, http.StatusConflict, "ALREADY_REVIEWED", "This payment request has already been reviewed")
		return
	}

	now := h.Now().UTC()
	adminNote := strings.TrimSpace(body.AdminNote)
	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if action == "approve" {
		method := strings.TrimSpace(body.PaymentMethod)
		if method == "" {
			method = rq.PaymentMethod
		}
		ref := strings.TrimSpace(body.ReferenceID)
		if ref == "" {
			ref = rq.ReferenceID
		}
		if err := activateSalonSubscriptionTx(tx, rq.SalonID, rq.PlanCode, body.Days, method, ref, now); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not activate salon subscription")
			return
		}
		if _, err := tx.Exec(`
			UPDATE subscription_requests SET status = 'approved', admin_note = ?, reviewed_at = ?
			WHERE id = ?`, adminNote, db.FormatTime(now), reqID,
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not mark request approved")
			return
		}
	} else {
		if _, err := tx.Exec(`
			UPDATE subscription_requests SET status = 'rejected', admin_note = ?, reviewed_at = ?
			WHERE id = ?`, adminNote, db.FormatTime(now), reqID,
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not mark request rejected")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to save review decision")
		return
	}

	salon, _ := db.GetSalonByID(h.DB, rq.SalonID)
	sub := subscription.EvaluateAccess(salon, now)
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"message":      fmt.Sprintf("Request %sd for %s", action, salon.Name),
		"salon":        salon,
		"subscription": sub,
	})
}

