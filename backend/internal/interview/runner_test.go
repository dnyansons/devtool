package interview

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"Dnyansons/internal/config"
	"Dnyansons/internal/models"
	"Dnyansons/internal/seed"
	_ "github.com/go-sql-driver/mysql"
)

func TestAllRunnableSolutionsPass(t *testing.T) {
	cfg := config.Load()

	var sandboxDB *sql.DB
	if db, err := sql.Open("mysql", cfg.DSN(cfg.SandboxDB)); err == nil {
		if err := db.Ping(); err == nil {
			sandboxDB = db
			defer db.Close()
		}
	}

	r := NewRunner(cfg, sandboxDB)
	all := seed.AllQuestions()

	for _, q := range all {
		if q.Category != models.CategoryCodingChallenge && q.Category != models.CategoryPracticalExercise {
			continue
		}
		if q.Language == "sql" && sandboxDB == nil {
			t.Skip("MySQL sandbox not running; skipping SQL test")
		}
		res := r.Evaluate(context.Background(), q, q.SolutionCode, "")
		if !res.Passed {
			t.Fatalf("question %s (%s) FAILED: err=%q actual=%q expected=%q",
				q.Slug, q.Language, res.Error, res.Output, q.ExpectedOutput)
		}
	}
}

func TestRunnerSecurityControls(t *testing.T) {
	t.Setenv("DB_PASSWORD", "super-secret-value")
	env := sanitizedExecEnv(t.TempDir())
	for _, entry := range env {
		if strings.HasPrefix(entry, "DB_PASSWORD=") {
			t.Fatalf("sanitizedExecEnv leaked DB_PASSWORD")
		}
	}

	rDisabled := NewRunner(config.Config{CodeRunnerMode: "disabled"}, nil)
	resDisabled := rDisabled.Evaluate(context.Background(), models.InterviewQuestion{
		Category: models.CategoryCodingChallenge,
		Language: "go",
	}, "package main\nfunc main(){}", "")
	if resDisabled.Passed || !strings.Contains(resDisabled.Error, "disabled") {
		t.Fatalf("expected disabled runner error, got %+v", resDisabled)
	}

	rLocal := NewRunner(config.Load(), nil)
	oversized := strings.Repeat("a", maxUserCodeBytes+10)
	resBig := rLocal.Evaluate(context.Background(), models.InterviewQuestion{
		Category: models.CategoryCodingChallenge,
		Language: "go",
	}, oversized, "")
	if resBig.Passed || !strings.Contains(resBig.Error, "exceeds maximum length") {
		t.Fatalf("expected oversized code error, got %+v", resBig)
	}

	lb := &limitedBuffer{limit: 16}
	_, _ = lb.Write([]byte(strings.Repeat("x", 64)))
	if !lb.truncated || !strings.Contains(lb.String(), "truncated") {
		t.Fatalf("expected limitedBuffer truncation, got %q", lb.String())
	}
}
