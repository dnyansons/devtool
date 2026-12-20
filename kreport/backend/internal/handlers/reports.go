package handlers

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"kreport/internal/auth"
	"kreport/internal/httputil"
)

type ReportsHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type periodRow struct {
	Label      string  `json:"label"`
	Entries    int     `json:"entries"`
	Bills      int     `json:"bills"`
	BilledINR  float64 `json:"billed_inr"`
	PaidINR    float64 `json:"paid_inr"`
	PendingINR float64 `json:"pending_inr"`
}

type serviceStat struct {
	ServiceName string  `json:"service_name"`
	Count       int     `json:"count"`
	RevenueINR  float64 `json:"revenue_inr"`
}

type clientStat struct {
	ClientID    int64   `json:"client_id"`
	ClientCode  string  `json:"client_code"`
	ClientName  string  `json:"client_name"`
	Mobile      string  `json:"mobile"`
	Entries     int     `json:"entries"`
	BilledINR   float64 `json:"billed_inr"`
	PaidINR     float64 `json:"paid_inr"`
	PendingINR  float64 `json:"pending_inr"`
}

type payMethodStat struct {
	Method    string  `json:"method"`
	Bills     int     `json:"bills"`
	AmountINR float64 `json:"amount_inr"`
}

func (h *ReportsHandler) Entries(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	now := h.Now()
	from := strings.TrimSpace(r.URL.Query().Get("from"))
	to := strings.TrimSpace(r.URL.Query().Get("to"))
	if from == "" {
		from = now.AddDate(0, 0, -29).Format("2006-01-02")
	}
	if to == "" {
		to = now.Format("2006-01-02")
	}
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	clientID, _ := strconv.ParseInt(r.URL.Query().Get("client_id"), 10, 64)

	entries, err := loadEntries(h.DB, entryFilter{
		ClientID: clientID,
		Status:   status,
		From:     from,
		To:       to,
		Query:    q,
		Limit:    500,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not generate entry report")
		return
	}

	var totalAmount float64
	completed, pending, billed := 0, 0, 0
	for _, e := range entries {
		totalAmount += e.TotalCharges
		if e.Status == "completed" || e.Status == "delivered" {
			completed++
		} else if e.Status == "pending" || e.Status == "in_progress" {
			pending++
		}
		if e.BillID != nil {
			billed++
		}
	}

	if r.URL.Query().Get("format") == "csv" {
		var buf bytes.Buffer
		cw := csv.NewWriter(&buf)
		_ = cw.Write([]string{"Entry No", "Date", "Client Code", "Client Name", "Mobile", "Aadhaar", "Service", "Ref No", "Qty", "Charges", "Extra", "Total", "Status", "Bill No", "Payment Status", "Remarks"})
		for _, e := range entries {
			_ = cw.Write([]string{
				e.EntryNumber,
				e.EntryDate,
				e.ClientCode,
				e.ClientName,
				e.ClientMobile,
				e.ClientAadhar,
				e.ServiceName,
				e.ReferenceNo,
				strconv.Itoa(e.Quantity),
				fmt.Sprintf("%.2f", e.UnitCharges),
				fmt.Sprintf("%.2f", e.ExtraCharges),
				fmt.Sprintf("%.2f", e.TotalCharges),
				e.Status,
				e.BillNumber,
				e.PaymentStatus,
				e.Remarks,
			})
		}
		cw.Flush()
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="kreport-entries-%s-to-%s.csv"`, from, to))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"from": from,
		"to":   to,
		"summary": map[string]interface{}{
			"total_entries": len(entries),
			"completed":     completed,
			"pending":       pending,
			"billed":        billed,
			"total_value":   httputil.Round2(totalAmount),
		},
		"entries": entries,
	})
}

func (h *ReportsHandler) Summary(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode != "monthly" {
		mode = "daily"
	}
	now := h.Now()

	var from, to string
	var year int
	if mode == "daily" {
		from = strings.TrimSpace(r.URL.Query().Get("from"))
		to = strings.TrimSpace(r.URL.Query().Get("to"))
		if from == "" {
			from = now.AddDate(0, 0, -13).Format("2006-01-02")
		}
		if to == "" {
			to = now.Format("2006-01-02")
		}
	} else {
		year, _ = strconv.Atoi(r.URL.Query().Get("year"))
		if year <= 2000 {
			year = now.Year()
		}
		from = fmt.Sprintf("%04d-01-01", year)
		to = fmt.Sprintf("%04d-12-31", year)
	}

	seriesMap := map[string]*periodRow{}
	orderedLabels := []string{}
	if mode == "daily" {
		start, err1 := time.Parse("2006-01-02", from)
		end, err2 := time.Parse("2006-01-02", to)
		if err1 != nil || err2 != nil || end.Before(start) {
			httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid date range")
			return
		}
		if end.Sub(start) > 90*24*time.Hour {
			start = end.AddDate(0, 0, -89)
			from = start.Format("2006-01-02")
		}
		for cur := start; !cur.After(end); cur = cur.AddDate(0, 0, 1) {
			lbl := cur.Format("2006-01-02")
			seriesMap[lbl] = &periodRow{Label: lbl}
			orderedLabels = append(orderedLabels, lbl)
		}
	} else {
		for m := 1; m <= 12; m++ {
			lbl := fmt.Sprintf("%04d-%02d", year, m)
			seriesMap[lbl] = &periodRow{Label: lbl}
			orderedLabels = append(orderedLabels, lbl)
		}
	}

	keyExpr := "b.bill_date"
	entKeyExpr := "e.entry_date"
	if mode == "monthly" {
		keyExpr = "substr(b.bill_date, 1, 7)"
		entKeyExpr = "substr(e.entry_date, 1, 7)"
	}

	entRows, err := h.DB.Query(fmt.Sprintf(`
		SELECT %s AS k, COUNT(*) FROM data_entries e
		WHERE e.entry_date >= ? AND e.entry_date <= ? AND e.status != 'cancelled'
		GROUP BY k`, entKeyExpr), from, to)
	if err == nil {
		defer entRows.Close()
		for entRows.Next() {
			var k string
			var cnt int
			if entRows.Scan(&k, &cnt) == nil {
				if row, ok := seriesMap[k]; ok {
					row.Entries = cnt
				}
			}
		}
	}

	billRows, err := h.DB.Query(fmt.Sprintf(`
		SELECT %s AS k, COUNT(*), COALESCE(SUM(total_amount), 0), COALESCE(SUM(paid_amount), 0)
		FROM bills b
		WHERE b.bill_date >= ? AND b.bill_date <= ? AND b.payment_status != 'void'
		GROUP BY k`, keyExpr), from, to)
	if err == nil {
		defer billRows.Close()
		for billRows.Next() {
			var k string
			var cnt int
			var billed, paid float64
			if billRows.Scan(&k, &cnt, &billed, &paid) == nil {
				if row, ok := seriesMap[k]; ok {
					row.Bills = cnt
					row.BilledINR = httputil.Round2(billed)
					row.PaidINR = httputil.Round2(paid)
					row.PendingINR = httputil.Round2(billed - paid)
				}
			}
		}
	}

	series := make([]periodRow, 0, len(orderedLabels))
	var sumEntries, sumBills int
	var sumBilled, sumPaid float64
	for _, lbl := range orderedLabels {
		r := seriesMap[lbl]
		series = append(series, *r)
		sumEntries += r.Entries
		sumBills += r.Bills
		sumBilled += r.BilledINR
		sumPaid += r.PaidINR
	}

	var clientsServed int
	_ = h.DB.QueryRow(`
		SELECT COUNT(DISTINCT client_id) FROM data_entries
		WHERE entry_date >= ? AND entry_date <= ? AND status != 'cancelled'`, from, to).Scan(&clientsServed)

	// Payment methods split
	payMethods := []payMethodStat{}
	pmRows, err := h.DB.Query(`
		SELECT CASE WHEN payment_method = '' THEN 'unpaid' ELSE payment_method END AS pm,
			COUNT(*), COALESCE(SUM(paid_amount), 0)
		FROM bills
		WHERE bill_date >= ? AND bill_date <= ? AND payment_status != 'void'
		GROUP BY pm ORDER BY 3 DESC`, from, to)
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
		SELECT e.service_name, COALESCE(SUM(e.quantity), 0), COALESCE(SUM(e.total_charges), 0)
		FROM data_entries e
		WHERE e.entry_date >= ? AND e.entry_date <= ? AND e.status != 'cancelled'
		GROUP BY e.service_name
		ORDER BY 3 DESC LIMIT 10`, from, to)
	if err == nil {
		defer tsRows.Close()
		for tsRows.Next() {
			var st serviceStat
			if tsRows.Scan(&st.ServiceName, &st.Count, &st.RevenueINR) == nil {
				st.RevenueINR = httputil.Round2(st.RevenueINR)
				topServices = append(topServices, st)
			}
		}
	}

	// Top clients
	topClients := []clientStat{}
	tcRows, err := h.DB.Query(`
		SELECT c.id, c.client_code, c.name, c.mobile,
			(SELECT COUNT(*) FROM data_entries e WHERE e.client_id = c.id AND e.entry_date >= ? AND e.entry_date <= ?),
			COALESCE(SUM(b.total_amount), 0),
			COALESCE(SUM(b.paid_amount), 0)
		FROM clients c
		JOIN bills b ON b.client_id = c.id
		WHERE b.bill_date >= ? AND b.bill_date <= ? AND b.payment_status != 'void'
		GROUP BY c.id
		ORDER BY 6 DESC LIMIT 10`, from, to, from, to)
	if err == nil {
		defer tcRows.Close()
		for tcRows.Next() {
			var cs clientStat
			if tcRows.Scan(&cs.ClientID, &cs.ClientCode, &cs.ClientName, &cs.Mobile, &cs.Entries, &cs.BilledINR, &cs.PaidINR) == nil {
				cs.BilledINR = httputil.Round2(cs.BilledINR)
				cs.PaidINR = httputil.Round2(cs.PaidINR)
				cs.PendingINR = httputil.Round2(cs.BilledINR - cs.PaidINR)
				topClients = append(topClients, cs)
			}
		}
	}

	if r.URL.Query().Get("format") == "csv" {
		var buf bytes.Buffer
		cw := csv.NewWriter(&buf)
		_ = cw.Write([]string{"Period", "Entries", "Bills", "Billed INR", "Collected INR", "Pending INR"})
		for _, row := range series {
			_ = cw.Write([]string{
				row.Label,
				strconv.Itoa(row.Entries),
				strconv.Itoa(row.Bills),
				fmt.Sprintf("%.2f", row.BilledINR),
				fmt.Sprintf("%.2f", row.PaidINR),
				fmt.Sprintf("%.2f", row.PendingINR),
			})
		}
		cw.Flush()
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="kreport-summary-%s-%s-to-%s.csv"`, mode, from, to))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
		return
	}

	avgBill := 0.0
	if sumBills > 0 {
		avgBill = httputil.Round2(sumBilled / float64(sumBills))
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"mode": mode,
		"from": from,
		"to":   to,
		"summary": map[string]interface{}{
			"entries":        sumEntries,
			"bills":          sumBills,
			"billed_inr":     httputil.Round2(sumBilled),
			"paid_inr":       httputil.Round2(sumPaid),
			"pending_inr":    httputil.Round2(sumBilled - sumPaid),
			"avg_bill_inr":   avgBill,
			"clients_served": clientsServed,
		},
		"series":          series,
		"payment_methods": payMethods,
		"top_services":    topServices,
		"top_clients":     topClients,
	})
}
