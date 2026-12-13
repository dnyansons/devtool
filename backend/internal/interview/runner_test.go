package interview

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	"Dnyansons/internal/config"
	"Dnyansons/internal/models"
	"Dnyansons/internal/seed"
	_ "github.com/go-sql-driver/mysql"
)

func TestAllRunnableSolutionsPass(t *testing.T) {
	cfg := config.Load()
	if os.Getenv("CODE_RUNNER_MODE") == "" {
		cfg.CodeRunnerMode = "local"
	}

	var sandboxDB *sql.DB
	if db, err := sql.Open("mysql", cfg.SandboxDSN(cfg.SandboxDB)); err == nil {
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

	for _, mode := range []string{"", "disabled", "mock", "unexpected"} {
		for _, lang := range []string{"go", "php", "nodejs"} {
			rBlocked := NewRunner(config.Config{CodeRunnerMode: mode}, nil)
			resBlocked := rBlocked.Evaluate(context.Background(), models.InterviewQuestion{
				Category: models.CategoryCodingChallenge,
				Language: lang,
			}, "code", "")
			if resBlocked.Passed || !strings.Contains(resBlocked.Error, "disabled") {
				t.Fatalf("mode=%q lang=%q expected disabled runner error, got %+v", mode, lang, resBlocked)
			}
		}
	}

	rLocal := NewRunner(config.Config{CodeRunnerMode: "local"}, nil)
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
