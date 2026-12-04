package analytics

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnalyticsIngestionAndAuth(t *testing.T) {
	mux := http.NewServeMux()
	h := NewHandler(nil, "secret-analytics-token")
	h.RegisterRoutes(mux)

	// Valid event ingestion succeeds with 202
	req := httptest.NewRequest(http.MethodPost, "/api/analytics/event", strings.NewReader(`{"event_type":"pageview","path":"/services","title":"Services | Dnyansons"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-Key", "ws-test")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /api/analytics/event status = %d, want 202", rec.Code)
	}

	// Oversized payload rejected with 413
	big := `{"event_type":"pageview","path":"/","title":"` + strings.Repeat("a", 9000) + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/analytics/event", bytes.NewBufferString(big))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized payload status = %d, want 413", rec.Code)
	}

	// Summary without token rejected
	req = httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated summary status = %d, want 401", rec.Code)
	}

	// Summary with valid token passes auth (503 since nil db in unit test)
	req = httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	req.Header.Set("Authorization", "Bearer secret-analytics-token")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("authorized summary with nil db status = %d, want 503", rec.Code)
	}
}
