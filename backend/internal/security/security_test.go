package security

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestValidateReadOnlySQL(t *testing.T) {
	allowed := []string{
		"SELECT id, name FROM users WHERE updated_at > '2026-01-01';",
		"WITH recent AS (SELECT * FROM orders) SELECT * FROM recent;",
		"EXPLAIN SELECT id, email FROM employees WHERE status = 'active'",
		"SELECT 'DROP TABLE users; SLEEP(5)' AS safe_literal",
	}
	for _, q := range allowed {
		if err := ValidateReadOnlySQL(q); err != nil {
			t.Fatalf("expected query to pass %q, got error: %v", q, err)
		}
	}

	blocked := []struct {
		name string
		sql  string
	}{
		{"empty", "   "},
		{"delete", "DELETE FROM employees"},
		{"comment prefix obfuscation", "/*bypass*/ DROP TABLE employees"},
		{"line comment obfuscation", "-- hello\nINSERT INTO employees VALUES (1, 'x')"},
		{"mysql executable comment", "SELECT 1 /*!50000 , 2 */"},
		{"mysql optimizer hint comment", "SELECT /*+ MAX_EXECUTION_TIME(1) */ 1"},
		{"select into var", "SELECT id INTO @x FROM employees LIMIT 1"},
		{"newline outfile bypass", "SELECT 1 INTO\nOUTFILE '/tmp/pwn.txt'"},
		{"stacked query", "SELECT 1; DROP TABLE employees"},
		{"sleep dos", "SELECT SLEEP(10)"},
		{"benchmark dos", "SELECT BENCHMARK(10000000, SHA1('a'))"},
		{"load_file", "SELECT LOAD_FILE('/etc/passwd')"},
		{"information_schema", "SELECT table_name FROM information_schema.tables"},
		{"mysql system schema", "SELECT user FROM mysql.user"},
		{"backticked mysql schema", "SELECT user FROM `mysql`.`user`"},
		{"unclosed comment", "SELECT 1 /* unclosed"},
		{"oversized", "SELECT " + strings.Repeat("1+", 2100) + "1"},
	}
	for _, tc := range blocked {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateReadOnlySQL(tc.sql); err == nil {
				t.Fatalf("expected query %q (%s) to be blocked", tc.sql, tc.name)
			}
		})
	}
}

func TestSanitizeReadOnlySQLAndErrors(t *testing.T) {
	clean, err := SanitizeReadOnlySQL("SELECT /* safe note */ id FROM employees -- trailing\n;", "Dnyansons")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(clean, "/*") || strings.Contains(clean, "--") || strings.Contains(clean, ";") {
		t.Fatalf("expected stripped single statement, got %q", clean)
	}

	for _, cross := range []string{
		"SELECT email FROM Dnyansons.contact_inquiries",
		"SELECT email FROM `dnyansons`.`contact_inquiries`",
	} {
		if _, err := SanitizeReadOnlySQL(cross, "Dnyansons"); err == nil {
			t.Fatalf("expected forbidden schema error for %q", cross)
		}
	}

	if got := SanitizeSQLError(context.DeadlineExceeded); !strings.Contains(got, "timed out") {
		t.Fatalf("unexpected timeout error: %q", got)
	}
	if got := SanitizeSQLError(&mysql.MySQLError{Number: 1142, Message: "SELECT command denied to user 'ro'@'localhost' for table 'contact_inquiries'"}); got != "SQL query rejected by sandbox permissions" {
		t.Fatalf("expected permission denial to be sanitized, got %q", got)
	}
	if got := SanitizeSQLError(&mysql.MySQLError{Number: 1054, Message: "Unknown column 'x' in 'field list'"}); got != "Unknown column 'x' in 'field list'" {
		t.Fatalf("expected normal query error message preserved, got %q", got)
	}
	if got := SanitizeSQLError(errors.New("dial tcp 10.0.0.5:3306: connect: connection refused")); got != "SQL execution failed in sandbox" {
		t.Fatalf("expected internal driver error sanitized, got %q", got)
	}
}

func TestSessionKeyFromRequest(t *testing.T) {
	reqQueryOnly := httptest.NewRequest(http.MethodGet, "/api/snippets?session_key=leaked-in-url", nil)
	if got := SessionKeyFromRequest(reqQueryOnly); got != "default-workspace" {
		t.Fatalf("must ignore URL query session_key, got %q", got)
	}

	reqHeader := httptest.NewRequest(http.MethodGet, "/api/snippets", nil)
	reqHeader.Header.Set("X-Session-Key", "ws-123\x00\n456")
	if got := SessionKeyFromRequest(reqHeader); got != "ws-123456" {
		t.Fatalf("expected control chars stripped, got %q", got)
	}
}

