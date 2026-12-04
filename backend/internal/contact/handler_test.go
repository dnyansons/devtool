package contact

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateInquiry(t *testing.T) {
	valid, err := ValidateInquiry(InquiryRequest{
		Name:      "  Aarav Mehta  ",
		Email:     "aarav@example.com",
		Company:   "Acme Systems",
		Service:   "Custom Web Application",
		TechStack: "React + Go",
		Budget:    "$5k - $15k",
		Message:   "We need a customer portal with role-based access and MySQL reporting.",
	}, "ws-abc123")
	if err != nil {
		t.Fatalf("expected valid inquiry, got error: %v", err)
	}
	if valid.Name != "Aarav Mehta" || valid.Status != "new" || valid.SessionKey != "ws-abc123" {
		t.Fatalf("unexpected normalized inquiry: %+v", valid)
	}

	cases := []struct {
		name string
		req  InquiryRequest
	}{
		{
			name: "short name",
			req:  InquiryRequest{Name: "A", Email: "a@example.com", Message: "Valid project inquiry details."},
		},
		{
			name: "invalid email",
			req:  InquiryRequest{Name: "Jane Doe", Email: "not-an-email", Message: "Valid project inquiry details."},
		},
		{
			name: "email with display name rejected",
			req:  InquiryRequest{Name: "Jane Doe", Email: "Jane <jane@example.com>", Message: "Valid project inquiry details."},
		},
		{
			name: "short message",
			req:  InquiryRequest{Name: "Jane Doe", Email: "jane@example.com", Message: "Too short"},
		},
		{
			name: "honeypot populated",
			req:  InquiryRequest{Name: "Jane Doe", Email: "jane@example.com", Message: "Valid project inquiry details.", Website: "https://spam.example"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ValidateInquiry(tc.req, ""); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}

func TestSubmitInquiryHandlerValidationAndNilDB(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(nil).RegisterRoutes(mux)

	// Invalid email returns 400
	badBody, _ := json.Marshal(InquiryRequest{
		Name:    "Sam",
		Email:   "bad",
		Message: "Need a Go and React SaaS web app.",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewReader(badBody))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid email, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Valid payload without DB returns 503 cleanly instead of panicking
	okBody, _ := json.Marshal(InquiryRequest{
		Name:    "Sam Patel",
		Email:   "sam@example.com",
		Service: "Custom Web Application",
		Message: "Looking for custom web application development in Go and React.",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewReader(okBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when db is nil, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "database is not available") {
		t.Fatalf("unexpected 503 body: %s", rec.Body.String())
	}
}
