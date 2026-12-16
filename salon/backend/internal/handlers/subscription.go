package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"salon/internal/auth"
	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
	"salon/internal/subscription"
)

type SubscriptionHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	rows, err := h.DB.Query(`
		SELECT id, salon_id, plan_code, amount_inr, payment_method, reference_id, period_start, period_end, created_at
		FROM subscription_payments
		WHERE salon_id = ?
		ORDER BY id DESC LIMIT 20`, ac.Salon.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load payment history")
		return
	}
	defer rows.Close()

	payments := make([]models.SubscriptionPayment, 0)
	for rows.Next() {
		var p models.SubscriptionPayment
		var ps, pe, ca string
		if err := rows.Scan(&p.ID, &p.SalonID, &p.PlanCode, &p.AmountINR, &p.PaymentMethod, &p.ReferenceID, &ps, &pe, &ca); err != nil {
			continue
		}
		p.PeriodStart = db.ParseTime(ps)
		p.PeriodEnd = db.ParseTime(pe)
		p.CreatedAt = db.ParseTime(ca)
		payments = append(payments, p)
	}

	requests := make([]models.SubscriptionRequest, 0)
	reqRows, err := h.DB.Query(`
		SELECT id, salon_id, plan_code, amount_inr, payment_method, reference_id, note, status, admin_note, created_at, reviewed_at
		FROM subscription_requests
		WHERE salon_id = ?
		ORDER BY id DESC LIMIT 10`, ac.Salon.ID)
	if err == nil {
		defer reqRows.Close()
		for reqRows.Next() {
			var rq models.SubscriptionRequest
			var ca string
			var ra sql.NullString
			if reqRows.Scan(&rq.ID, &rq.SalonID, &rq.PlanCode, &rq.AmountINR, &rq.PaymentMethod, &rq.ReferenceID, &rq.Note, &rq.Status, &rq.AdminNote, &ca, &ra) == nil {
				rq.CreatedAt = db.ParseTime(ca)
				if ra.Valid && ra.String != "" {
					t := db.ParseTime(ra.String)
					rq.ReviewedAt = &t
				}
				requests = append(requests, rq)
			}
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"subscription": ac.Subscription,
		"plans":        subscription.OrderedPlans(),
		"payments":     payments,
		"requests":     requests,
		"collection":   db.GetPlatformCollectionSettings(h.DB),
	})
}

type createSubscriptionRequestBody struct {
	PlanCode      string `json:"plan_code"`
	PaymentMethod string `json:"payment_method"`
	ReferenceID   string `json:"reference_id"`
	Note          string `json:"note"`
}

func (h *SubscriptionHandler) CreateRequest(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req createSubscriptionRequestBody
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.PlanCode = strings.ToLower(strings.TrimSpace(req.PlanCode))
	req.PaymentMethod = strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	req.ReferenceID = strings.TrimSpace(req.ReferenceID)
	req.Note = strings.TrimSpace(req.Note)

	if req.PaymentMethod == "" {
		req.PaymentMethod = "upi"
	}
	if !subscription.IsValidPlan(req.PlanCode) {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_PLAN", "Plan must be basic, standard, or premium")
		return
	}
	switch req.PaymentMethod {
	case "upi", "bank_transfer", "whatsapp", "cash":
	default:
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_METHOD", "Payment method must be upi, bank_transfer, whatsapp, or cash")
		return
	}

	if (req.PaymentMethod == "upi" || req.PaymentMethod == "bank_transfer") && len(req.ReferenceID) < 4 {
		httputil.WriteError(w, http.StatusBadRequest, "REFERENCE_REQUIRED", "Please enter your UPI UTR / Bank Transaction Reference ID (at least 4 characters)")
		return
	}

	now := h.Now().UTC()
	if req.ReferenceID == "" {
		req.ReferenceID = fmt.Sprintf("REQ-%d-%d", ac.Salon.ID, now.Unix())
	}
	spec := subscription.Plans[req.PlanCode]

	res, err := h.DB.Exec(`
		INSERT INTO subscription_requests (salon_id, plan_code, amount_inr, payment_method, reference_id, note, status, admin_note, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'pending', '', ?)`,
		ac.Salon.ID, req.PlanCode, spec.MonthlyPriceINR, req.PaymentMethod, req.ReferenceID, req.Note, db.FormatTime(now),
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not submit activation request")
		return
	}
	id, _ := res.LastInsertId()

	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"message": fmt.Sprintf("Payment request submitted for %s (₹%d/month). Platform Admin will verify & activate your plan shortly.", spec.Name, spec.MonthlyPriceINR),
		"request": models.SubscriptionRequest{
			ID:            id,
			SalonID:       ac.Salon.ID,
			PlanCode:      req.PlanCode,
			AmountINR:     spec.MonthlyPriceINR,
			PaymentMethod: req.PaymentMethod,
			ReferenceID:   req.ReferenceID,
			Note:          req.Note,
			Status:        "pending",
			CreatedAt:     now,
		},
	})
}

func (h *SubscriptionHandler) Activate(w http.ResponseWriter, r *http.Request) {
	httputil.WriteError(
		w,
		http.StatusForbidden,
		"ADMIN_VERIFICATION_REQUIRED",
		"Manual payment verification is active. Pay via UPI / Bank Transfer, submit your UTR/reference or WhatsApp screenshot, and DnyansonsDesk Admin will activate your subscription from /admin.",
	)
}
