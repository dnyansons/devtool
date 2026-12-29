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

	// 1. Home route: 200 OK, canonical, no-cache, security headers, no wildcard CORS on HTML, gzip with br
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("GET / Cache-Control = %q, want no-cache", got)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("GET / Content-Encoding = %q, want gzip", got)
	}
	if got := rec.Header().Get("Strict-Transport-Security"); got == "" {
		t.Fatalf("expected HSTS header on HTTPS request")
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no CORS header on HTML route, got %q", got)
	}
	homeGr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	homeRaw, _ := io.ReadAll(homeGr)
	_ = homeGr.Close()
	if !strings.Contains(string(homeRaw), `href="https://www.dnyansons.com/"`) {
		t.Fatalf("expected canonical origin in body, got %s", string(homeRaw))
	}

	// 2. Hashed asset: immutable Cache-Control and gzip even when browser sends br
	req = httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /assets/app.js status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q", got)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("GET /assets/app.js Content-Encoding = %q, want gzip", got)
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

	// 5b. Missing static asset under /assets/ returns 404 instead of index.html
	req = httptest.NewRequest(http.MethodGet, "/assets/AiToolsHub.stale123.js", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing asset status = %d, want 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); strings.Contains(ct, "text/html") {
		t.Fatalf("missing asset must not return text/html, got %q", ct)
	}

	// 6. Company pages, Tools hub, and Study hub return 200 OK with canonical tags
	for _, tc := range []struct {
		path      string
		canonical string
	}{
		{"/about", "https://www.dnyansons.com/about"},
		{"/services", "https://www.dnyansons.com/services"},
		{"/case-studies", "https://www.dnyansons.com/case-studies"},
		{"/audit", "https://www.dnyansons.com/audit"},
		{"/privacy-policy", "https://www.dnyansons.com/privacy-policy"},
		{"/terms", "https://www.dnyansons.com/terms"},
		{"/contact", "https://www.dnyansons.com/contact"},
		{"/chatbot", "https://www.dnyansons.com/chatbot"},
		{"/tools", "https://www.dnyansons.com/tools"},
		{"/tools/diff-checker", "https://www.dnyansons.com/tools/diff-checker"},
		{"/tools/json-to-code", "https://www.dnyansons.com/tools/json-to-code"},
		{"/tools/hash-hmac-generator", "https://www.dnyansons.com/tools/hash-hmac-generator"},
		{"/tools/uuid-password-generator", "https://www.dnyansons.com/tools/uuid-password-generator"},
		{"/ai-tools/sql-optimizer", "https://www.dnyansons.com/ai-tools/sql-optimizer"},
		{"/study", "https://www.dnyansons.com/study"},
	} {
		req = httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.canonical) {
			t.Fatalf("GET %s expected canonical %s in body, got %s", tc.path, tc.canonical, rec.Body.String())
		}
	}
}

func TestRestrictedCORSHeadersAndRateLimit(t *testing.T) {
	dist := setupTestDist(t)
	cfg := config.Config{
		DistDir:         dist,
		CanonicalOrigin: "https://www.dnyansons.com",
		AllowedOrigins:  []string{"https://www.dnyansons.com"},
	}
	h := buildHandler(cfg, nil, nil)

	// 1. CSP and Permissions-Policy headers are present
	reqHome := httptest.NewRequest(http.MethodGet, "/", nil)
	recHome := httptest.NewRecorder()
	h.ServeHTTP(recHome, reqHome)
	if got := recHome.Header().Get("Content-Security-Policy"); !strings.Contains(got, "script-src 'self'") {
		t.Fatalf("expected CSP header, got %q", got)
	}
	if got := recHome.Header().Get("Permissions-Policy"); got == "" {
		t.Fatalf("expected Permissions-Policy header")
	}

	// 2. Disallowed cross-origin request returns 403 Forbidden
	reqBadOrigin := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(`{"message":"hi"}`))
	reqBadOrigin.Header.Set("Origin", "https://evil.example")
	reqBadOrigin.RemoteAddr = "203.0.113.10:1234"
	recBadOrigin := httptest.NewRecorder()
	h.ServeHTTP(recBadOrigin, reqBadOrigin)
	if recBadOrigin.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed origin, got %d", recBadOrigin.Code)
	}

	// 3. Allowed origin echoes origin and sets Vary: Origin
	reqGoodOrigin := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(`{"message":"hello"}`))
	reqGoodOrigin.Header.Set("Origin", "https://www.dnyansons.com")
	reqGoodOrigin.RemoteAddr = "203.0.113.11:1234"
	recGoodOrigin := httptest.NewRecorder()
	h.ServeHTTP(recGoodOrigin, reqGoodOrigin)
	if recGoodOrigin.Code != http.StatusOK {
		t.Fatalf("expected 200 for allowed origin, got %d (%s)", recGoodOrigin.Code, recGoodOrigin.Body.String())
	}
	if got := recGoodOrigin.Header().Get("Access-Control-Allow-Origin"); got != "https://www.dnyansons.com" {
		t.Fatalf("expected allowed origin echoed, got %q", got)
	}

	// 4. Rate limit kicks in on /api/contact after burst (3)
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(`{"name":"A"}`))
		r.RemoteAddr = "203.0.113.77:5555"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("contact attempt %d expected 400 validation failure, got %d", i+1, w.Code)
		}
	}
	r4 := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(`{"name":"A"}`))
	r4.RemoteAddr = "203.0.113.77:5555"
	w4 := httptest.NewRecorder()
	h.ServeHTTP(w4, r4)
	if w4.Code != http.StatusTooManyRequests {
		t.Fatalf("4th contact attempt expected 429 rate limit, got %d", w4.Code)
	}
}