func TestClientIPTrustProxy(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.RemoteAddr = "198.51.100.10:54321"
	req.Header.Set("X-Forwarded-For", "203.0.113.99, 10.0.0.1")

	if got := ClientIP(req, false); got != "198.51.100.10" {
		t.Fatalf("trustProxy=false got %q, want 198.51.100.10", got)
	}
	if got := ClientIP(req, true); got != "203.0.113.99" {
		t.Fatalf("trustProxy=true got %q, want 203.0.113.99", got)
	}

	req.Header.Set("X-Real-IP", "192.0.2.44")
	if got := ClientIP(req, true); got != "192.0.2.44" {
		t.Fatalf("expected X-Real-IP to take precedence over X-Forwarded-For when trustProxy=true, got %q", got)
	}
}

func TestRateLimiterMiddleware(t *testing.T) {
	rl := NewRateLimiter()
	now := time.Unix(1700000000, 0)
	rl.nowFn = func() time.Time { return now }

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := RateLimitMiddleware(rl, false, false, okHandler)

	// Contact tier burst is 3
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
		req.RemoteAddr = "203.0.113.5:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d got %d, want 200", i+1, rec.Code)
		}
	}

	// 4th immediate request should return 429 with Retry-After
	req := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	req.RemoteAddr = "203.0.113.5:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("4th request got %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 429 response")
	}

	// Different IP is unaffected
	reqOther := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	reqOther.RemoteAddr = "203.0.113.88:1234"
	recOther := httptest.NewRecorder()
	h.ServeHTTP(recOther, reqOther)
	if recOther.Code != http.StatusOK {
		t.Fatalf("different IP got %d, want 200", recOther.Code)
	}

	// Advancing time refills tokens
	now = now.Add(20 * time.Second)
	reqRefill := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	reqRefill.RemoteAddr = "203.0.113.5:1234"
	recRefill := httptest.NewRecorder()
	h.ServeHTTP(recRefill, reqRefill)
	if recRefill.Code != http.StatusOK {
		t.Fatalf("refilled request got %d, want 200", recRefill.Code)
	}
}

func TestDecodeJSONBody(t *testing.T) {
	var out map[string]string

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"a":"b"}`))
	rec := httptest.NewRecorder()
	if code, msg := DecodeJSONBody(rec, req, 1024, &out); code != 0 {
		t.Fatalf("expected valid decode, got %d %s", code, msg)
	}

	big := `{"a":"` + strings.Repeat("x", 200) + `"}`
	reqBig := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(big))
	recBig := httptest.NewRecorder()
	if code, _ := DecodeJSONBody(recBig, reqBig, 64, &out); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for oversized body, got %d", code)
	}

	reqTrail := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"a":"b"}{"c":"d"}`))
	recTrail := httptest.NewRecorder()
	if code, _ := DecodeJSONBody(recTrail, reqTrail, 1024, &out); code != http.StatusBadRequest {
		t.Fatalf("expected 400 for trailing JSON object, got %d", code)
	}
}

func TestValidatePublicHTTPSURL(t *testing.T) {
	if _, err := ValidatePublicHTTPSURL("https://api.openai.com/v1"); err != nil {
		t.Fatalf("expected valid public HTTPS URL, got %v", err)
	}

	bad := []string{
		"http://api.openai.com/v1",
		"https://localhost:8080/v1",
		"https://127.0.0.1/v1",
		"https://169.254.169.254/latest/meta-data",
		"https://10.0.0.5/v1",
		"https://192.168.1.1/v1",
		"https://100.64.0.1/v1",
		"https://metadata.google.internal/computeMetadata",
		"https://user:pass@api.openai.com/v1",
	}
	for _, u := range bad {
		if _, err := ValidatePublicHTTPSURL(u); err == nil {
			t.Fatalf("expected SSRF validation error for %q", u)
		}
	}
}

func TestIsTokenAuthorized(t *testing.T) {
	reqEmpty := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	if IsTokenAuthorized(reqEmpty, "", "X-Admin-Token") {
		t.Fatalf("empty expected token must never authorize")
	}

	reqHeader := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	reqHeader.Header.Set("X-Admin-Token", "my-secret")
	if !IsTokenAuthorized(reqHeader, "my-secret", "X-Admin-Token") {
		t.Fatalf("expected matching X-Admin-Token to authorize")
	}

	reqBearer := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	reqBearer.Header.Set("Authorization", "Bearer my-secret")
	if !IsTokenAuthorized(reqBearer, "my-secret", "X-Admin-Token") {
		t.Fatalf("expected matching Bearer token to authorize")
	}

	reqBad := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	reqBad.Header.Set("Authorization", "Bearer wrong")
	if IsTokenAuthorized(reqBad, "my-secret", "X-Admin-Token") {
		t.Fatalf("expected mismatched token to fail")
	}
}

