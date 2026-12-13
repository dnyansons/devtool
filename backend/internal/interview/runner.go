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
	"Dnyansons/internal/security"
)

const (
	maxUserCodeBytes  = 32 * 1024 // 32 KiB
	maxExecOutputByte = 64 * 1024 // 64 KiB
)

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (lb *limitedBuffer) Write(p []byte) (int, error) {
	if lb.buf.Len() >= lb.limit {
		lb.truncated = true
		return len(p), nil
	}
	rem := lb.limit - lb.buf.Len()
	if len(p) > rem {
		lb.buf.Write(p[:rem])
		lb.truncated = true
		return len(p), nil
	}
	return lb.buf.Write(p)
}

func (lb *limitedBuffer) String() string {
	s := lb.buf.String()
	if lb.truncated {
		return s + "\n...[output truncated]"
	}
	return s
}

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

	if len(code) > maxUserCodeBytes {
		return models.RunResult{
			Passed:     false,
			Error:      fmt.Sprintf("code exceeds maximum length of %d bytes", maxUserCodeBytes),
			DurationMs: time.Since(start).Milliseconds(),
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

func sanitizedExecEnv(tmpDir string) []string {
	allow := []string{
		"PATH", "SYSTEMROOT", "COMSPEC", "WINDIR",
		"LOCALAPPDATA", "APPDATA", "USERPROFILE",
		"GOPATH", "GOCACHE", "GOMODCACHE",
		"GOMAXPROCS", "GOFLAGS", "GOMEMLIMIT", "UV_THREADPOOL_SIZE",
	}
	env := []string{
		"TMP=" + tmpDir,
		"TEMP=" + tmpDir,
		"TMPDIR=" + tmpDir,
		"GOTMPDIR=" + tmpDir,
		"HOME=" + tmpDir,
	}
	for _, k := range allow {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

func execBounded(ctx context.Context, timeout time.Duration, dir string, env []string, name string, args ...string) (string, string) {
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	stdout := &limitedBuffer{limit: maxExecOutputByte}
	stderr := &limitedBuffer{limit: maxExecOutputByte}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return stdout.String(), fmt.Sprintf("Execution timed out (%s limit)", timeout)
		}
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			if outStr := strings.TrimSpace(stdout.String()); outStr != "" {
				errMsg = outStr + "\n" + err.Error()
			} else {
				errMsg = err.Error()
			}
		}
		return stdout.String(), strings.TrimSpace(errMsg)
	}
	return stdout.String(), ""
}

func (r *Runner) runInDocker(ctx context.Context, timeout time.Duration, tmpDir, image string, innerCmd ...string) (string, string) {
	args := []string{
		"run", "--rm",
		"--network=none",
		"--read-only",
		"--tmpfs", "/tmp:rw,exec,nosuid,size=64m",
		"--memory=128m",
		"--cpus=0.5",
		"--pids-limit=64",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"-v", tmpDir + ":/work:ro",
		"-w", "/work",
		image,
	}
	args = append(args, innerCmd...)
	return execBounded(ctx, timeout, tmpDir, sanitizedExecEnv(tmpDir), "docker", args...)
}

func (r *Runner) isCodeExecutionEnabled() bool {
	return r.cfg.CodeRunnerMode == "local" || r.cfg.CodeRunnerMode == "docker"
}

func (r *Runner) runGo(ctx context.Context, code string) (string, string) {
	if strings.TrimSpace(code) == "" {
		return "", "Code cannot be empty"
	}
	if !r.isCodeExecutionEnabled() {
		return "", "Go code execution is disabled in this environment"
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

	if r.cfg.CodeRunnerMode == "docker" {
		return r.runInDocker(ctx, 10*time.Second, tmpDir, r.cfg.DockerGoImage, "go", "run", "/work/main.go")
	}
	return execBounded(ctx, 10*time.Second, tmpDir, sanitizedExecEnv(tmpDir), r.cfg.GoBin, "run", mainFile)
}

func (r *Runner) runPHP(ctx context.Context, code string) (string, string) {
	if strings.TrimSpace(code) == "" {
		return "", "Code cannot be empty"
	}
	if !r.isCodeExecutionEnabled() {
		return "", "PHP code execution is disabled in this environment"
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

	const disabledFuncs = "exec,shell_exec,system,passthru,proc_open,popen,curl_exec,curl_multi_exec,parse_ini_file,show_source,fsockopen,pfsockopen,stream_socket_client,dl"
	if r.cfg.CodeRunnerMode == "docker" {
		return r.runInDocker(
			ctx, 8*time.Second, tmpDir, r.cfg.DockerPHPImage,
			"php",
			"-d", "open_basedir=/work",
			"-d", "disable_functions="+disabledFuncs,
			"-d", "allow_url_fopen=0",
			"-d", "allow_url_include=0",
			"-d", "memory_limit=64M",
			"-f", "/work/main.php",
		)
	}

	return execBounded(
		ctx, 8*time.Second, tmpDir, sanitizedExecEnv(tmpDir), r.cfg.PHPBin,
		"-d", "open_basedir="+tmpDir,
		"-d", "disable_functions="+disabledFuncs,
		"-d", "allow_url_fopen=0",
		"-d", "allow_url_include=0",
		"-d", "memory_limit=64M",
		"-f", mainFile,
	)
}

func (r *Runner) runNode(ctx context.Context, code string) (string, string) {
	if strings.TrimSpace(code) == "" {
		return "", "Code cannot be empty"
	}
	if !r.isCodeExecutionEnabled() {
		return "", "Node.js code execution is disabled in this environment"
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

	if r.cfg.CodeRunnerMode == "docker" {
		return r.runInDocker(ctx, 8*time.Second, tmpDir, r.cfg.DockerNodeImage, "node", "--max-old-space-size=64", "/work/main.js")
	}
	return execBounded(ctx, 8*time.Second, tmpDir, sanitizedExecEnv(tmpDir), r.cfg.NodeBin, "--max-old-space-size=64", mainFile)
}

func (r *Runner) runSQL(ctx context.Context, query string) (string, string) {
	if r.sandboxDB == nil {
		return "", "SQL sandbox database is unavailable"
	}
	cleanSQL, err := security.SanitizeReadOnlySQL(query, r.cfg.DBName)
	if err != nil {
		return "", err.Error()
	}

	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.sandboxDB.QueryContext(runCtx, cleanSQL)
	if err != nil {
		return "", security.SanitizeSQLError(err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return "", security.SanitizeSQLError(err)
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

func normalizeOutput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
