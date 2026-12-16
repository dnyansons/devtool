package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"salon/internal/auth"
	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
)

type AppointmentsHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type appointmentReq struct {
	CustomerID      int64   `json:"customer_id"`
	StaffID         *int64  `json:"staff_id"`
	ServiceIDs      []int64 `json:"service_ids"`
	AppointmentDate string  `json:"appointment_date"`
	StartTime       string  `json:"start_time"`
	Status          string  `json:"status"`
	Notes           string  `json:"notes"`
}

type statusReq struct {
	Status string `json:"status"`
}

var validApptStatuses = map[string]bool{
	"scheduled":   true,
	"in_progress": true,
	"completed":   true,
	"cancelled":   true,
	"no_show":     true,
}

func (h *AppointmentsHandler) List(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	date := r.URL.Query().Get("date")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	status := r.URL.Query().Get("status")
	if date != "" {
		from = date
		to = date
	}

	list, err := loadAppointments(h.DB, ac.Salon.ID, from, to, status)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load appointments")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"appointments": list})
}

func (h *AppointmentsHandler) Create(w http.ResponseWriter, r *http.Request) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req appointmentReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	parsed, err := h.validateAndComputeAppointment(ac.Salon.ID, 0, req)
	if err != nil {
		status := http.StatusBadRequest
		code := "VALIDATION_ERROR"
		if errors.Is(err, errStaffConflict) {
			status = http.StatusConflict
			code = "STAFF_CONFLICT"
		}
		httputil.WriteError(w, status, code, err.Error())
		return
	}

	now := db.FormatTime(h.Now().UTC())
	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start booking transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO appointments (salon_id, customer_id, staff_id, appointment_date, start_time, end_time, total_duration_min, estimated_amount, status, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ac.Salon.ID, req.CustomerID, req.StaffID, req.AppointmentDate, req.StartTime,
		parsed.endTime, parsed.totalDuration, parsed.estimatedAmount, parsed.status, strings.TrimSpace(req.Notes), now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save appointment")
		return
	}
	apptID, _ := res.LastInsertId()

	for _, svc := range parsed.services {
		_, err := tx.Exec(`
			INSERT INTO appointment_services (appointment_id, service_id, service_name, duration_min, price_inr)
			VALUES (?, ?, ?, ?, ?)`,
			apptID, svc.ID, svc.Name, svc.DurationMin, svc.PriceINR,
		)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save appointment services")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not commit booking")
		return
	}

	created, err := loadAppointmentByID(h.DB, ac.Salon.ID, apptID)
	if err != nil {
		httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{"id": apptID})
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

