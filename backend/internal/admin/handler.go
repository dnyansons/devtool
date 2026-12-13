package admin

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Dnyansons/internal/config"
	"Dnyansons/internal/models"
	"Dnyansons/internal/security"
)

var validInquiryStatuses = map[string]bool{
	"new":       true,
	"in_review": true,
	"contacted": true,
	"closed":    true,
}

// Handler serves token-protected Admin Console APIs for inquiries, analytics, content, and health.
type Handler struct {
	appDB     *sql.DB
	sandboxDB *sql.DB
	cfg       config.Config
	startedAt time.Time
}

// NewHandler constructs an admin HTTP handler.
func NewHandler(appDB, sandboxDB *sql.DB, cfg config.Config) *Handler {
	return &Handler{
		appDB:     appDB,
		sandboxDB: sandboxDB,
		cfg:       cfg,
		startedAt: time.Now().UTC(),
	}
}

// RegisterRoutes mounts protected /api/admin/* endpoints on mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/admin/overview", h.handleOverview)
	mux.HandleFunc("GET /api/admin/inquiries", h.handleListInquiries)
	mux.HandleFunc("PATCH /api/admin/inquiries/{id}", h.handleUpdateInquiry)
	mux.HandleFunc("DELETE /api/admin/inquiries/{id}", h.handleDeleteInquiry)
	mux.HandleFunc("GET /api/admin/content", h.handleContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeInternalError(w http.ResponseWriter, contextMsg string, err error) {
	log.Printf("admin handler error (%s): %v", contextMsg, err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func (h *Handler) requireAuth(w http.ResponseWriter, r *http.Request) bool {
	if strings.TrimSpace(h.cfg.AdminToken) == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "admin console is disabled until ADMIN_TOKEN is configured on the server",
		})
		return false
	}
	if !security.IsTokenAuthorized(r, h.cfg.AdminToken, "X-Admin-Token") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid or missing admin token",
		})
		return false
	}
	return true
}

type pathStat struct {
	Path  string `json:"path"`
	Views int64  `json:"views"`
}

type eventStat struct {
	EventType string `json:"event_type"`
	Count     int64  `json:"count"`
}

type dailyTrafficPoint struct {
	Day   string `json:"day"`
	Views int64  `json:"views"`
}

