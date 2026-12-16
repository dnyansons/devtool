package handlers

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"salon/internal/auth"
	"salon/internal/httputil"
	"salon/internal/subscription"
)

type ReportsHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type DailySalesRow struct {
	Date         string  `json:"date"`
	Appointments int     `json:"appointments"`
	Invoices     int     `json:"invoices"`
	BilledINR    float64 `json:"billed_inr"`
	PaidINR      float64 `json:"paid_inr"`
	PendingINR   float64 `json:"pending_inr"`
}

type MonthlySalesRow struct {
	Month        string  `json:"month"`
	MonthLabel   string  `json:"month_label"`
	Appointments int     `json:"appointments"`
	Invoices     int     `json:"invoices"`
	BilledINR    float64 `json:"billed_inr"`
	PaidINR      float64 `json:"paid_inr"`
	PendingINR   float64 `json:"pending_inr"`
	AvgTicketINR float64 `json:"avg_ticket_inr"`
}

type TopServiceRow struct {
	Name       string  `json:"name"`
	Qty        int     `json:"qty"`
	RevenueINR float64 `json:"revenue_inr"`
}

type PaymentMethodRow struct {
	Method   string  `json:"method"`
	Invoices int     `json:"invoices"`
	PaidINR  float64 `json:"paid_inr"`
}

func (h *ReportsHandler) Daily(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	now := h.Now()
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if len(to) != 10 {
		to = now.Format("2006-01-02")
	}
	if len(from) != 10 {
		from = now.AddDate(0, 0, -13).Format("2006-01-02")
	}

	// Appointment counts per date
	apptCounts := make(map[string]int)
	aRows, err := h.DB.Query(`
		SELECT appointment_date, COUNT(*)
		FROM appointments
		WHERE salon_id = ? AND appointment_date BETWEEN ? AND ? AND status != 'cancelled'
		GROUP BY appointment_date`, ac.Salon.ID, from, to)
	if err == nil {
		defer aRows.Close()
		for aRows.Next() {
			var d string
			var cnt int
			if aRows.Scan(&d, &cnt) == nil {
				apptCounts[d] = cnt
			}
		}
	}

	// Invoice sales per date
	type invAgg struct {
		cnt     int
		billed  float64
		paid    float64
		pending float64
	}
	invMap := make(map[string]invAgg)
	iRows, err := h.DB.Query(`
		SELECT invoice_date,
			COUNT(*),
			COALESCE(SUM(total_amount), 0),
			COALESCE(SUM(paid_amount), 0),
			COALESCE(SUM(CASE WHEN payment_status IN ('unpaid', 'partial') THEN (total_amount - paid_amount) ELSE 0 END), 0)
		FROM invoices
		WHERE salon_id = ? AND invoice_date BETWEEN ? AND ? AND payment_status != 'void'
		GROUP BY invoice_date`, ac.Salon.ID, from, to)
	if err == nil {
		defer iRows.Close()
		for iRows.Next() {
			var d string
			var agg invAgg
			if iRows.Scan(&d, &agg.cnt, &agg.billed, &agg.paid, &agg.pending) == nil {
				invMap[d] = agg
			}
		}
	}

	// Build contiguous day series
	startDate, err1 := time.Parse("2006-01-02", from)
	endDate, err2 := time.Parse("2006-01-02", to)
	dailyRows := make([]DailySalesRow, 0)
	var totalPaid, totalBilled, totalPending float64
	var totalInvoices, totalAppts int

	if err1 == nil && err2 == nil && !endDate.Before(startDate) && endDate.Sub(startDate) <= 90*24*time.Hour {
		for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
			ds := d.Format("2006-01-02")
			agg := invMap[ds]
			appts := apptCounts[ds]
			row := DailySalesRow{
				Date:         ds,
				Appointments: appts,
				Invoices:     agg.cnt,
				BilledINR:    httputil.Round2(agg.billed),
				PaidINR:      httputil.Round2(agg.paid),
				PendingINR:   httputil.Round2(agg.pending),
			}
			totalAppts += appts
			totalInvoices += agg.cnt
			totalBilled += row.BilledINR
			totalPaid += row.PaidINR
			totalPending += row.PendingINR
			dailyRows = append(dailyRows, row)
		}
	}

	if r.URL.Query().Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"daily-sales-%s-to-%s.csv\"", from, to))
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"Date", "Appointments", "Invoices", "Billed (INR)", "Paid (INR)", "Pending (INR)"})
		for _, row := range dailyRows {
			_ = cw.Write([]string{
				row.Date,
				strconv.Itoa(row.Appointments),
				strconv.Itoa(row.Invoices),
				fmt.Sprintf("%.2f", row.BilledINR),
				fmt.Sprintf("%.2f", row.PaidINR),
				fmt.Sprintf("%.2f", row.PendingINR),
			})
		}
		cw.Flush()
		return
	}

	topServices := loadTopServices(h.DB, ac.Salon.ID, from, to)
	payMethods := loadPaymentMethodSplit(h.DB, ac.Salon.ID, from, to)

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"from": from,
		"to":   to,
		"summary": map[string]interface{}{
			"appointments": totalAppts,
			"invoices":     totalInvoices,
			"billed_inr":   httputil.Round2(totalBilled),
			"paid_inr":     httputil.Round2(totalPaid),
			"pending_inr":  httputil.Round2(totalPending),
		},
		"days":            dailyRows,
		"top_services":    topServices,
		"payment_methods": payMethods,
	})
}