func (h *AppointmentsHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var exists int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM appointments WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID).Scan(&exists); err != nil || exists == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Appointment not found")
		return
	}

	var req appointmentReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	parsed, err := h.validateAndComputeAppointment(ac.Salon.ID, id, req)
	if err != nil {
		status := http.StatusBadRequest
		code := "VALIDATION_ERROR"
		if errors.Is(err, errStaffConflict) {
			status = http.StatusConflict
			code = "STAFF_CONFLICT"
		}
		httputil.WriteError(w, status, code, err.Error())
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not start update transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
		UPDATE appointments
		SET customer_id = ?, staff_id = ?, appointment_date = ?, start_time = ?, end_time = ?,
		    total_duration_min = ?, estimated_amount = ?, status = ?, notes = ?
		WHERE id = ? AND salon_id = ?`,
		req.CustomerID, req.StaffID, req.AppointmentDate, req.StartTime, parsed.endTime,
		parsed.totalDuration, parsed.estimatedAmount, parsed.status, strings.TrimSpace(req.Notes), id, ac.Salon.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update appointment")
		return
	}

	if _, err := tx.Exec(`DELETE FROM appointment_services WHERE appointment_id = ?`, id); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update appointment services")
		return
	}
	for _, svc := range parsed.services {
		if _, err := tx.Exec(`
			INSERT INTO appointment_services (appointment_id, service_id, service_name, duration_min, price_inr)
			VALUES (?, ?, ?, ?, ?)`,
			id, svc.ID, svc.Name, svc.DurationMin, svc.PriceINR,
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not save appointment services")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not finalize appointment update")
		return
	}
	updated, _ := loadAppointmentByID(h.DB, ac.Salon.ID, id)
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *AppointmentsHandler) UpdateStatus(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req statusReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	req.Status = strings.ToLower(strings.TrimSpace(req.Status))
	if !validApptStatuses[req.Status] {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_STATUS", "Status must be scheduled, in_progress, completed, cancelled, or no_show")
		return
	}
	res, err := h.DB.Exec(`UPDATE appointments SET status = ? WHERE id = ? AND salon_id = ?`, req.Status, id, ac.Salon.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update status")
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Appointment not found")
		return
	}
	updated, _ := loadAppointmentByID(h.DB, ac.Salon.ID, id)
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *AppointmentsHandler) Delete(w http.ResponseWriter, r *http.Request, id int64) {
	ac, ok := auth.GetAuth(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var invCount int
	_ = h.DB.QueryRow(`SELECT COUNT(*) FROM invoices WHERE appointment_id = ? AND salon_id = ?`, id, ac.Salon.ID).Scan(&invCount)
	if invCount > 0 {
		httputil.WriteError(w, http.StatusConflict, "LINKED_INVOICE", "Cannot delete appointment linked to an invoice; mark it cancelled instead.")
		return
	}
	res, err := h.DB.Exec(`DELETE FROM appointments WHERE id = ? AND salon_id = ?`, id, ac.Salon.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete appointment")
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Appointment not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{"deleted": true})
}

var errStaffConflict = errors.New("staff member already has an overlapping appointment in that time slot")

type computedAppointment struct {
	services        []models.Service
	totalDuration   int
	estimatedAmount float64
	endTime         string
	status          string
}

func (h *AppointmentsHandler) validateAndComputeAppointment(salonID, excludeApptID int64, req appointmentReq) (computedAppointment, error) {
	var out computedAppointment
	if req.CustomerID <= 0 {
		return out, errors.New("customer is required")
	}
	var custOK int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM customers WHERE id = ? AND salon_id = ?`, req.CustomerID, salonID).Scan(&custOK); err != nil || custOK == 0 {
		return out, errors.New("selected customer does not belong to this salon")
	}

	if len(req.ServiceIDs) == 0 {
		return out, errors.New("select at least one service")
	}
	if _, err := time.Parse("2006-01-02", req.AppointmentDate); err != nil {
		return out, errors.New("appointment_date must be YYYY-MM-DD")
	}
	startMin, err := parseHHMM(req.StartTime)
	if err != nil {
		return out, errors.New("start_time must be HH:MM (24-hour)")
	}

	for _, sid := range req.ServiceIDs {
		var s models.Service
		err := h.DB.QueryRow(`
			SELECT id, name, category, duration_min, price_inr
			FROM services WHERE id = ? AND salon_id = ?`, sid, salonID,
		).Scan(&s.ID, &s.Name, &s.Category, &s.DurationMin, &s.PriceINR)
		if err != nil {
			return out, fmt.Errorf("service #%d not found in this salon", sid)
		}
		out.services = append(out.services, s)
		out.totalDuration += s.DurationMin
		out.estimatedAmount += s.PriceINR
	}
	out.estimatedAmount = httputil.Round2(out.estimatedAmount)
	out.endTime = formatHHMM(startMin + out.totalDuration)

	out.status = strings.ToLower(strings.TrimSpace(req.Status))
	if out.status == "" {
		out.status = "scheduled"
	}
	if !validApptStatuses[out.status] {
		return out, errors.New("invalid appointment status")
	}

	if req.StaffID != nil && *req.StaffID > 0 {
		var staffOK int
		if err := h.DB.QueryRow(`SELECT COUNT(*) FROM staff WHERE id = ? AND salon_id = ?`, *req.StaffID, salonID).Scan(&staffOK); err != nil || staffOK == 0 {
			return out, errors.New("selected staff member does not belong to this salon")
		}
		if out.status != "cancelled" && out.status != "no_show" {
			var conflicts int
			_ = h.DB.QueryRow(`
				SELECT COUNT(*)
				FROM appointments
				WHERE salon_id = ? AND staff_id = ? AND appointment_date = ?
				  AND id != ?
				  AND status NOT IN ('cancelled', 'no_show')
				  AND start_time < ? AND end_time > ?`,
				salonID, *req.StaffID, req.AppointmentDate, excludeApptID, out.endTime, req.StartTime,
			).Scan(&conflicts)
			if conflicts > 0 {
				return out, errStaffConflict
			}
		}
	}

	return out, nil
}

