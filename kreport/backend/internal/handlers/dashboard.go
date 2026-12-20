package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"kreport/internal/auth"
	"kreport/internal/httputil"
	"kreport/internal/models"
)

type DashboardHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type dashDayPoint struct {
	Date      string  `json:"date"`
	Label     string  `json:"label"`
	Entries   int     `json:"entries"`
	BilledINR float64 `json:"billed_inr"`
	PaidINR   float64 `json:"paid_inr"`
}

type dashStatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days != 7 && days != 30 {
		days = 14
	}

	now := h.Now()
	today := now.Format("2006-01-02")
	from := now.AddDate(0, 0, -(days - 1)).Format("2006-01-02")

	var totalClients, totalServices, totalEntries, todayEntries, pendingEntries, completedEntries int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM clients`).Scan(&totalClients)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM services WHERE is_active = 1`).Scan(&totalServices)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM data_entries WHERE status != 'cancelled'`).Scan(&totalEntries)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM data_entries WHERE entry_date = ? AND status != 'cancelled'`, today).Scan(&todayEntries)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM data_entries WHERE status IN ('pending', 'in_progress')`).Scan(&pendingEntries)
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM data_entries WHERE status IN ('completed', 'delivered')`).Scan(&completedEntries)

	var totalBills, unpaidBills int
	var totalBilled, totalCollected, todayCollected float64
	_ = h.DB.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(total_amount), 0), COALESCE(SUM(paid_amount), 0)
		FROM bills WHERE payment_status != 'void'`,
	).Scan(&totalBills, &totalBilled, &totalCollected)
	_ = h.DB.QueryRow(`
		SELECT COUNT(*) FROM bills WHERE payment_status IN ('unpaid', 'partial')`,
	).Scan(&unpaidBills)
	_ = h.DB.QueryRow(`
		SELECT COALESCE(SUM(paid_amount), 0) FROM bills WHERE bill_date = ? AND payment_status != 'void'`, today,
	).Scan(&todayCollected)

	var feedbackCount int
	var avgRating float64
	_ = h.DB.QueryRow(`SELECT COUNT(*), COALESCE(AVG(rating), 0) FROM feedbacks`).Scan(&feedbackCount, &avgRating)

	// Build daily series
	dayMap := make(map[string]*dashDayPoint, days)
	orderedDates := make([]string, 0, days)
	start, _ := time.Parse("2006-01-02", from)
	for i := 0; i < days; i++ {
		d := start.AddDate(0, 0, i)
		iso := d.Format("2006-01-02")
		dayMap[iso] = &dashDayPoint{
			Date:  iso,
			Label: d.Format("02 Jan"),
		}
		orderedDates = append(orderedDates, iso)
	}

	eRows, err := h.DB.Query(`
		SELECT entry_date, COUNT(*)
		FROM data_entries
		WHERE entry_date >= ? AND entry_date <= ? AND status != 'cancelled'
		GROUP BY entry_date`, from, today)
	if err == nil {
		defer eRows.Close()
		for eRows.Next() {
			var dt string
			var cnt int
			if eRows.Scan(&dt, &cnt) == nil {
				if p, ok := dayMap[dt]; ok {
					p.Entries = cnt
				}
			}
		}
	}

	bRows, err := h.DB.Query(`
		SELECT bill_date, COALESCE(SUM(total_amount), 0), COALESCE(SUM(paid_amount), 0)
		FROM bills
		WHERE bill_date >= ? AND bill_date <= ? AND payment_status != 'void'
		GROUP BY bill_date`, from, today)
	if err == nil {
		defer bRows.Close()
		for bRows.Next() {
			var dt string
			var billed, paid float64
			if bRows.Scan(&dt, &billed, &paid) == nil {
				if p, ok := dayMap[dt]; ok {
					p.BilledINR = httputil.Round2(billed)
					p.PaidINR = httputil.Round2(paid)
				}
			}
		}
	}

	trend := make([]dashDayPoint, 0, len(orderedDates))
	for _, dt := range orderedDates {
		trend = append(trend, *dayMap[dt])
	}

	// Payment methods split
	payMethods := []payMethodStat{}
	pmRows, err := h.DB.Query(`
		SELECT CASE WHEN payment_method = '' THEN 'unpaid' ELSE payment_method END AS pm,
			COUNT(*), COALESCE(SUM(paid_amount), 0)
		FROM bills WHERE payment_status != 'void'
		GROUP BY pm ORDER BY 3 DESC`)
	if err == nil {
		defer pmRows.Close()
		for pmRows.Next() {
			var pm payMethodStat
			if pmRows.Scan(&pm.Method, &pm.Bills, &pm.AmountINR) == nil {
				pm.AmountINR = httputil.Round2(pm.AmountINR)
				payMethods = append(payMethods, pm)
			}
		}
	}

	// Top services
	topServices := []serviceStat{}
	tsRows, err := h.DB.Query(`
		SELECT service_name, COALESCE(SUM(quantity), 0), COALESCE(SUM(total_charges), 0)
		FROM data_entries WHERE status != 'cancelled'
		GROUP BY service_name ORDER BY 3 DESC LIMIT 5`)
	if err == nil {
		defer tsRows.Close()
		for tsRows.Next() {
			var s serviceStat
			if tsRows.Scan(&s.ServiceName, &s.Count, &s.RevenueINR) == nil {
				s.RevenueINR = httputil.Round2(s.RevenueINR)
				topServices = append(topServices, s)
			}
		}
	}

	// Entry status breakdown
	statusBreakdown := []dashStatusCount{}
	stRows, err := h.DB.Query(`
		SELECT status, COUNT(*) FROM data_entries GROUP BY status ORDER BY 2 DESC`)
	if err == nil {
		defer stRows.Close()
		for stRows.Next() {
			var sc dashStatusCount
			if stRows.Scan(&sc.Status, &sc.Count) == nil {
				statusBreakdown = append(statusBreakdown, sc)
			}
		}
	}

	recentEntries, _ := loadEntries(h.DB, entryFilter{Limit: 6})
	if recentEntries == nil {
		recentEntries = []models.DataEntry{}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"days": days,
		"counters": map[string]interface{}{
			"total_clients":     totalClients,
			"active_services":   totalServices,
			"total_entries":     totalEntries,
			"today_entries":     todayEntries,
			"pending_entries":   pendingEntries,
			"completed_entries": completedEntries,
			"total_bills":       totalBills,
			"unpaid_bills":      unpaidBills,
			"total_billed":      httputil.Round2(totalBilled),
			"total_collected":   httputil.Round2(totalCollected),
			"pending_due":       httputil.Round2(totalBilled - totalCollected),
			"today_collected":   httputil.Round2(todayCollected),
			"feedback_count":    feedbackCount,
			"average_rating":    httputil.Round2(avgRating),
		},
		"trend":            trend,
		"payment_methods":  payMethods,
		"top_services":     topServices,
		"status_breakdown": statusBreakdown,
		"recent_entries":   recentEntries,
	})
}
