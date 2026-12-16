package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"salon/internal/auth"
	"salon/internal/httputil"
	"salon/internal/models"
	"salon/internal/subscription"
)

type DashboardHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	today := h.Now().Format("2006-01-02")
	if qDate := r.URL.Query().Get("date"); len(qDate) == 10 {
		today = qDate
	}

	var totalAppts, scheduledAppts, completedAppts, cancelledAppts int
	_ = h.DB.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status IN ('scheduled', 'in_progress') THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status IN ('cancelled', 'no_show') THEN 1 ELSE 0 END), 0)
		FROM appointments
		WHERE salon_id = ? AND appointment_date = ?`,
		ac.Salon.ID, today,
	).Scan(&totalAppts, &scheduledAppts, &completedAppts, &cancelledAppts)

	var totalCustomers, totalServices int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM customers WHERE salon_id = ?`, ac.Salon.ID).Scan(&totalCustomers)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM services WHERE salon_id = ? AND is_active = 1`, ac.Salon.ID).Scan(&totalServices)

	todayAppts, err := loadAppointments(h.DB, ac.Salon.ID, today, today, "")
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load today's appointments")
		return
	}

	salesUnlocked := subscription.HasModule(ac.Subscription, subscription.ModuleBilling)
	var dailyPaidSales, dailyPendingSales float64
	var dailyInvoices int
	recentInvoices := make([]models.Invoice, 0)

	if salesUnlocked {
		_ = h.DB.QueryRow(`
			SELECT
				COUNT(*),
				COALESCE(SUM(CASE WHEN payment_status != 'void' THEN paid_amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN payment_status IN ('unpaid', 'partial') THEN (total_amount - paid_amount) ELSE 0 END), 0)
			FROM invoices
			WHERE salon_id = ? AND invoice_date = ?`,
			ac.Salon.ID, today,
		).Scan(&dailyInvoices, &dailyPaidSales, &dailyPendingSales)

		recentInvoices, _ = loadInvoices(h.DB, ac.Salon.ID, "", "", "", 5)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"date":                today,
		"sales_unlocked":      salesUnlocked,
		"daily_paid_sales":    httputil.Round2(dailyPaidSales),
		"daily_pending_sales": httputil.Round2(dailyPendingSales),
		"daily_invoices":      dailyInvoices,
		"today_appointments": map[string]int{
			"total":     totalAppts,
			"upcoming":  scheduledAppts,
			"completed": completedAppts,
			"cancelled": cancelledAppts,
		},
		"total_customers":    totalCustomers,
		"active_services":    totalServices,
		"appointments":       todayAppts,
		"recent_invoices":    recentInvoices,
		"subscription":       ac.Subscription,
	})
}
