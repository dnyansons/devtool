package study

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"Dnyansons/internal/models"
)

// Handler serves structured developer study guides stored in MySQL.
type Handler struct {
	db *sql.DB
}

// NewHandler creates a study guides HTTP handler backed by MySQL.
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// RegisterRoutes mounts study guide endpoints on the given ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/study", h.listGuides)
	mux.HandleFunc("GET /api/study/{slug}", h.getGuide)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeInternalError(w http.ResponseWriter, contextMsg string, err error) {
	log.Printf("study handler error (%s): %v", contextMsg, err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func (h *Handler) listGuides(w http.ResponseWriter, r *http.Request) {
	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database is not available"})
		return
	}

	stack := strings.TrimSpace(r.URL.Query().Get("stack"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	query := `SELECT id, slug, title, stack, level, read_minutes, summary,
		sections_json, cheatsheet_json, tags_json,
		interview_category, related_tool_id, related_comparison, created_at
		FROM study_guides WHERE 1=1`
	var args []any

	if stack != "" && stack != "all" {
		query += ` AND stack = ?`
		args = append(args, stack)
	}
	if search != "" {
		like := "%" + search + "%"
		query += ` AND (title LIKE ? OR summary LIKE ? OR tags_json LIKE ? OR stack LIKE ?)`
		args = append(args, like, like, like, like)
	}
	query += ` ORDER BY id ASC`

	rows, err := h.db.Query(query, args...)
	if err != nil {
		writeInternalError(w, "listGuides", err)
		return
	}
	defer rows.Close()

	guides := make([]models.StudyGuide, 0)
	for rows.Next() {
		g, err := scanGuideRow(rows)
		if err != nil {
			writeInternalError(w, "listGuides:scan", err)
			return
		}
		guides = append(guides, g)
	}
	writeJSON(w, http.StatusOK, map[string]any{"guides": guides})
}

func (h *Handler) getGuide(w http.ResponseWriter, r *http.Request) {
	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database is not available"})
		return
	}

	slug := r.PathValue("slug")
	row := h.db.QueryRow(`SELECT id, slug, title, stack, level, read_minutes, summary,
		sections_json, cheatsheet_json, tags_json,
		interview_category, related_tool_id, related_comparison, created_at
		FROM study_guides WHERE slug = ?`, slug)

	g, err := scanGuideRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "study guide not found"})
			return
		}
		writeInternalError(w, "getGuide", err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanGuideRow(s scanner) (models.StudyGuide, error) {
	var g models.StudyGuide
	var sectionsRaw, cheatRaw, tagsRaw string

	err := s.Scan(
		&g.ID, &g.Slug, &g.Title, &g.Stack, &g.Level, &g.ReadMinutes, &g.Summary,
		&sectionsRaw, &cheatRaw, &tagsRaw,
		&g.InterviewCategory, &g.RelatedToolID, &g.RelatedComparison, &g.CreatedAt,
	)
	if err != nil {
		return g, err
	}

	_ = json.Unmarshal([]byte(sectionsRaw), &g.Sections)
	_ = json.Unmarshal([]byte(cheatRaw), &g.Cheatsheet)
	_ = json.Unmarshal([]byte(tagsRaw), &g.Tags)
	if g.Sections == nil {
		g.Sections = []models.StudySection{}
	}
	if g.Cheatsheet == nil {
		g.Cheatsheet = []string{}
	}
	if g.Tags == nil {
		g.Tags = []string{}
	}
	return g, nil
}
