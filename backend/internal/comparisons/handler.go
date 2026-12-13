package comparisons

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"Dnyansons/internal/models"
)

// Handler serves developer technology comparisons stored in MySQL.
type Handler struct {
	db *sql.DB
}

// NewHandler creates a comparisons HTTP handler.
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// RegisterRoutes mounts comparison API routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/comparisons", h.listComparisons)
	mux.HandleFunc("GET /api/comparisons/{slug}", h.getComparison)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeInternalError(w http.ResponseWriter, contextMsg string, err error) {
	log.Printf("comparisons handler error (%s): %v", contextMsg, err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func (h *Handler) listComparisons(w http.ResponseWriter, r *http.Request) {
	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database is not available"})
		return
	}
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	query := `SELECT id, slug, title, category, left_name, right_name, summary, verdict,
		left_code, right_code, code_language, rows_json, choose_left_json, choose_right_json,
		tags_json, created_at
		FROM tech_comparisons WHERE 1=1`
	var args []any

	if category != "" && category != "all" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	if search != "" {
		like := "%" + search + "%"
		query += ` AND (title LIKE ? OR summary LIKE ? OR left_name LIKE ? OR right_name LIKE ? OR tags_json LIKE ?)`
		args = append(args, like, like, like, like, like)
	}
	query += ` ORDER BY id ASC`

	rows, err := h.db.Query(query, args...)
	if err != nil {
		writeInternalError(w, "listComparisons", err)
		return
	}
	defer rows.Close()

	items := make([]models.TechComparison, 0)
	for rows.Next() {
		c, err := scanComparisonRow(rows)
		if err != nil {
			writeInternalError(w, "listComparisons:scan", err)
			return
		}
		items = append(items, c)
	}
	writeJSON(w, http.StatusOK, map[string]any{"comparisons": items})
}

func (h *Handler) getComparison(w http.ResponseWriter, r *http.Request) {
	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database is not available"})
		return
	}
	slug := r.PathValue("slug")
	row := h.db.QueryRow(`SELECT id, slug, title, category, left_name, right_name, summary, verdict,
		left_code, right_code, code_language, rows_json, choose_left_json, choose_right_json,
		tags_json, created_at
		FROM tech_comparisons WHERE slug = ?`, slug)

	c, err := scanComparisonRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "comparison not found"})
			return
		}
		writeInternalError(w, "getComparison", err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanComparisonRow(s scanner) (models.TechComparison, error) {
	var c models.TechComparison
	var rowsRaw, leftRaw, rightRaw, tagsRaw string

	err := s.Scan(
		&c.ID, &c.Slug, &c.Title, &c.Category, &c.LeftName, &c.RightName,
		&c.Summary, &c.Verdict, &c.LeftCode, &c.RightCode, &c.CodeLanguage,
		&rowsRaw, &leftRaw, &rightRaw, &tagsRaw, &c.CreatedAt,
	)
	if err != nil {
		return c, err
	}

	_ = json.Unmarshal([]byte(rowsRaw), &c.Rows)
	_ = json.Unmarshal([]byte(leftRaw), &c.ChooseLeft)
	_ = json.Unmarshal([]byte(rightRaw), &c.ChooseRight)
	_ = json.Unmarshal([]byte(tagsRaw), &c.Tags)
	return c, nil
}
