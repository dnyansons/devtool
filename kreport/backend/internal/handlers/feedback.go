package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"kreport/internal/auth"
	"kreport/internal/db"
	"kreport/internal/httputil"
	"kreport/internal/models"
)

type FeedbackHandler struct {
	DB  *sql.DB
	Now func() time.Time
}

type feedbackFilter struct {
	ClientID int64
	Rating   int
	Query    string
	Limit    int
}

type createFeedbackReq struct {
	ClientID       *int64 `json:"client_id"`
	BillID         *int64 `json:"bill_id"`
	ClientName     string `json:"client_name"`
	ClientMobile   string `json:"client_mobile"`
	ServiceName    string `json:"service_name"`
	Rating         int    `json:"rating"`
	SpeedRating    int    `json:"speed_rating"`
	StaffRating    int    `json:"staff_rating"`
	WouldRecommend *bool  `json:"would_recommend"`
	Comments       string `json:"comments"`
}

type generateLinkReq struct {
	ClientID    *int64 `json:"client_id"`
	BillID      *int64 `json:"bill_id"`
	ServiceName string `json:"service_name"`
}

type updateFeedbackStatusReq struct {
	Status string `json:"status"`
}

func (h *FeedbackHandler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	ratingFilter, _ := strconv.Atoi(r.URL.Query().Get("rating"))
	list, err := loadFeedbacks(h.DB, feedbackFilter{
		Rating: ratingFilter,
		Query:  strings.TrimSpace(r.URL.Query().Get("q")),
		Limit:  200,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not load feedback")
		return
	}

	// Compute overall stats across all feedbacks
	var totalCount int
	var sumRating, sumSpeed, sumStaff, recCount int
	dist := map[string]int{"5": 0, "4": 0, "3": 0, "2": 0, "1": 0}
	statRows, err := h.DB.Query(`SELECT rating, speed_rating, staff_rating, would_recommend FROM feedbacks`)
	if err == nil {
		defer statRows.Close()
		for statRows.Next() {
			var rVal, sp, st, rec int
			if statRows.Scan(&rVal, &sp, &st, &rec) == nil {
				totalCount++
				sumRating += rVal
				sumSpeed += sp
				sumStaff += st
				if rec == 1 {
					recCount++
				}
				key := strconv.Itoa(rVal)
				if _, exists := dist[key]; exists {
					dist[key]++
				}
			}
		}
	}

	avgRating := 0.0
	avgSpeed := 0.0
	avgStaff := 0.0
	recPct := 0.0
	if totalCount > 0 {
		avgRating = httputil.Round2(float64(sumRating) / float64(totalCount))
		avgSpeed = httputil.Round2(float64(sumSpeed) / float64(totalCount))
		avgStaff = httputil.Round2(float64(sumStaff) / float64(totalCount))
		recPct = httputil.Round2(float64(recCount) * 100 / float64(totalCount))
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"feedbacks": list,
		"stats": map[string]interface{}{
			"total":          totalCount,
			"average_rating": avgRating,
			"avg_speed":      avgSpeed,
			"avg_staff":      avgStaff,
			"recommend_pct":  recPct,
			"distribution":   dist,
		},
	})
}

func (h *FeedbackHandler) Create(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req createFeedbackReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	fb, status, code, msg := h.insertFeedback(req, "", "counter")
	if code != "" {
		httputil.WriteError(w, status, code, msg)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{"feedback": fb})
}

func (h *FeedbackHandler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req updateFeedbackStatusReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}
	if req.Status != "published" && req.Status != "reviewed" && req.Status != "flagged" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Status must be published, reviewed, or flagged")
		return
	}
	res, err := h.DB.Exec(`UPDATE feedbacks SET status = ? WHERE id = ?`, req.Status, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not update feedback")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Feedback not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

func (h *FeedbackHandler) Delete(w http.ResponseWriter, r *http.Request, id int64) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	res, err := h.DB.Exec(`DELETE FROM feedbacks WHERE id = ?`, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not delete feedback")
		return
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Feedback not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *FeedbackHandler) GenerateLink(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.GetAuth(r.Context()); !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req generateLinkReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	if req.BillID != nil && *req.BillID > 0 {
		var tok string
		if err := h.DB.QueryRow(`SELECT feedback_token FROM bills WHERE id = ?`, *req.BillID).Scan(&tok); err == nil && tok != "" {
			httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
				"token": tok,
				"path":  "/feedback/" + tok,
			})
			return
		}
	}

	tok := db.RandomToken(12)
	ts := db.FormatTime(h.Now())
	if _, err := h.DB.Exec(`
		INSERT INTO feedback_links (token, client_id, bill_id, service_name, submitted, created_at)
		VALUES (?, ?, ?, ?, 0, ?)`,
		tok, req.ClientID, req.BillID, strings.TrimSpace(req.ServiceName), ts,
	); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "DB_ERROR", "Could not generate feedback link")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"token": tok,
		"path":  "/feedback/" + tok,
	})
}

