package interview

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"Dnyansons/internal/models"
	"Dnyansons/internal/security"
)

// Handler serves programming interview questions, progress tracking, stats, and code runs.
type Handler struct {
	db     *sql.DB
	runner *Runner
}

// NewHandler creates an interview platform HTTP handler.
func NewHandler(db *sql.DB, runner *Runner) *Handler {
	return &Handler{db: db, runner: runner}
}

// RegisterRoutes mounts all interview platform endpoints on the given ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/questions", h.listQuestions)
	mux.HandleFunc("GET /api/questions/{slug}", h.getQuestion)
	mux.HandleFunc("POST /api/questions/{id}/progress", h.saveProgress)
	mux.HandleFunc("POST /api/questions/{id}/run", h.runQuestion)
	mux.HandleFunc("GET /api/stats", h.getStats)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeInternalError(w http.ResponseWriter, contextMsg string, err error) {
	log.Printf("interview handler error (%s): %v", contextMsg, err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func (h *Handler) listQuestions(w http.ResponseWriter, r *http.Request) {
	sessionKey := security.SessionKeyFromRequest(r)
	summaryOnly := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("fields")), "summary")

	cols := `
		SELECT q.id, q.slug, q.category, q.title, q.difficulty, q.language,
			q.tags_json, q.summary, q.prompt, q.code_snippet, q.options_json,
			q.correct_option, q.starter_code, q.solution_code, q.expected_output,
			q.explanation, q.hints_json, q.test_cases_json, q.created_at,
			COALESCE(p.status, 'unsolved'), COALESCE(p.bookmarked, 0),
			COALESCE(p.user_code, ''), COALESCE(p.notes, ''), p.updated_at`
	if summaryOnly {
		cols = `
		SELECT q.id, q.slug, q.category, q.title, q.difficulty, q.language,
			q.tags_json, q.summary, q.created_at,
			COALESCE(p.status, 'unsolved'), COALESCE(p.bookmarked, 0), p.updated_at`
	}

	whereClause, args := buildQuestionFilters(sessionKey, r)
	query := cols + `
		FROM interview_questions q
		LEFT JOIN user_progress p
			ON p.question_id = q.id AND p.session_key = ?
		WHERE 1=1` + whereClause + ` ORDER BY q.id ASC`

	rows, err := h.db.Query(query, args...)
	if err != nil {
		writeInternalError(w, "listQuestions", err)
		return
	}
	defer rows.Close()

	questions := make([]models.InterviewQuestion, 0)
	for rows.Next() {
		var q models.InterviewQuestion
		if summaryOnly {
			q, err = scanQuestionSummaryRow(rows)
		} else {
			q, err = scanQuestionRow(rows)
		}
		if err != nil {
			writeInternalError(w, "scanQuestionRow", err)
			return
		}
		questions = append(questions, q)
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": questions})
}

func buildQuestionFilters(sessionKey string, r *http.Request) (string, []any) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	difficulty := strings.TrimSpace(r.URL.Query().Get("difficulty"))
	language := strings.TrimSpace(r.URL.Query().Get("language"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	bookmarked := r.URL.Query().Get("bookmarked") == "true"
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))

	var b strings.Builder
	args := []any{sessionKey}

	if category != "" && category != "all" {
		b.WriteString(` AND q.category = ?`)
		args = append(args, category)
	}
	if difficulty != "" && difficulty != "all" {
		b.WriteString(` AND q.difficulty = ?`)
		args = append(args, difficulty)
	}
	if language != "" && language != "all" {
		b.WriteString(` AND q.language = ?`)
		args = append(args, language)
	}
	if search != "" {
		like := "%" + search + "%"
		b.WriteString(` AND (q.title LIKE ? OR q.summary LIKE ? OR q.tags_json LIKE ?)`)
		args = append(args, like, like, like)
	}
	if bookmarked {
		b.WriteString(` AND p.bookmarked = 1`)
	}
	if statusFilter != "" && statusFilter != "all" {
		if statusFilter == "unsolved" {
			b.WriteString(` AND (p.status IS NULL OR p.status = 'unsolved')`)
		} else {
			b.WriteString(` AND p.status = ?`)
			args = append(args, statusFilter)
		}
	}
	return b.String(), args
}

