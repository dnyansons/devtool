package aitools

import (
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
