package analytics

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"Dnyansons/internal/security"
)

var validEventType = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,40}$`)

// Handler records privacy-friendly first-party analytics events and serves token-protected summaries.
type Handler struct {
	db    *sql.DB
	token string
}

// NewHandler creates an analytics HTTP handler backed by MySQL.
func NewHandler(db *sql.DB, token string) *Handler {
	return &Handler{
		db:    db,
		token: strings.TrimSpace(token),
	}
}

// RegisterRoutes mounts analytics ingestion and summary endpoints.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/analytics/event", h.handleEvent)
	mux.HandleFunc("GET /api/analytics/summary", h.handleSummary)
}

type eventRequest struct {
	EventType string         `json:"event_type"`
	Path      string         `json:"path"`
	Title     string         `json:"title"`
	Referrer  string         `json:"referrer"`
	Meta      map[string]any `json:"meta,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func trimRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max])
}

func normalizeEvent(req eventRequest) (eventType, path, title, referrer, metaJSON string) {
	eventType = strings.TrimSpace(req.EventType)
	if !validEventType.MatchString(eventType) {
		eventType = "pageview"
	}
	path = trimRunes(req.Path, 255)
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	title = trimRunes(req.Title, 255)
	referrer = trimRunes(req.Referrer, 255)

	metaJSON = "{}"
	if len(req.Meta) > 0 {
		if b, err := json.Marshal(req.Meta); err == nil && len(b) <= 2048 {
			metaJSON = string(b)
		}
	}
	return eventType, path, title, referrer, metaJSON
}

func (h *Handler) handleEvent(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if code, msg := security.DecodeJSONBody(w, r, 8<<10, &req); code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}

	evType, p, title, ref, metaJSON := normalizeEvent(req)
	sessionKey := trimRunes(r.Header.Get("X-Session-Key"), 120)

	if h.db != nil {
		if _, err := h.db.Exec(
			`INSERT INTO site_analytics (session_key, event_type, path, title, referrer, meta_json) VALUES (?, ?, ?, ?, ?, ?)`,
			sessionKey, evType, p, title, ref, metaJSON,
		); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to store analytics event"})
			return
		}
	}

	writeJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}

func (h *Handler) isAuthorized(r *http.Request) bool {
	if h.token == "" {
		return false
	}
	candidate := strings.TrimSpace(r.Header.Get("X-Analytics-Token"))
	if candidate == "" {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
			candidate = strings.TrimSpace(auth[7:])
		}
	}
	if len(candidate) != len(h.token) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(h.token)) == 1
}

type pathStat struct {
	Path  string `json:"path"`
	Views int64  `json:"views"`
}

type eventStat struct {
	EventType string `json:"event_type"`
	Count     int64  `json:"count"`
}

func (h *Handler) handleSummary(w http.ResponseWriter, r *http.Request) {
	if !h.isAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}

	var totalPageviews, totalEvents, uniqueSessions int64
	_ = h.db.QueryRow(`
		SELECT
			SUM(CASE WHEN event_type = 'pageview' THEN 1 ELSE 0 END),
			COUNT(*),
			COUNT(DISTINCT NULLIF(session_key, ''))
		FROM site_analytics
		WHERE created_at >= (NOW() - INTERVAL 30 DAY)
	`).Scan(&totalPageviews, &totalEvents, &uniqueSessions)

	topPaths := make([]pathStat, 0)
	if rows, err := h.db.Query(`
		SELECT path, COUNT(*) AS views
		FROM site_analytics
		WHERE event_type = 'pageview' AND created_at >= (NOW() - INTERVAL 30 DAY)
		GROUP BY path
		ORDER BY views DESC
		LIMIT 20
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var ps pathStat
			if rows.Scan(&ps.Path, &ps.Views) == nil {
				topPaths = append(topPaths, ps)
			}
		}
	}

	eventCounts := make([]eventStat, 0)
	if rows, err := h.db.Query(`
		SELECT event_type, COUNT(*) AS cnt
		FROM site_analytics
		WHERE created_at >= (NOW() - INTERVAL 30 DAY)
		GROUP BY event_type
		ORDER BY cnt DESC
		LIMIT 20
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
		"window_days":     30,
		"total_pageviews": totalPageviews,
		"total_events":    totalEvents,
		"unique_sessions": uniqueSessions,
		"top_pages":       topPaths,
		"events":          eventCounts,
	})
}