func (h *FeedbackHandler) PublicGet(w http.ResponseWriter, r *http.Request, token string) {
	center, _ := db.GetCenterProfile(h.DB)
	token = strings.TrimSpace(token)
	if token == "" || token == "center" {
		httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
			"center_name":   center.Name,
			"center_phone":  center.Phone,
			"is_general":    true,
			"submitted":     false,
			"client_name":   "",
			"bill_number":   "",
			"service_name":  "",
		})
		return
	}

	var clientName, billNumber, serviceName string
	var submitted int
	var clientID, billID sql.NullInt64
	err := h.DB.QueryRow(`
		SELECT fl.client_id, fl.bill_id, fl.service_name, fl.submitted,
			COALESCE(c.name, ''), COALESCE(b.bill_number, '')
		FROM feedback_links fl
		LEFT JOIN clients c ON c.id = fl.client_id
		LEFT JOIN bills b ON b.id = fl.bill_id
		WHERE fl.token = ?`, token,
	).Scan(&clientID, &billID, &serviceName, &submitted, &clientName, &billNumber)
	if err != nil {
		// Fallback to direct bill token match if link row missing
		err2 := h.DB.QueryRow(`
			SELECT b.id, b.client_id, c.name, b.bill_number,
				EXISTS(SELECT 1 FROM feedbacks f WHERE f.bill_id = b.id)
			FROM bills b
			JOIN clients c ON c.id = b.client_id
			WHERE b.feedback_token = ?`, token,
		).Scan(&billID, &clientID, &clientName, &billNumber, &submitted)
		if err2 != nil {
			httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Feedback link not found or expired")
			return
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"center_name":  center.Name,
		"center_phone": center.Phone,
		"is_general":   false,
		"submitted":    submitted == 1,
		"client_name":  clientName,
		"bill_number":  billNumber,
		"service_name": serviceName,
	})
}

func (h *FeedbackHandler) PublicSubmit(w http.ResponseWriter, r *http.Request, token string) {
	var req createFeedbackReq
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON payload")
		return
	}

	token = strings.TrimSpace(token)
	if token != "" && token != "center" {
		var clientID, billID sql.NullInt64
		var serviceName, clientName, clientMobile string
		var submitted int
		err := h.DB.QueryRow(`
			SELECT fl.client_id, fl.bill_id, fl.service_name, fl.submitted,
				COALESCE(c.name, ''), COALESCE(c.mobile, '')
			FROM feedback_links fl
			LEFT JOIN clients c ON c.id = fl.client_id
			WHERE fl.token = ?`, token,
		).Scan(&clientID, &billID, &serviceName, &submitted, &clientName, &clientMobile)
		if err != nil {
			httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Feedback link not found")
			return
		}
		if submitted == 1 {
			httputil.WriteError(w, http.StatusConflict, "ALREADY_SUBMITTED", "Feedback has already been submitted for this receipt")
			return
		}
		if clientID.Valid {
			v := clientID.Int64
			req.ClientID = &v
		}
		if billID.Valid {
			v := billID.Int64
			req.BillID = &v
		}
		if strings.TrimSpace(req.ClientName) == "" {
			req.ClientName = clientName
		}
		if strings.TrimSpace(req.ClientMobile) == "" {
			req.ClientMobile = clientMobile
		}
		if strings.TrimSpace(req.ServiceName) == "" {
			req.ServiceName = serviceName
		}
	}

	fb, status, code, msg := h.insertFeedback(req, token, "link")
	if code != "" {
		httputil.WriteError(w, status, code, msg)
		return
	}
	if token != "" && token != "center" {
		_, _ = h.DB.Exec(`UPDATE feedback_links SET submitted = 1 WHERE token = ?`, token)
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]interface{}{"feedback": fb})
}