func (h *Handler) getQuestion(w http.ResponseWriter, r *http.Request) {
	sessionKey := security.SessionKeyFromRequest(r)
	slug := r.PathValue("slug")

	row := h.db.QueryRow(`
		SELECT q.id, q.slug, q.category, q.title, q.difficulty, q.language,
			q.tags_json, q.summary, q.prompt, q.code_snippet, q.options_json,
			q.correct_option, q.starter_code, q.solution_code, q.expected_output,
			q.explanation, q.hints_json, q.test_cases_json, q.created_at,
			COALESCE(p.status, 'unsolved'), COALESCE(p.bookmarked, 0),
			COALESCE(p.user_code, ''), COALESCE(p.notes, ''), p.updated_at
		FROM interview_questions q
		LEFT JOIN user_progress p
			ON p.question_id = q.id AND p.session_key = ?
		WHERE q.slug = ?
	`, sessionKey, slug)

	q, err := scanQuestionRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "question not found"})
			return
		}
		writeInternalError(w, "getQuestion", err)
		return
	}
	writeJSON(w, http.StatusOK, q)
}

func (h *Handler) saveProgress(w http.ResponseWriter, r *http.Request) {
	sessionKey := security.SessionKeyFromRequest(r)
	qid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid question id"})
		return
	}

	var body struct {
		Status     *string `json:"status"`
		Bookmarked *bool   `json:"bookmarked"`
		UserCode   *string `json:"user_code"`
		Notes      *string `json:"notes"`
	}
	if code, msg := security.DecodeJSONBody(w, r, 128<<10, &body); code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}
	if body.UserCode != nil && len(*body.UserCode) > 64<<10 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_code exceeds maximum size"})
		return
	}
	if body.Notes != nil && len(*body.Notes) > 32<<10 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "notes exceed maximum size"})
		return
	}
	if body.Status != nil {
		switch *body.Status {
		case "unsolved", "attempted", "solved":
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid status value"})
			return
		}
	}

	// Ensure row exists first
	_, err = h.db.Exec(`
		INSERT IGNORE INTO user_progress (session_key, question_id, status, bookmarked, user_code, notes)
		VALUES (?, ?, 'unsolved', 0, '', '')
	`, sessionKey, qid)
	if err != nil {
		writeInternalError(w, "saveProgress:init", err)
		return
	}

	if body.Status != nil {
		_, err = h.db.Exec(`UPDATE user_progress SET status = ? WHERE session_key = ? AND question_id = ?`, *body.Status, sessionKey, qid)
		if err != nil {
			writeInternalError(w, "saveProgress:status", err)
			return
		}
	}
	if body.Bookmarked != nil {
		bm := 0
		if *body.Bookmarked {
			bm = 1
		}
		_, err = h.db.Exec(`UPDATE user_progress SET bookmarked = ? WHERE session_key = ? AND question_id = ?`, bm, sessionKey, qid)
		if err != nil {
			writeInternalError(w, "saveProgress:bookmark", err)
			return
		}
	}
	if body.UserCode != nil {
		_, err = h.db.Exec(`UPDATE user_progress SET user_code = ? WHERE session_key = ? AND question_id = ?`, *body.UserCode, sessionKey, qid)
		if err != nil {
			writeInternalError(w, "saveProgress:code", err)
			return
		}
	}
	if body.Notes != nil {
		_, err = h.db.Exec(`UPDATE user_progress SET notes = ? WHERE session_key = ? AND question_id = ?`, *body.Notes, sessionKey, qid)
		if err != nil {
			writeInternalError(w, "saveProgress:notes", err)
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) runQuestion(w http.ResponseWriter, r *http.Request) {
	sessionKey := security.SessionKeyFromRequest(r)
	qid, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid question id"})
		return
	}

	var body struct {
		Code           string `json:"code"`
		SelectedOption string `json:"selected_option"`
	}
	if code, msg := security.DecodeJSONBody(w, r, 1<<20, &body); code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}

	row := h.db.QueryRow(`
		SELECT q.id, q.slug, q.category, q.title, q.difficulty, q.language,
			q.tags_json, q.summary, q.prompt, q.code_snippet, q.options_json,
			q.correct_option, q.starter_code, q.solution_code, q.expected_output,
			q.explanation, q.hints_json, q.test_cases_json, q.created_at,
			COALESCE(p.status, 'unsolved'), COALESCE(p.bookmarked, 0),
			COALESCE(p.user_code, ''), COALESCE(p.notes, ''), p.updated_at
		FROM interview_questions q
		LEFT JOIN user_progress p
			ON p.question_id = q.id AND p.session_key = ?
		WHERE q.id = ?
	`, sessionKey, qid)

	q, err := scanQuestionRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "question not found"})
			return
		}
		writeInternalError(w, "runQuestion", err)
		return
	}

	res := h.runner.Evaluate(r.Context(), q, body.Code, body.SelectedOption)

	newStatus := "attempted"
	if res.Passed {
		newStatus = "solved"
	}
	_, _ = h.db.Exec(`
		INSERT INTO user_progress (session_key, question_id, status, bookmarked, user_code, notes)
		VALUES (?, ?, ?, 0, ?, '')
		ON DUPLICATE KEY UPDATE
			status = IF(status = 'solved', 'solved', VALUES(status)),
			user_code = IF(VALUES(user_code) <> '', VALUES(user_code), user_code)
	`, sessionKey, qid, newStatus, body.Code)

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) getStats(w http.ResponseWriter, r *http.Request) {
	sessionKey := security.SessionKeyFromRequest(r)

	rows, err := h.db.Query(`
		SELECT q.category,
			COUNT(*) AS total,
			SUM(CASE WHEN p.status = 'solved' THEN 1 ELSE 0 END) AS solved,
			SUM(CASE WHEN p.status = 'attempted' THEN 1 ELSE 0 END) AS attempted,
			SUM(CASE WHEN p.bookmarked = 1 THEN 1 ELSE 0 END) AS bookmarks
		FROM interview_questions q
		LEFT JOIN user_progress p
			ON p.question_id = q.id AND p.session_key = ?
		GROUP BY q.category
	`, sessionKey)
	if err != nil {
		writeInternalError(w, "getStats", err)
		return
	}
	defer rows.Close()

	stats := models.DashboardStats{Categories: []models.CategoryStats{}}
	for rows.Next() {
		var cs models.CategoryStats
		if err := rows.Scan(&cs.Category, &cs.Total, &cs.Solved, &cs.Attempt, &cs.Bookmarks); err != nil {
			writeInternalError(w, "getStats:scan", err)
			return
		}
		stats.TotalQuestions += cs.Total
		stats.TotalSolved += cs.Solved
		stats.TotalBookmarks += cs.Bookmarks
		stats.Categories = append(stats.Categories, cs)
	}
	writeJSON(w, http.StatusOK, stats)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanQuestionRow(s scanner) (models.InterviewQuestion, error) {
	var q models.InterviewQuestion
	var tagsRaw, optsRaw, hintsRaw, testsRaw string
	var status, userCode, notes string
	var bookmarked int
	var updatedAt sql.NullTime

	err := s.Scan(
		&q.ID, &q.Slug, &q.Category, &q.Title, &q.Difficulty, &q.Language,
		&tagsRaw, &q.Summary, &q.Prompt, &q.CodeSnippet, &optsRaw,
		&q.CorrectOption, &q.StarterCode, &q.SolutionCode, &q.ExpectedOutput,
		&q.Explanation, &hintsRaw, &testsRaw, &q.CreatedAt,
		&status, &bookmarked, &userCode, &notes, &updatedAt,
	)
	if err != nil {
		return q, err
	}

	_ = json.Unmarshal([]byte(tagsRaw), &q.Tags)
	_ = json.Unmarshal([]byte(optsRaw), &q.Options)
	_ = json.Unmarshal([]byte(hintsRaw), &q.Hints)
	_ = json.Unmarshal([]byte(testsRaw), &q.TestCases)

	q.Progress = &models.Progress{
		QuestionID: q.ID,
		Status:     status,
		Bookmarked: bookmarked == 1,
		UserCode:   userCode,
		Notes:      notes,
	}
	if updatedAt.Valid {
		q.Progress.UpdatedAt = updatedAt.Time
	}
	return q, nil
}

func scanQuestionSummaryRow(s scanner) (models.InterviewQuestion, error) {
	var q models.InterviewQuestion
	var tagsRaw, status string
	var bookmarked int
	var updatedAt sql.NullTime

	err := s.Scan(
		&q.ID, &q.Slug, &q.Category, &q.Title, &q.Difficulty, &q.Language,
		&tagsRaw, &q.Summary, &q.CreatedAt,
		&status, &bookmarked, &updatedAt,
	)
	if err != nil {
		return q, err
	}

	_ = json.Unmarshal([]byte(tagsRaw), &q.Tags)
	q.Progress = &models.Progress{
		QuestionID: q.ID,
		Status:     status,
		Bookmarked: bookmarked == 1,
	}
	if updatedAt.Valid {
		q.Progress.UpdatedAt = updatedAt.Time
	}
	return q, nil
}