func (h *ReportsHandler) Monthly(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	year := h.Now().Year()
	if qy := r.URL.Query().Get("year"); qy != "" {
		if parsed, err := strconv.Atoi(qy); err == nil && parsed >= 2020 && parsed <= 2100 {
			year = parsed
		}
	}
	from := fmt.Sprintf("%04d-01-01", year)
	to := fmt.Sprintf("%04d-12-31", year)

	apptMonths := make(map[string]int)
	aRows, err := h.DB.Query(`
		SELECT substr(appointment_date, 1, 7) AS ym, COUNT(*)
		FROM appointments
		WHERE salon_id = ? AND appointment_date BETWEEN ? AND ? AND status != 'cancelled'
		GROUP BY ym`, ac.Salon.ID, from, to)
	if err == nil {
		defer aRows.Close()
		for aRows.Next() {
			var ym string
			var cnt int
			if aRows.Scan(&ym, &cnt) == nil {
				apptMonths[ym] = cnt
			}
		}
	}

	type invAgg struct {
		cnt     int
		billed  float64
		paid    float64
		pending float64
	}
	invMap := make(map[string]invAgg)
	iRows, err := h.DB.Query(`
		SELECT substr(invoice_date, 1, 7) AS ym,
			COUNT(*),
			COALESCE(SUM(total_amount), 0),
			COALESCE(SUM(paid_amount), 0),
			COALESCE(SUM(CASE WHEN payment_status IN ('unpaid', 'partial') THEN (total_amount - paid_amount) ELSE 0 END), 0)
		FROM invoices
		WHERE salon_id = ? AND invoice_date BETWEEN ? AND ? AND payment_status != 'void'
		GROUP BY ym`, ac.Salon.ID, from, to)
	if err == nil {
		defer iRows.Close()
		for iRows.Next() {
			var ym string
			var agg invAgg
			if iRows.Scan(&ym, &agg.cnt, &agg.billed, &agg.paid, &agg.pending) == nil {
				invMap[ym] = agg
			}
		}
	}

	months := make([]MonthlySalesRow, 0, 12)
	var totalBilled, totalPaid, totalPending float64
	var totalInvoices, totalAppts int
	for m := 1; m <= 12; m++ {
		ym := fmt.Sprintf("%04d-%02d", year, m)
		label := time.Date(year, time.Month(m), 1, 0, 0, 0, 0, time.UTC).Format("Jan 2006")
		agg := invMap[ym]
		appts := apptMonths[ym]
		avgTicket := 0.0
		if agg.cnt > 0 {
			avgTicket = httputil.Round2(agg.billed / float64(agg.cnt))
		}
		row := MonthlySalesRow{
			Month:        ym,
			MonthLabel:   label,
			Appointments: appts,
			Invoices:     agg.cnt,
			BilledINR:    httputil.Round2(agg.billed),
			PaidINR:      httputil.Round2(agg.paid),
			PendingINR:   httputil.Round2(agg.pending),
			AvgTicketINR: avgTicket,
		}
		totalAppts += appts
		totalInvoices += agg.cnt
		totalBilled += row.BilledINR
		totalPaid += row.PaidINR
		totalPending += row.PendingINR
		months = append(months, row)
	}

	if r.URL.Query().Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"monthly-sales-%04d.csv\"", year))
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"Month", "Appointments", "Invoices", "Billed (INR)", "Paid (INR)", "Pending (INR)", "Avg Ticket (INR)"})
		for _, row := range months {
			_ = cw.Write([]string{
				row.MonthLabel,
				strconv.Itoa(row.Appointments),
				strconv.Itoa(row.Invoices),
				fmt.Sprintf("%.2f", row.BilledINR),
				fmt.Sprintf("%.2f", row.PaidINR),
				fmt.Sprintf("%.2f", row.PendingINR),
				fmt.Sprintf("%.2f", row.AvgTicketINR),
			})
		}
		cw.Flush()
		return
	}

	topServices := loadTopServices(h.DB, ac.Salon.ID, from, to)
	payMethods := loadPaymentMethodSplit(h.DB, ac.Salon.ID, from, to)

	staffUnlocked := subscription.HasModule(ac.Subscription, subscription.ModuleStaff)
	staffSummary := make([]map[string]interface{}, 0)
	if staffUnlocked {
		sRows, err := h.DB.Query(`
			SELECT st.name, COALESCE(SUM(ii.line_total), 0), COALESCE(SUM(ii.commission_amount), 0)
			FROM invoice_items ii
			JOIN invoices i ON i.id = ii.invoice_id
			JOIN staff st ON st.id = ii.staff_id
			WHERE i.salon_id = ? AND st.salon_id = ? AND i.invoice_date BETWEEN ? AND ? AND i.payment_status = 'paid'
			GROUP BY st.id, st.name
			ORDER BY SUM(ii.line_total) DESC`, ac.Salon.ID, ac.Salon.ID, from, to)
		if err == nil {
			defer sRows.Close()
			for sRows.Next() {
				var name string
				var sales, comm float64
				if sRows.Scan(&name, &sales, &comm) == nil {
					staffSummary = append(staffSummary, map[string]interface{}{
						"staff_name":     name,
						"sales_inr":      httputil.Round2(sales),
						"commission_inr": httputil.Round2(comm),
					})
				}
			}
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"year": year,
		"summary": map[string]interface{}{
			"appointments": totalAppts,
			"invoices":     totalInvoices,
			"billed_inr":   httputil.Round2(totalBilled),
			"paid_inr":     httputil.Round2(totalPaid),
			"pending_inr":  httputil.Round2(totalPending),
		},
		"months":          months,
		"top_services":    topServices,
		"payment_methods": payMethods,
		"staff_unlocked":  staffUnlocked,
		"staff_summary":   staffSummary,
	})
}

