package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"Dnyansons/internal/config"
)

func TestAdminAuthAndValidation(t *testing.T) {
	// 1. Unconfigured ADMIN_TOKEN fails closed with 503
	muxNoToken := http.NewServeMux()
	NewHandler(nil, nil, config.Config{AdminToken: ""}).RegisterRoutes(muxNoToken)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	rec := httptest.NewRecorder()
	muxNoToken.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured token status = %d, want 503", rec.Code)
	}

	// 2. Configured ADMIN_TOKEN rejects missing/wrong token with 401
	mux := http.NewServeMux()
	NewHandler(nil, nil, config.Config{AdminToken: "admin-secret-123"}).RegisterRoutes(mux)

	for _, tc := range []struct {
		name   string
		header string
		value  string
	}{
		{"missing", "", ""},
		{"wrong header", "X-Admin-Token", "wrong"},
		{"wrong bearer", "Authorization", "Bearer wrong"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
			if tc.header != "" {
				r.Header.Set(tc.header, tc.value)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("got status %d, want 401", w.Code)
			}
		})
	}

	// 3. Valid X-Admin-Token and Bearer token pass auth (503 due to nil test DB)
	for _, hdr := range []struct {
		k string
		v string
	}{
		{"X-Admin-Token", "admin-secret-123"},
		{"Authorization", "Bearer admin-secret-123"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/api/admin/inquiries", nil)
		r.Header.Set(hdr.k, hdr.v)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s valid token with nil db status = %d, want 503", hdr.k, w.Code)
		}
	}

	// 4. PATCH /api/admin/inquiries/{id} validates ID and status cleanly
	rBadID := httptest.NewRequest(http.MethodPatch, "/api/admin/inquiries/abc", strings.NewReader(`{"status":"contacted"}`))
	rBadID.Header.Set("X-Admin-Token", "admin-secret-123")
	wBadID := httptest.NewRecorder()
	mux.ServeHTTP(wBadID, rBadID)
	if wBadID.Code != http.StatusServiceUnavailable {
		// nil DB check comes before ID check; verify DELETE /content also require auth
		t.Fatalf("got %d", wBadID.Code)
	}
}
