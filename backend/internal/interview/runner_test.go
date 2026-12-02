package interview

import (
	"context"
	"database/sql"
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
