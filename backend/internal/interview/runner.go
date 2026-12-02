package interview

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"Dnyansons/internal/config"
	"Dnyansons/internal/models"
)

// Runner evaluates user submissions for Go, PHP, SQL, and Output Prediction questions.
type Runner struct {
	cfg       config.Config
	sandboxDB *sql.DB
}

// NewRunner constructs an execution evaluator using configured language runtimes and sandbox DB.
func NewRunner(cfg config.Config, sandboxDB *sql.DB) *Runner {
	return &Runner{cfg: cfg, sandboxDB: sandboxDB}
}

// Evaluate runs a submission against a question and returns test results and output.
func (r *Runner) Evaluate(ctx context.Context, q models.InterviewQuestion, code, selectedOption string) models.RunResult {
	start := time.Now()

	if q.Category == models.CategoryOutputPrediction {
		passed := strings.EqualFold(strings.TrimSpace(selectedOption), strings.TrimSpace(q.CorrectOption))
		return models.RunResult{
			Passed:     passed,
			Output:     selectedOption,
			DurationMs: time.Since(start).Milliseconds(),
			Explain:    q.Explanation,
		}
	}

	var out string
	var runErr string

	switch strings.ToLower(q.Language) {
	case "go":
		out, runErr = r.runGo(ctx, code)
	case "php":
		out, runErr = r.runPHP(ctx, code)
	case "js", "javascript", "nodejs", "node":
		out, runErr = r.runNode(ctx, code)
	case "sql":
		out, runErr = r.runSQL(ctx, code)
	default:
		runErr = fmt.Sprintf("unsupported language %q", q.Language)
	}

	duration := time.Since(start).Milliseconds()
	normOut := normalizeOutput(out)
	normExp := normalizeOutput(q.ExpectedOutput)

	if runErr != "" {
		return models.RunResult{
			Passed:     false,
			Output:     normOut,
			Error:      runErr,
			DurationMs: duration,
			Tests: []models.TestCaseResult{
				{
					Name:     "Execution",
					Passed:   false,
					Expected: normExp,
					Actual:   normOut,
					Error:    runErr,
				},
			},
		}
	}

	passed := normExp != "" && normOut == normExp
	testName := "Verification Suite"
	if len(q.TestCases) > 0 && q.TestCases[0].Name != "" {
		testName = q.TestCases[0].Name
	}

	return models.RunResult{
		Passed:     passed,
		Output:     normOut,
		DurationMs: duration,
		Tests: []models.TestCaseResult{
			{
				Name:     testName,
				Passed:   passed,
				Expected: normExp,
				Actual:   normOut,
			},
		},
	}
}

func (r *Runner) runGo(ctx context.Context, code string) (string, string) {
	if strings.TrimSpace(code) == "" {
		return "", "Code cannot be empty"
	}
	tmpDir, err := os.MkdirTemp("", "Dnyansons-go-*")
	if err != nil {
		return "", fmt.Sprintf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	mainFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(mainFile, []byte(code), 0o600); err != nil {
		return "", fmt.Sprintf("write main.go: %v", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, r.cfg.GoBin, "run", mainFile)
	cmd.Dir = tmpDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return stdout.String(), "Execution timed out (10s limit)"
		}
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return stdout.String(), errMsg
	}
	return stdout.String(), ""
}

func (r *Runner) runPHP(ctx context.Context, code string) (string, string) {
	if strings.TrimSpace(code) == "" {
		return "", "Code cannot be empty"
	}
	tmpDir, err := os.MkdirTemp("", "Dnyansons-php-*")
	if err != nil {
		return "", fmt.Sprintf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	mainFile := filepath.Join(tmpDir, "main.php")
	if err := os.WriteFile(mainFile, []byte(code), 0o600); err != nil {
		return "", fmt.Sprintf("write main.php: %v", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, r.cfg.PHPBin, "-f", mainFile)
	cmd.Dir = tmpDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return stdout.String(), "Execution timed out (8s limit)"
		}
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = stdout.String() + "\n" + err.Error()
		}
		return stdout.String(), strings.TrimSpace(errMsg)
	}
	return stdout.String(), ""
}

func (r *Runner) runNode(ctx context.Context, code string) (string, string) {
	if strings.TrimSpace(code) == "" {
		return "", "Code cannot be empty"
	}
	tmpDir, err := os.MkdirTemp("", "Dnyansons-node-*")
	if err != nil {
		return "", fmt.Sprintf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	mainFile := filepath.Join(tmpDir, "main.js")
	if err := os.WriteFile(mainFile, []byte(code), 0o600); err != nil {
		return "", fmt.Sprintf("write main.js: %v", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, r.cfg.NodeBin, mainFile)
	cmd.Dir = tmpDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return stdout.String(), "Execution timed out (8s limit)"
		}
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = stdout.String() + "\n" + err.Error()
		}
		return stdout.String(), strings.TrimSpace(errMsg)
	}
	return stdout.String(), ""
}

func (r *Runner) runSQL(ctx context.Context, query string) (string, string) {
	if r.sandboxDB == nil {
		return "", "SQL sandbox database is unavailable"
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return "", "SQL query cannot be empty"
	}

	if err := validateReadOnlySQL(q); err != nil {
		return "", err.Error()
	}

	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.sandboxDB.QueryContext(runCtx, q)
	if err != nil {
		return "", err.Error()
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return "", err.Error()
	}
	colTypes, _ := rows.ColumnTypes()

	var lines []string
	rawVals := make([][]byte, len(cols))
	scanArgs := make([]any, len(cols))
	for i := range rawVals {
		scanArgs[i] = &rawVals[i]
	}

	rowCount := 0
	for rows.Next() {
		if rowCount >= 100 {
			break
		}
		if err := rows.Scan(scanArgs...); err != nil {
			return "", err.Error()
		}
		cells := make([]string, len(cols))
		for i, b := range rawVals {
			if b == nil {
				cells[i] = "NULL"
				continue
			}
			val := string(b)
			if i < len(colTypes) && strings.EqualFold(colTypes[i].DatabaseTypeName(), "DATE") {
				if parsed, err := time.Parse(time.RFC3339, val); err == nil {
					val = parsed.Format("2006-01-02")
				}
			}
			cells[i] = val
		}
		lines = append(lines, strings.Join(cells, " | "))
		rowCount++
	}
	if err := rows.Err(); err != nil {
		return "", err.Error()
	}

	return strings.Join(lines, "\n"), ""
}

func validateReadOnlySQL(q string) error {
	trimmed := strings.TrimSpace(strings.TrimSuffix(q, ";"))
	if strings.Contains(trimmed, ";") {
		return fmt.Errorf("only a single SELECT/WITH query is allowed in the sandbox")
	}
	upper := strings.ToUpper(trimmed)
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") && !strings.HasPrefix(upper, "EXPLAIN") {
		return fmt.Errorf("sandbox only allows read-only SELECT, WITH, or EXPLAIN queries")
	}
	forbidden := []string{"INSERT ", "UPDATE ", "DELETE ", "DROP ", "ALTER ", "TRUNCATE ", "CREATE ", "GRANT ", "REVOKE ", "INTO OUTFILE"}
	for _, kw := range forbidden {
		if strings.Contains(upper, kw) {
			return fmt.Errorf("forbidden keyword %q in read-only SQL sandbox", strings.TrimSpace(kw))
		}
	}
	return nil
}

func normalizeOutput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