func TestSEOOpenGraphJSONLDAndGA4(t *testing.T) {
	dist := t.TempDir()
	html := `<!DOCTYPE html><html><head><title>Dnyansons</title><meta name="description" content="desc" /><link rel="canonical" href="https://example.com/" /></head><body><div id="root"><!--ssr-outlet--></div></body></html>`
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		DistDir:         dist,
		CanonicalOrigin: "https://www.dnyansons.com",
		GAMeasurementID: "G-TEST12345",
	}
	h := buildHandler(cfg, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/tools/json-formatter-validator", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`property="og:title"`,
		`property="og:image"`,
		`name="twitter:title"`,
		`application/ld+json`,
		`SoftwareApplication`,
		`support@dnyansons.com`,
		`+91 8459504084`,
		`+91 7020153445`,
		`tel:+917020153445`,
		`name="ga-measurement-id" content="G-TEST12345"`,
		`https://www.googletagmanager.com/gtag/js?id=G-TEST12345`,
		`href="/privacy-policy"`,
		`<main `,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in rendered HTML, got:\n%s", want, body)
		}
	}
	if strings.Contains(body, "dnyaneshsonewane@gmail.com") {
		t.Fatalf("found stale email in rendered JSON-LD")
	}
	csp := rec.Header().Get("Content-Security-Policy")
	for _, wantCSP := range []string{
		"https://www.googletagmanager.com",
		"https://pagead2.googlesyndication.com",
		"https://*.safeframe.googlesyndication.com",
		"https://fundingchoicesmessages.google.com",
		"'unsafe-inline'",
	} {
		if !strings.Contains(csp, wantCSP) {
			t.Fatalf("expected %q in CSP header, got %q", wantCSP, csp)
		}
	}
	if coop := rec.Header().Get("Cross-Origin-Opener-Policy"); coop != "same-origin-allow-popups" {
		t.Fatalf("expected COOP same-origin-allow-popups, got %q", coop)
	}
}

func TestAdminRouteNoIndexFailClosedAndCORS(t *testing.T) {
	distDir := t.TempDir()
	indexHTML := `<!doctype html><html><head><title>Dnyansons</title></head><body><div id="root"><!--ssr-outlet--></div></body></html>`
	if err := os.WriteFile(filepath.Join(distDir, "index.html"), []byte(indexHTML), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		DistDir:        distDir,
		CanonicalOrigin: "https://www.dnyansons.com",
		AllowedOrigins: []string{"https://www.dnyansons.com"},
		CodeRunnerMode: "mock",
	}
	h := buildHandler(cfg, nil, nil)

	// 1. /admin returns 200 OK for SPA hydration with strict noindex, nofollow
	adminReq := httptest.NewRequest(http.MethodGet, "/admin", nil)
	adminRec := httptest.NewRecorder()
	h.ServeHTTP(adminRec, adminReq)
	if adminRec.Code != http.StatusOK {
		t.Fatalf("/admin status = %d, want 200", adminRec.Code)
	}
	adminBody := adminRec.Body.String()
	if !strings.Contains(adminBody, `name="robots" content="noindex, nofollow"`) {
		t.Fatalf("expected noindex meta tag on /admin, got:\n%s", adminBody)
	}

	// 2. /sitemap.xml must never list /admin
	smReq := httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	smRec := httptest.NewRecorder()
	h.ServeHTTP(smRec, smReq)
	if smRec.Code != http.StatusOK {
		t.Fatalf("/sitemap.xml status = %d, want 200", smRec.Code)
	}
	if strings.Contains(smRec.Body.String(), "/admin") {
		t.Fatalf("sitemap.xml must not expose /admin")
	}

	// 3. /api/admin/overview fails closed (503) when ADMIN_TOKEN is unset
	apiReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	apiRec := httptest.NewRecorder()
	h.ServeHTTP(apiRec, apiReq)
	if apiRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("/api/admin/overview status = %d, want 503", apiRec.Code)
	}

	// 4. Preflight CORS allows PATCH and X-Admin-Token
	preReq := httptest.NewRequest(http.MethodOptions, "/api/admin/inquiries/1", nil)
	preReq.Header.Set("Origin", "https://www.dnyansons.com")
	preRec := httptest.NewRecorder()
	h.ServeHTTP(preRec, preReq)
	if preRec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want 204", preRec.Code)
	}
	if methods := preRec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(methods, "PATCH") {
		t.Fatalf("expected PATCH in Access-Control-Allow-Methods, got %q", methods)
	}
	if hdrs := preRec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(hdrs, "X-Admin-Token") || !strings.Contains(hdrs, "Authorization") {
		t.Fatalf("expected X-Admin-Token and Authorization in Access-Control-Allow-Headers, got %q", hdrs)
	}
}