func (h *Handler) handleOverview(w http.ResponseWriter, r *http.Request) {
	if !h.requireAuth(w, r) {
		return
	}
	if h.appDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}

	appDBOK := h.appDB.Ping() == nil
	sandboxDBOK := h.sandboxDB != nil && h.sandboxDB.Ping() == nil

	var inqTotal, inqNew, inqReview, inqContacted, inqClosed, inq7d int64
	_ = h.appDB.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'new' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'in_review' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'contacted' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'closed' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN created_at >= (NOW() - INTERVAL 7 DAY) THEN 1 ELSE 0 END), 0)
		FROM contact_inquiries
	`).Scan(&inqTotal, &inqNew, &inqReview, &inqContacted, &inqClosed, &inq7d)

	var totalQuestions, totalGuides, totalComparisons, totalSnippets, activeLearners, solvedSubs int64
	_ = h.appDB.QueryRow(`SELECT COUNT(*) FROM interview_questions`).Scan(&totalQuestions)
	_ = h.appDB.QueryRow(`SELECT COUNT(*) FROM study_guides`).Scan(&totalGuides)
	_ = h.appDB.QueryRow(`SELECT COUNT(*) FROM tech_comparisons`).Scan(&totalComparisons)
	_ = h.appDB.QueryRow(`SELECT COUNT(*) FROM tool_snippets`).Scan(&totalSnippets)
	_ = h.appDB.QueryRow(`
		SELECT
			COUNT(DISTINCT session_key),
			COALESCE(SUM(CASE WHEN status = 'solved' THEN 1 ELSE 0 END), 0)
		FROM user_progress
	`).Scan(&activeLearners, &solvedSubs)

	var pv30, events30, uniq30 int64
	_ = h.appDB.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN event_type = 'pageview' THEN 1 ELSE 0 END), 0),
			COUNT(*),
			COUNT(DISTINCT NULLIF(session_key, ''))
		FROM site_analytics
		WHERE created_at >= (NOW() - INTERVAL 30 DAY)
	`).Scan(&pv30, &events30, &uniq30)

	topPages := make([]pathStat, 0)
	if rows, err := h.appDB.Query(`
		SELECT path, COUNT(*) AS views
		FROM site_analytics
		WHERE event_type = 'pageview' AND created_at >= (NOW() - INTERVAL 30 DAY)
		GROUP BY path
		ORDER BY views DESC
		LIMIT 10
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var ps pathStat
			if rows.Scan(&ps.Path, &ps.Views) == nil {
				topPages = append(topPages, ps)
			}
		}
	}

	dailyTraffic := make([]dailyTrafficPoint, 0)
	if rows, err := h.appDB.Query(`
		SELECT DATE_FORMAT(created_at, '%Y-%m-%d') AS day, COUNT(*) AS views
		FROM site_analytics
		WHERE event_type = 'pageview' AND created_at >= (NOW() - INTERVAL 14 DAY)
		GROUP BY day
		ORDER BY day ASC
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var pt dailyTrafficPoint
			if rows.Scan(&pt.Day, &pt.Views) == nil {
				dailyTraffic = append(dailyTraffic, pt)
			}
		}
	}

	eventCounts := make([]eventStat, 0)
	if rows, err := h.appDB.Query(`
		SELECT event_type, COUNT(*) AS cnt
		FROM site_analytics
		WHERE created_at >= (NOW() - INTERVAL 30 DAY)
		GROUP BY event_type
		ORDER BY cnt DESC
		LIMIT 10
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var es eventStat
			if rows.Scan(&es.EventType, &es.Count) == nil {
				eventCounts = append(eventCounts, es)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"system": map[string]any{
			"mysql_ok":          appDBOK,
			"sandbox_db_ok":     sandboxDBOK,
			"sandbox_isolated":  h.cfg.SandboxCredentialsIsolated(),
			"uptime_seconds":    int64(time.Since(h.startedAt).Seconds()),
			"code_runner_mode":  h.cfg.CodeRunnerMode,
			"trust_proxy":       h.cfg.TrustProxy,
			"canonical_origin":  h.cfg.CanonicalOrigin,
			"server_time":       time.Now().UTC().Format(time.RFC3339),
		},
		"inquiries": map[string]int64{
			"total":     inqTotal,
			"new":       inqNew,
			"in_review": inqReview,
			"contacted": inqContacted,
			"closed":    inqClosed,
			"last_7d":   inq7d,
		},
		"platform": map[string]int64{
			"total_questions":    totalQuestions,
			"total_study_guides": totalGuides,
			"total_comparisons":  totalComparisons,
			"total_snippets":     totalSnippets,
			"active_learners":    activeLearners,
			"solved_submissions": solvedSubs,
		},
		"analytics": map[string]any{
			"window_days":     30,
			"pageviews_30d":   pv30,
			"events_30d":      events30,
			"unique_visitors": uniq30,
			"top_pages":       topPages,
			"daily_traffic":   dailyTraffic,
			"events":          eventCounts,
		},
	})
}

func (h *Handler) handleListInquiries(w http.ResponseWriter, r *http.Request) {
	if !h.requireAuth(w, r) {
		return
	}
	if h.appDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	limit := 50
	if lRaw := strings.TrimSpace(r.URL.Query().Get("limit")); lRaw != "" {
		if parsed, err := strconv.Atoi(lRaw); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	offset := 0
	if oRaw := strings.TrimSpace(r.URL.Query().Get("offset")); oRaw != "" {
		if parsed, err := strconv.Atoi(oRaw); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	var where strings.Builder
	var args []any
	if status != "" && status != "all" {
		if !validInquiryStatuses[status] {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid inquiry status filter"})
			return
		}
		where.WriteString(" AND status = ?")
		args = append(args, status)
	}
	if search != "" {
		like := "%" + search + "%"
		where.WriteString(" AND (name LIKE ? OR email LIKE ? OR company LIKE ? OR service LIKE ? OR message LIKE ?)")
		args = append(args, like, like, like, like, like)
	}

	var totalFiltered int64
	countSQL := "SELECT COUNT(*) FROM contact_inquiries WHERE 1=1" + where.String()
	if err := h.appDB.QueryRow(countSQL, args...).Scan(&totalFiltered); err != nil {
		writeInternalError(w, "listInquiries:count", err)
		return
	}

	var cAll, cNew, cReview, cContacted, cClosed int64
	_ = h.appDB.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'new' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'in_review' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'contacted' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'closed' THEN 1 ELSE 0 END), 0)
		FROM contact_inquiries
	`).Scan(&cAll, &cNew, &cReview, &cContacted, &cClosed)

	querySQL := `SELECT id, session_key, name, email, company, service, tech_stack, budget, message, status, created_at
		FROM contact_inquiries WHERE 1=1` + where.String() + ` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	qArgs := append(append([]any{}, args...), limit, offset)

	rows, err := h.appDB.Query(querySQL, qArgs...)
	if err != nil {
		writeInternalError(w, "listInquiries:query", err)
		return
	}
	defer rows.Close()

	inquiries := make([]models.ContactInquiry, 0)
	for rows.Next() {
		var inq models.ContactInquiry
		if err := rows.Scan(
			&inq.ID, &inq.SessionKey, &inq.Name, &inq.Email, &inq.Company,
			&inq.Service, &inq.TechStack, &inq.Budget, &inq.Message, &inq.Status, &inq.CreatedAt,
		); err != nil {
			writeInternalError(w, "listInquiries:scan", err)
			return
		}
		inquiries = append(inquiries, inq)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"inquiries": inquiries,
		"total":     totalFiltered,
		"counts": map[string]int64{
			"all":       cAll,
			"new":       cNew,
			"in_review": cReview,
			"contacted": cContacted,
			"closed":    cClosed,
		},
	})
}

func (h *Handler) handleUpdateInquiry(w http.ResponseWriter, r *http.Request) {
	if !h.requireAuth(w, r) {
		return
	}
	if h.appDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid inquiry id"})
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if code, msg := security.DecodeJSONBody(w, r, 16<<10, &body); code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}
	nextStatus := strings.TrimSpace(body.Status)
	if !validInquiryStatuses[nextStatus] {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "status must be one of: new, in_review, contacted, closed"})
		return
	}

	res, err := h.appDB.Exec(`UPDATE contact_inquiries SET status = ? WHERE id = ?`, nextStatus, id)
	if err != nil {
		writeInternalError(w, "updateInquiry", err)
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "inquiry not found"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id, "status": nextStatus})
}

func (h *Handler) handleDeleteInquiry(w http.ResponseWriter, r *http.Request) {
	if !h.requireAuth(w, r) {
		return
	}
	if h.appDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid inquiry id"})
		return
	}

	res, err := h.appDB.Exec(`DELETE FROM contact_inquiries WHERE id = ?`, id)
	if err != nil {
		writeInternalError(w, "deleteInquiry", err)
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "inquiry not found"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

type categoryInventory struct {
	Category  string `json:"category"`
	Total     int64  `json:"total"`
	Solved    int64  `json:"solved"`
	Attempted int64  `json:"attempted"`
	Bookmarks int64  `json:"bookmarks"`
}

type toolUsageItem struct {
	ToolSlug string `json:"tool_slug"`
	Snippets int64  `json:"snippets"`
}

type studyGuideSummary struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Stack       string `json:"stack"`
	Level       string `json:"level"`
	ReadMinutes int    `json:"read_minutes"`
}

type comparisonSummary struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Category  string `json:"category"`
	LeftName  string `json:"left_name"`
	RightName string `json:"right_name"`
}

func (h *Handler) handleContent(w http.ResponseWriter, r *http.Request) {
	if !h.requireAuth(w, r) {
		return
	}
	if h.appDB == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}

	catStats := make([]categoryInventory, 0)
	if rows, err := h.appDB.Query(`
		SELECT q.category,
			COUNT(DISTINCT q.id) AS total,
			COALESCE(SUM(CASE WHEN p.status = 'solved' THEN 1 ELSE 0 END), 0) AS solved,
			COALESCE(SUM(CASE WHEN p.status = 'attempted' THEN 1 ELSE 0 END), 0) AS attempted,
			COALESCE(SUM(CASE WHEN p.bookmarked = 1 THEN 1 ELSE 0 END), 0) AS bookmarks
		FROM interview_questions q
		LEFT JOIN user_progress p ON p.question_id = q.id
		GROUP BY q.category
		ORDER BY total DESC
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var c categoryInventory
			if rows.Scan(&c.Category, &c.Total, &c.Solved, &c.Attempted, &c.Bookmarks) == nil {
				catStats = append(catStats, c)
			}
		}
	}

	toolUsage := make([]toolUsageItem, 0)
	if rows, err := h.appDB.Query(`
		SELECT tool_slug, COUNT(*) AS cnt
		FROM tool_snippets
		GROUP BY tool_slug
		ORDER BY cnt DESC
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var item toolUsageItem
			if rows.Scan(&item.ToolSlug, &item.Snippets) == nil {
				toolUsage = append(toolUsage, item)
			}
		}
	}

	guides := make([]studyGuideSummary, 0)
	if rows, err := h.appDB.Query(`
		SELECT id, slug, title, stack, level, read_minutes
		FROM study_guides
		ORDER BY id ASC
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var g studyGuideSummary
			if rows.Scan(&g.ID, &g.Slug, &g.Title, &g.Stack, &g.Level, &g.ReadMinutes) == nil {
				guides = append(guides, g)
			}
		}
	}

	comparisons := make([]comparisonSummary, 0)
	if rows, err := h.appDB.Query(`
		SELECT id, slug, title, category, left_name, right_name
		FROM tech_comparisons
		ORDER BY id ASC
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var c comparisonSummary
			if rows.Scan(&c.ID, &c.Slug, &c.Title, &c.Category, &c.LeftName, &c.RightName) == nil {
				comparisons = append(comparisons, c)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"question_categories": catStats,
		"tool_usage":          toolUsage,
		"study_guides":        guides,
		"comparisons":         comparisons,
	})
}
