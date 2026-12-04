package contact

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"Dnyansons/internal/models"
	"Dnyansons/internal/security"
)

// Handler handles inbound software/web project inquiries persisted in MySQL.
type Handler struct {
	db *sql.DB
}

// NewHandler creates a contact HTTP handler backed by MySQL.
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// RegisterRoutes mounts the project inquiry endpoints on the given ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/contact", h.submitInquiry)
}

// InquiryRequest represents the JSON payload accepted by POST /api/contact.
type InquiryRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Company   string `json:"company"`
	Service   string `json:"service"`
	TechStack string `json:"tech_stack"`
	Budget    string `json:"budget"`
	Message   string `json:"message"`
	Website   string `json:"website,omitempty"` // Honeypot field: must remain blank
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// ValidateInquiry trims, validates, and normalizes an incoming project inquiry.
func ValidateInquiry(req InquiryRequest, sessionKey string) (models.ContactInquiry, error) {
	if strings.TrimSpace(req.Website) != "" {
		return models.ContactInquiry{}, errors.New("automated submission rejected")
	}
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	company := trimMax(strings.TrimSpace(req.Company), 160)
	service := strings.TrimSpace(req.Service)
	techStack := trimMax(strings.TrimSpace(req.TechStack), 120)
	budget := trimMax(strings.TrimSpace(req.Budget), 80)
	message := strings.TrimSpace(req.Message)
	sess := trimMax(strings.TrimSpace(sessionKey), 120)

	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 120 {
		return models.ContactInquiry{}, errors.New("please provide your name (2-120 characters)")
	}
	if !isValidEmail(email) {
		return models.ContactInquiry{}, errors.New("please provide a valid email address")
	}
	if service == "" {
		service = "Custom Web Application"
	}
	if utf8.RuneCountInString(service) > 120 {
		return models.ContactInquiry{}, errors.New("service name must be 120 characters or fewer")
	}
	msgLen := utf8.RuneCountInString(message)
	if msgLen < 10 || msgLen > 4000 {
		return models.ContactInquiry{}, errors.New("project details must be between 10 and 4000 characters")
	}

	return models.ContactInquiry{
		SessionKey: sess,
		Name:       name,
		Email:      email,
		Company:    company,
		Service:    service,
		TechStack:  techStack,
		Budget:     budget,
		Message:    message,
		Status:     "new",
		CreatedAt:  time.Now().UTC(),
	}, nil
}

func isValidEmail(raw string) bool {
	if raw == "" || utf8.RuneCountInString(raw) > 180 || strings.ContainsAny(raw, " \t\r\n") {
		return false
	}
	parsed, err := mail.ParseAddress(raw)
	if err != nil || !strings.EqualFold(parsed.Address, raw) {
		return false
	}
	at := strings.LastIndexByte(raw, '@')
	if at <= 0 || at >= len(raw)-1 {
		return false
	}
	domain := raw[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

func trimMax(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}

func (h *Handler) submitInquiry(w http.ResponseWriter, r *http.Request) {
	var req InquiryRequest
	if code, msg := security.DecodeJSONBody(w, r, 1<<20, &req); code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}

	inquiry, err := ValidateInquiry(req, r.Header.Get("X-Session-Key"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if h.db == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database is not available"})
		return
	}

	res, err := h.db.Exec(
		`INSERT INTO contact_inquiries (session_key, name, email, company, service, tech_stack, budget, message, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		inquiry.SessionKey,
		inquiry.Name,
		inquiry.Email,
		inquiry.Company,
		inquiry.Service,
		inquiry.TechStack,
		inquiry.Budget,
		inquiry.Message,
		inquiry.Status,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save project inquiry"})
		return
	}

	id, _ := res.LastInsertId()
	inquiry.ID = id

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":      id,
		"status":  "received",
		"message": "Inquiry received and saved. Our engineering team will review your requirements shortly.",
		"inquiry": inquiry,
	})
}
