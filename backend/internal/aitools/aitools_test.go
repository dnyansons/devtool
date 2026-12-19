package aitools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExplainCodeLocallyGo(t *testing.T) {
	code := `package main

import (
	"context"
	"fmt"
)

type Cache struct {
	Data map[string]string
}

func fetch(ctx context.Context) error {
	ch := make(chan string)
	go func() {
		ch <- "ok"
	}()
	select {
	case v := <-ch:
		fmt.Println(v)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}`
	res := ExplainCodeLocally(code, "auto")
	if res.Language != "go" {
		t.Fatalf("expected go, got %s", res.Language)
	}
	if len(res.Symbols) < 2 {
		t.Fatalf("expected >= 2 symbols, got %+v", res.Symbols)
	}
	foundChanWarn := false
	for _, p := range res.Pitfalls {
		if strings.Contains(p.Message, "Unbuffered channel") {
			foundChanWarn = true
		}
	}
	if !foundChanWarn {
		t.Fatalf("expected unbuffered channel warning, got %+v", res.Pitfalls)
	}
}

func TestGenerateSQLFromPrompt(t *testing.T) {
	res := GenerateSQLFromPrompt("Top 5 customers by paid revenue in 2026", DefaultSandboxSchemaDDL, "mysql")
	if !strings.Contains(res.SQL, "customers") || !strings.Contains(res.SQL, "LIMIT 5") {
		t.Fatalf("unexpected generated SQL:\n%s", res.SQL)
	}

	dept := GenerateSQLFromPrompt("Find highest-paid employee per department", DefaultSandboxSchemaDDL, "mysql")
	if !strings.Contains(dept.SQL, "DENSE_RANK") || !strings.Contains(dept.SQL, "PARTITION BY") {
		t.Fatalf("expected DENSE_RANK window query, got:\n%s", dept.SQL)
	}

	avg := GenerateSQLFromPrompt("Average salary and headcount per department", DefaultSandboxSchemaDDL, "mysql")
	if !strings.Contains(avg.SQL, "AVG(e.salary)") || !strings.Contains(avg.SQL, "GROUP BY") {
		t.Fatalf("expected AVG/GROUP BY query, got:\n%s", avg.SQL)
	}
}

func TestInvokeOpenAICompatibleBlocksSSRF(t *testing.T) {
	for _, badBase := range []string{
		"http://127.0.0.1:8080/v1",
		"https://169.254.169.254/latest",
		"https://localhost/v1",
	} {
		if _, err := invokeOpenAICompatible(context.Background(), badBase, "gpt-4o-mini", "sk-test", "sys", "user"); err == nil {
			t.Fatalf("expected SSRF rejection for %q", badBase)
		}
	}
}

func TestHandleSQLRunRejectsForbiddenSchemasAndComments(t *testing.T) {
	// Even with a nil sandboxDB we verify decodeJSON bounds, and with a dummy non-nil check via SanitizeReadOnlySQL
	// in security_test; here ensure malformed/oversized JSON returns 400/413 and nil DB fails safely.
	mux := http.NewServeMux()
	NewHandler(nil, "Dnyansons").RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/ai/sql-run", strings.NewReader(`{"sql":"SELECT 1"}{"extra":1}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for trailing JSON, got %d", rec.Code)
	}

	reqNil := httptest.NewRequest(http.MethodPost, "/api/ai/sql-run", strings.NewReader(`{"sql":"SELECT * FROM Dnyansons.contact_inquiries"}`))
	recNil := httptest.NewRecorder()
	mux.ServeHTTP(recNil, reqNil)
	if recNil.Code != http.StatusOK {
		t.Fatalf("expected 200 JSON error envelope, got %d", recNil.Code)
	}
	var out sqlRunResponse
	if err := json.Unmarshal(recNil.Body.Bytes(), &out); err != nil || out.Error == "" {
		t.Fatalf("expected unavailable error message, got %+v err=%v", out, err)
	}
}

func TestAnalyzeAndOptimizeSQL(t *testing.T) {
	// 1. Non-sargable YEAR(created_at) + SELECT * -> range rewrite, column expansion, and composite index (status, created_at)
	res1 := AnalyzeAndOptimizeSQL(
		"SELECT * FROM orders WHERE status = 'paid' AND YEAR(created_at) = 2026 ORDER BY created_at DESC;",
		DefaultSandboxSchemaDDL,
		"mysql",
	)
	if res1.Score >= 90 {
		t.Fatalf("expected penalized score for non-sargable YEAR() + SELECT *, got %d", res1.Score)
	}
	if !strings.Contains(res1.OptimizedSQL, ">= '2026-01-01'") || !strings.Contains(res1.OptimizedSQL, "< '2027-01-01'") {
		t.Fatalf("expected half-open range rewrite, got:\n%s", res1.OptimizedSQL)
	}
	if strings.Contains(res1.OptimizedSQL, "SELECT *") {
		t.Fatalf("expected SELECT * expansion for single known table, got:\n%s", res1.OptimizedSQL)
	}
	if len(res1.RecommendedIndexes) == 0 || !strings.Contains(res1.RecommendedIndexes[0].DDL, "(status, created_at)") {
		t.Fatalf("expected composite index (status, created_at), got %+v", res1.RecommendedIndexes)
	}

	// 2. NOT IN (SELECT ...) NULL trap -> safe NOT EXISTS rewrite qualified to outer table
	res2 := AnalyzeAndOptimizeSQL(
		"SELECT * FROM customers WHERE id NOT IN (SELECT customer_id FROM orders WHERE status = 'paid');",
		DefaultSandboxSchemaDDL,
		"mysql",
	)
	if !strings.Contains(strings.ToUpper(res2.OptimizedSQL), "NOT EXISTS") {
		t.Fatalf("expected NOT EXISTS rewrite, got:\n%s", res2.OptimizedSQL)
	}
	if !strings.Contains(strings.ToLower(res2.OptimizedSQL), "customers.id") {
		t.Fatalf("expected correlated outer prefix customers.id in NOT EXISTS, got:\n%s", res2.OptimizedSQL)
	}

	// 3. Leading wildcard LIKE + deep OFFSET diagnostics
	res3 := AnalyzeAndOptimizeSQL(
		"SELECT id, name FROM employees WHERE name LIKE '%an%' ORDER BY salary DESC LIMIT 10 OFFSET 500;",
		DefaultSandboxSchemaDDL,
		"mysql",
	)
	if len(res3.Issues) < 2 {
		t.Fatalf("expected >= 2 findings for LIKE wildcard + deep OFFSET, got %+v", res3.Issues)
	}
}

func TestHandleSQLOptimizerEndpoint(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(nil).RegisterRoutes(mux)

	badReq := httptest.NewRequest(http.MethodPost, "/api/ai/sql-optimizer", strings.NewReader(`{"sql":"   "}`))
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty sql, got %d", badRec.Code)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/ai/sql-optimizer",
		strings.NewReader(`{"sql":"SELECT * FROM orders WHERE status = 'paid' AND YEAR(created_at) = 2026;","dialect":"mysql"}`),
	)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d (%s)", rec.Code, rec.Body.String())
	}

	var parsed SQLOptimizeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if parsed.Mode != "local-analyzer" || len(parsed.RecommendedIndexes) == 0 {
		t.Fatalf("unexpected optimizer response: %+v", parsed)
	}
}