func loadTopServices(conn *sql.DB, salonID int64, from, to string) []TopServiceRow {
	list := make([]TopServiceRow, 0)
	rows, err := conn.Query(`
		SELECT ii.description, COALESCE(SUM(ii.qty), 0), COALESCE(SUM(ii.line_total), 0)
		FROM invoice_items ii
		JOIN invoices i ON i.id = ii.invoice_id
		WHERE i.salon_id = ? AND i.invoice_date BETWEEN ? AND ? AND i.payment_status != 'void'
		GROUP BY ii.description
		ORDER BY SUM(ii.line_total) DESC
		LIMIT 6`, salonID, from, to)
	if err != nil {
		return list
	}
	defer rows.Close()
	for rows.Next() {
		var r TopServiceRow
		if rows.Scan(&r.Name, &r.Qty, &r.RevenueINR) == nil {
			r.RevenueINR = httputil.Round2(r.RevenueINR)
			list = append(list, r)
		}
	}
	return list
}

func loadPaymentMethodSplit(conn *sql.DB, salonID int64, from, to string) []PaymentMethodRow {
	list := make([]PaymentMethodRow, 0)
	rows, err := conn.Query(`
		SELECT CASE WHEN payment_method = '' THEN 'unpaid' ELSE payment_method END AS method,
		       COUNT(*), COALESCE(SUM(paid_amount), 0)
		FROM invoices
		WHERE salon_id = ? AND invoice_date BETWEEN ? AND ? AND payment_status != 'void'
		GROUP BY method
		ORDER BY SUM(paid_amount) DESC`, salonID, from, to)
	if err != nil {
		return list
	}
	defer rows.Close()
	for rows.Next() {
		var r PaymentMethodRow
		if rows.Scan(&r.Method, &r.Invoices, &r.PaidINR) == nil {
			r.PaidINR = httputil.Round2(r.PaidINR)
			list = append(list, r)
		}
	}
	return list
}