func TestAdsTxtEndpoint(t *testing.T) {
	cfg := config.Config{
		CanonicalOrigin: "https://www.dnyansons.com",
	}
	h := buildHandler(cfg, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/ads.txt", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /ads.txt status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("GET /ads.txt Content-Type = %q, want text/plain", ct)
	}
	want := "google.com, pub-6134201403224343, DIRECT, f08c47fec0942fa0"
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Fatalf("GET /ads.txt body = %q, want %q", got, want)
	}
}

func TestAdSensePolicyAndSSROutlet(t *testing.T) {
	distDir := t.TempDir()
	indexHTML := `<!doctype html><html><head>
    <title>Dnyansons</title>
    <meta name="google-adsense-account" content="ca-pub-6134201403224343" />
    <script async src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-6134201403224343" crossorigin="anonymous"></script>
  </head><body><div id="root"><!--ssr-outlet--><div class="boot-loader">Loading workspace...</div><!--/ssr-outlet--></div></body></html>`
	if err := os.WriteFile(filepath.Join(distDir, "index.html"), []byte(indexHTML), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		DistDir:         distDir,
		CanonicalOrigin: "https://www.dnyansons.com",
		AllowedOrigins:  []string{"https://www.dnyansons.com"},
		CodeRunnerMode:  "mock",
	}
	h := buildHandler(cfg, nil, nil)

	contentRoutes := []struct {
		path    string
		snippet string
	}{
		{"/", "KReport (Client Desk &amp; Billing)"},
		{"/privacy-policy", "https://adssettings.google.com/"},
		{"/tools/json-formatter-validator", "JSON Formatting, Validation"},
	}

	for _, tc := range contentRoutes {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", tc.path, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "adsbygoogle.js") || !strings.Contains(body, "ca-pub-6134201403224343") {
			t.Fatalf("expected AdSense tags on content route %s", tc.path)
		}
		if strings.Contains(body, "Loading workspace...") || strings.Contains(body, "<!--/ssr-outlet-->") {
			t.Fatalf("expected SSR outlet placeholder to be replaced on %s", tc.path)
		}
		if !strings.Contains(body, "<main ") || !strings.Contains(body, "<footer") {
			t.Fatalf("expected semantic <main> and <footer> on %s", tc.path)
		}
		csp := rec.Header().Get("Content-Security-Policy")
		for _, wantCSP := range []string{"https://www.gstatic.com", "https://adservice.google.com", "https://*.adtrafficquality.google"} {
			if !strings.Contains(csp, wantCSP) {
				t.Fatalf("expected %q in CSP header on %s, got %q", wantCSP, tc.path, csp)
			}
		}
		if !strings.Contains(body, tc.snippet) {
			t.Fatalf("expected snippet %q in SSR output for %s", tc.snippet, tc.path)
		}
	}

	noAdRoutes := []struct {
		path       string
		wantStatus int
	}{
		{"/admin", http.StatusOK},
		{"/chatbot", http.StatusOK},
		{"/nonexistent-page-check", http.StatusNotFound},
	}

	for _, tc := range noAdRoutes {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.wantStatus {
			t.Fatalf("GET %s status = %d, want %d", tc.path, rec.Code, tc.wantStatus)
		}
		body := rec.Body.String()
		if strings.Contains(body, "adsbygoogle.js") || strings.Contains(body, "ca-pub-6134201403224343") {
			t.Fatalf("expected AdSense script/meta stripped on %s, got:\n%s", tc.path, body)
		}
	}

	robotsReq := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	robotsRec := httptest.NewRecorder()
	h.ServeHTTP(robotsRec, robotsReq)
	if robotsRec.Code != http.StatusOK {
		t.Fatalf("GET /robots.txt status = %d, want 200", robotsRec.Code)
	}
	robotsBody := robotsRec.Body.String()
	if !strings.Contains(robotsBody, "User-agent: Mediapartners-Google") || !strings.Contains(robotsBody, "User-agent: *") {
		t.Fatalf("unexpected /robots.txt body:\n%s", robotsBody)
	}
}