func parseHHMM(v string) (int, error) {
	parts := strings.Split(strings.TrimSpace(v), ":")
	if len(parts) != 2 {
		return 0, errors.New("invalid time")
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, errors.New("invalid time range")
	}
	return h*60 + m, nil
}

func formatHHMM(totalMin int) string {
	if totalMin >= 24*60 {
		totalMin = 23*60 + 59
	}
	return fmt.Sprintf("%02d:%02d", totalMin/60, totalMin%60)
}

func loadAppointmentByID(conn *sql.DB, salonID, id int64) (models.Appointment, error) {
	list, err := queryAppointments(conn, `
		WHERE a.salon_id = ? AND a.id = ?`, []interface{}{salonID, id})
	if err != nil || len(list) == 0 {
		return models.Appointment{}, sql.ErrNoRows
	}
	return list[0], nil
}

func loadCustomerAppointments(conn *sql.DB, salonID, customerID int64) ([]models.Appointment, error) {
	return queryAppointments(conn, `
		WHERE a.salon_id = ? AND a.customer_id = ?
		ORDER BY a.appointment_date DESC, a.start_time DESC`, []interface{}{salonID, customerID})
}

func loadAppointments(conn *sql.DB, salonID int64, from, to, status string) ([]models.Appointment, error) {
	where := `WHERE a.salon_id = ?`
	args := []interface{}{salonID}
	if from != "" {
		where += ` AND a.appointment_date >= ?`
		args = append(args, from)
	}
	if to != "" {
		where += ` AND a.appointment_date <= ?`
		args = append(args, to)
	}
	if status != "" {
		where += ` AND a.status = ?`
		args = append(args, status)
	}
	where += ` ORDER BY a.appointment_date ASC, a.start_time ASC`
	return queryAppointments(conn, where, args)
}

func queryAppointments(conn *sql.DB, whereAndOrder string, args []interface{}) ([]models.Appointment, error) {
	rows, err := conn.Query(`
		SELECT
			a.id, a.salon_id, a.customer_id, c.name, c.phone,
			a.staff_id, COALESCE(st.name, ''),
			a.appointment_date, a.start_time, a.end_time,
			a.total_duration_min, a.estimated_amount, a.status, a.notes, a.created_at,
			inv.id, COALESCE(inv.payment_status, '')
		FROM appointments a
		JOIN customers c ON c.id = a.customer_id
		LEFT JOIN staff st ON st.id = a.staff_id
		LEFT JOIN invoices inv ON inv.appointment_id = a.id AND inv.salon_id = a.salon_id AND inv.payment_status != 'void'
		`+whereAndOrder, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Appointment, 0)
	idxMap := make(map[int64]int)
	idList := make([]string, 0)

	for rows.Next() {
		var a models.Appointment
		var staffID, invID sql.NullInt64
		if err := rows.Scan(
			&a.ID, &a.SalonID, &a.CustomerID, &a.CustomerName, &a.CustomerPhone,
			&staffID, &a.StaffName,
			&a.AppointmentDate, &a.StartTime, &a.EndTime,
			&a.TotalDurationMin, &a.EstimatedAmount, &a.Status, &a.Notes, &a.CreatedAt,
			&invID, &a.InvoiceStatus,
		); err != nil {
			continue
		}
		if staffID.Valid {
			v := staffID.Int64
			a.StaffID = &v
		}
		if invID.Valid {
			v := invID.Int64
			a.InvoiceID = &v
		}
		a.Services = make([]models.AppointmentServiceItem, 0)
		idxMap[a.ID] = len(list)
		idList = append(idList, strconv.FormatInt(a.ID, 10))
		list = append(list, a)
	}

	if len(idList) == 0 {
		return list, nil
	}

	svcRows, err := conn.Query(`
		SELECT id, appointment_id, service_id, service_name, duration_min, price_inr
		FROM appointment_services
		WHERE appointment_id IN (` + strings.Join(idList, ",") + `)
		ORDER BY id ASC`)
	if err == nil {
		defer svcRows.Close()
		for svcRows.Next() {
			var apptID int64
			var item models.AppointmentServiceItem
			if err := svcRows.Scan(&item.ID, &apptID, &item.ServiceID, &item.ServiceName, &item.DurationMin, &item.PriceINR); err == nil {
				if pos, ok := idxMap[apptID]; ok {
					list[pos].Services = append(list[pos].Services, item)
				}
			}
		}
	}

	return list, nil
}
