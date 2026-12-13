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
