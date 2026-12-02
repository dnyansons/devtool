package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"Dnyansons/internal/config"
)

func setupTestDist(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	html := `<!DOCTYPE html><html><head><title>Dnyansons</title><meta name="description" content="desc" /><link rel="canonical" href="https://example.com/" /></head><body><div id="root"></div></body></html>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte(strings.Repeat("console.log(1);", 40)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".hidden"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRouterHeadersCachingAnd404(t *testing.T) {
	dist := setupTestDist(t)
	cfg := config.Config{
		DistDir:         dist,
		CanonicalOrigin: "https://www.dnyansons.com",
	}
	h := buildHandler(cfg, nil, nil)

	// 1. Home route: 200 OK, canonical, no-cache, security headers, no wildcard CORS on HTML
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("GET / Cache-Control = %q, want no-cache", got)
	}
	if got := rec.Header().Get("Strict-Transport-Security"); got == "" {
		t.Fatalf("expected HSTS header on HTTPS request")
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no CORS header on HTML route, got %q", got)
	}
	if !strings.Contains(rec.Body.String(), `href="https://www.dnyansons.com/"`) {
		t.Fatalf("expected canonical origin in body, got %s", rec.Body.String())
	}

	// 2. Hashed asset: immutable Cache-Control
	req = httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /assets/app.js status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q", got)
	}

	// 3. Unknown API route: 404 JSON with API CORS and gzip
	req = httptest.NewRequest(http.MethodPost, "/api/does-not-exist", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST /api/does-not-exist status = %d, want 404", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("expected CORS header on /api/* route, got %q", got)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("expected gzip on JSON response, got %q", got)
	}
	gr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(gr)
	_ = gr.Close()
	if !strings.Contains(string(raw), "API endpoint not found") {
		t.Fatalf("unexpected 404 JSON body: %s", string(raw))
	}

	// 4. Unknown SPA route: 404 HTML + noindex
	req = httptest.NewRequest(http.MethodGet, "/nonexistent-page", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /nonexistent-page status = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `noindex, nofollow`) {
		t.Fatalf("expected noindex meta tag on 404 page")
	}

	// 5. Dotfile blocked
	req = httptest.NewRequest(http.MethodGet, "/.hidden", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /.hidden status = %d, want 404", rec.Code)
	}
}