func (h *FeedbackHandler) insertFeedback(req createFeedbackReq, token, source string) (models.Feedback, int, string, string) {
	if req.Rating < 1 || req.Rating > 5 {
		return models.Feedback{}, http.StatusBadRequest, "VALIDATION_ERROR", "Rating must be between 1 and 5 stars"
	}

	clientName := strings.TrimSpace(req.ClientName)
	clientMobile := strings.TrimSpace(req.ClientMobile)
	serviceName := strings.TrimSpace(req.ServiceName)

	if req.ClientID != nil && *req.ClientID > 0 {
		var dbName, dbMob string
		if err := h.DB.QueryRow(`SELECT name, mobile FROM clients WHERE id = ?`, *req.ClientID).Scan(&dbName, &dbMob); err == nil {
			if clientName == "" {
				clientName = dbName
			}
			if clientMobile == "" {
				clientMobile = dbMob
			}
		}
	}
	if clientName == "" {
		return models.Feedback{}, http.StatusBadRequest, "VALIDATION_ERROR", "Client name is required"
	}

	speed := req.SpeedRating
	if speed < 1 || speed > 5 {
		speed = req.Rating
	}
	staff := req.StaffRating
	if staff < 1 || staff > 5 {
		staff = req.Rating
	}
	rec := true
	if req.WouldRecommend != nil {
		rec = *req.WouldRecommend
	}
	recInt := 0
	if rec {
		recInt = 1
	}

	now := h.Now().UTC()
	ts := db.FormatTime(now)
	res, err := h.DB.Exec(`
		INSERT INTO feedbacks (
			client_id, bill_id, feedback_token, client_name, client_mobile, service_name,
			rating, speed_rating, staff_rating, would_recommend, comments, source, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'published', ?)`,
		req.ClientID, req.BillID, token, clientName, clientMobile, serviceName,
		req.Rating, speed, staff, recInt, strings.TrimSpace(req.Comments), source, ts,
	)
	if err != nil {
		return models.Feedback{}, http.StatusInternalServerError, "DB_ERROR", "Could not save feedback"
	}
	id, _ := res.LastInsertId()
	return models.Feedback{
		ID:             id,
		ClientID:       req.ClientID,
		BillID:         req.BillID,
		FeedbackToken:  token,
		ClientName:     clientName,
		ClientMobile:   clientMobile,
		ServiceName:    serviceName,
		Rating:         req.Rating,
		SpeedRating:    speed,
		StaffRating:    staff,
		WouldRecommend: rec,
		Comments:       strings.TrimSpace(req.Comments),
		Source:         source,
		Status:         "published",
		CreatedAt:      now,
	}, http.StatusCreated, "", ""
}

func loadFeedbacks(conn *sql.DB, filter feedbackFilter) ([]models.Feedback, error) {
	query := `
		SELECT
			f.id, f.client_id, f.bill_id, COALESCE(b.bill_number, ''), f.feedback_token,
			f.client_name, f.client_mobile, f.service_name,
			f.rating, f.speed_rating, f.staff_rating, f.would_recommend,
			f.comments, f.source, f.status, f.created_at
		FROM feedbacks f
		LEFT JOIN bills b ON b.id = f.bill_id
		WHERE 1=1`
	var args []interface{}
	if filter.ClientID > 0 {
		query += ` AND f.client_id = ?`
		args = append(args, filter.ClientID)
	}
	if filter.Rating > 0 {
		query += ` AND f.rating = ?`
		args = append(args, filter.Rating)
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 200
	}
	query += ` ORDER BY f.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Feedback{}
	ql := strings.ToLower(strings.TrimSpace(filter.Query))
	for rows.Next() {
		var f models.Feedback
		var cid, bid sql.NullInt64
		var rec int
		var createdAt string
		if err := rows.Scan(
			&f.ID, &cid, &bid, &f.BillNumber, &f.FeedbackToken,
			&f.ClientName, &f.ClientMobile, &f.ServiceName,
			&f.Rating, &f.SpeedRating, &f.StaffRating, &rec,
			&f.Comments, &f.Source, &f.Status, &createdAt,
		); err != nil {
			continue
		}
		if cid.Valid {
			v := cid.Int64
			f.ClientID = &v
		}
		if bid.Valid {
			v := bid.Int64
			f.BillID = &v
		}
		f.WouldRecommend = rec == 1
		f.CreatedAt = db.ParseTime(createdAt)
		if ql != "" {
			if !strings.Contains(strings.ToLower(f.ClientName), ql) &&
				!strings.Contains(strings.ToLower(f.ClientMobile), ql) &&
				!strings.Contains(strings.ToLower(f.ServiceName), ql) &&
				!strings.Contains(strings.ToLower(f.Comments), ql) &&
				!strings.Contains(strings.ToLower(f.BillNumber), ql) {
				continue
			}
		}
		list = append(list, f)
	}
	return list, nil
}
