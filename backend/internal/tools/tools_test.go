package tools

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProcessJSON(t *testing.T) {
	res := ProcessJSON(jsonRequest{
		Input:  `{"b":2,"a":[1,3]}`,
		Mode:   "format",
		Indent: "2",
	})
	if !res.Valid {
		t.Fatalf("expected valid JSON, got error: %s", res.Error)
	}
	if res.Stats.Keys != 2 || res.Stats.RootType != "object" {
		t.Fatalf("unexpected stats: %+v", res.Stats)
	}

	bad := ProcessJSON(jsonRequest{Input: "{\n  \"a\": 1,\n  \"b\": \n}", Mode: "validate"})
	if bad.Valid {
		t.Fatal("expected invalid JSON")
	}
	if bad.Stats.Line < 3 {
		t.Fatalf("expected line >= 3, got %d", bad.Stats.Line)
	}
}

func TestFormatSQL(t *testing.T) {
	out, count := FormatSQL("select id, count(o.id), coalesce(sum(o.amount), 0) from users where active = 1 and role = 'admin' order by id desc", false, true, 2)
	if count == 0 {
		t.Fatal("expected tokens > 0")
	}
	if !strings.Contains(out, "SELECT\n") || !strings.Contains(out, "\nFROM users") || !strings.Contains(out, "\nWHERE active = 1") {
		t.Fatalf("unexpected formatted SQL:\n%s", out)
	}
	if !strings.Contains(out, "COUNT(o.id)") || !strings.Contains(out, "COALESCE(SUM(o.amount), 0)") {
		t.Fatalf("expected MySQL-valid function calls without spaces before '(', got:\n%s", out)
	}
}

func TestEvaluateCron(t *testing.T) {
	from := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	res := EvaluateCron("*/15 9-17 * * MON-FRI", from, 5)
	if !res.Valid {
		t.Fatalf("expected valid cron, got error: %s", res.Error)
	}
	if len(res.NextRuns) != 5 {
		t.Fatalf("expected 5 next runs, got %d", len(res.NextRuns))
	}

	bad := EvaluateCron("99 * * * *", from, 5)
	if bad.Valid {
		t.Fatal("expected invalid minute cron to fail")
	}
}

func TestTestRegex(t *testing.T) {
	res := TestRegex(regexRequest{
		Pattern:     `(\w+)@(\w+\.\w+)`,
		Flags:       "gi",
		Text:        "Contact alice@example.com or BOB@dev.io",
		Replacement: "$1 [at] $2",
	})
	if !res.Valid || res.MatchCount != 2 {
		t.Fatalf("expected 2 matches, got %+v", res)
	}
	if res.Matches[0].Groups[0] != "alice" || res.Matches[1].Groups[1] != "dev.io" {
		t.Fatalf("unexpected groups: %+v", res.Matches)
	}
}

func TestToolHTTPBoundsAndSnippetValidation(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(nil).RegisterRoutes(mux)

	// Trailing JSON token rejected with 400
	reqTrail := httptest.NewRequest(http.MethodPost, "/api/tools/json", strings.NewReader(`{"input":"{}"}{"extra":1}`))
	recTrail := httptest.NewRecorder()
	mux.ServeHTTP(recTrail, reqTrail)
	if recTrail.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for trailing JSON, got %d", recTrail.Code)
	}

	// Oversized snippet payload rejected with 400
	bigInput := `{"tool_slug":"json","title":"t","input":"` + strings.Repeat("a", (256<<10)+10) + `"}`
	reqBig := httptest.NewRequest(http.MethodPost, "/api/snippets", strings.NewReader(bigInput))
	recBig := httptest.NewRecorder()
	mux.ServeHTTP(recBig, reqBig)
	if recBig.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized snippet input, got %d", recBig.Code)
	}
}
