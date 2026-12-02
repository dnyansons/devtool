package aitools

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"Dnyansons/internal/tools"
)

// Handler exposes /api/ai/* endpoints for Explain Code, SQL Generator, and Live SQL Sandbox preview.
type Handler struct {
	sandboxDB *sql.DB
}

// NewHandler creates an AI tools HTTP handler.
func NewHandler(sandboxDB *sql.DB) *Handler {
	return &Handler{sandboxDB: sandboxDB}
}

// RegisterRoutes mounts all AI tool routes on mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/ai/explain-code", h.handleExplainCode)
	mux.HandleFunc("POST /api/ai/sql-generator", h.handleSQLGenerator)
	mux.HandleFunc("POST /api/ai/sql-run", h.handleSQLRun)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// --- 1. Explain Code ---

type explainRequest struct {
	Code     string `json:"code"`
	Language string `json:"language"` // auto | go | php | sql | js
	Detail   string `json:"detail"`   // concise | deep
	APIKey   string `json:"api_key,omitempty"`
	APIBase  string `json:"api_base,omitempty"`
	Model    string `json:"model,omitempty"`
}

type WalkthroughStep struct {
	Lines  string `json:"lines"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

type CodeSymbol struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Line int    `json:"line"`
}

type PitfallItem struct {
	Severity string `json:"severity"` // warn | info | security
	Message  string `json:"message"`
}

type ExplainResponse struct {
	Language    string            `json:"language"`
	Mode        string            `json:"mode"` // ast-engine | llm
	Summary     string            `json:"summary"`
	Complexity  string            `json:"complexity"`
	LineCount   int               `json:"line_count"`
	Walkthrough []WalkthroughStep `json:"walkthrough"`
	Symbols     []CodeSymbol      `json:"symbols"`
	Pitfalls    []PitfallItem     `json:"pitfalls"`
	Suggestions []string          `json:"suggestions"`
}

func (h *Handler) handleExplainCode(w http.ResponseWriter, r *http.Request) {
	var req explainRequest
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(req.Code) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "code cannot be empty"})
		return
	}

	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	}
	if apiKey != "" {
		if llmRes, err := callLLMExplain(r.Context(), req, apiKey); err == nil {
			writeJSON(w, http.StatusOK, llmRes)
			return
		}
	}

	writeJSON(w, http.StatusOK, ExplainCodeLocally(req.Code, req.Language))
}

// ExplainCodeLocally analyzes Go (via go/parser + go/ast), PHP, SQL, or JS code deterministically.
func ExplainCodeLocally(code, langHint string) ExplainResponse {
	lang := detectLanguage(code, langHint)
	lines := strings.Split(strings.ReplaceAll(code, "\r\n", "\n"), "\n")

	switch lang {
	case "go":
		return explainGo(code, lines)
	case "php":
		return explainPHP(code, lines)
	case "sql":
		return explainSQL(code, lines)
	default:
		return explainJS(code, lines, lang)
	}
}

func detectLanguage(code, hint string) string {
	h := strings.ToLower(strings.TrimSpace(hint))
	if h != "" && h != "auto" {
		return h
	}
	trimmed := strings.TrimSpace(code)
	lower := strings.ToLower(trimmed)
	if strings.Contains(trimmed, "<?php") || strings.Contains(trimmed, "->") && strings.Contains(trimmed, "$") {
		return "php"
	}
	if regexp.MustCompile(`(?m)^\s*(package\s+\w+|func\s+\w*|type\s+\w+\s+struct)`).MatchString(trimmed) {
		return "go"
	}
	if regexp.MustCompile(`(?is)^\s*(with|select|insert|update|delete|create\s+table|explain)\b`).MatchString(lower) {
		return "sql"
	}
	if strings.Contains(trimmed, "=>") || strings.Contains(trimmed, "const ") || strings.Contains(trimmed, "async ") {
		return "js"
	}
	if strings.Contains(trimmed, "$") {
		return "php"
	}
	return "go"
}

func explainGo(code string, lines []string) ExplainResponse {
	res := ExplainResponse{
		Language:    "go",
		Mode:        "ast-engine",
		LineCount:   len(lines),
		Walkthrough: []WalkthroughStep{},
		Symbols:     []CodeSymbol{},
		Pitfalls:    []PitfallItem{},
		Suggestions: []string{},
	}

	// Ensure parseable even if user pasted a snippet without package main
	src := code
	lineOffset := 0
	if !regexp.MustCompile(`(?m)^\s*package\s+\w+`).MatchString(src) {
		src = "package snippet\n" + src
		lineOffset = -1
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "snippet.go", src, parser.ParseComments)
	if err != nil {
		res.Summary = fmt.Sprintf("Go snippet (%d lines). Partial syntax parse note: %v", len(lines), err)
		res.Complexity = "Unable to compute full AST complexity due to incomplete snippet"
		res.Walkthrough = genericLineWalkthrough(lines)
		return res
	}

	maxLoopDepth := 0
	goroutines := 0
	defers := 0
	deferInLoop := false
	errChecks := 0
	unbufferedChan := false
	hasSelect := false
	hasMutex := false
	hasContext := false

	var fnNames []string
	var structNames []string

	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if path == "context" {
			hasContext = true
		}
		if path == "sync" {
			hasMutex = true
		}
	}

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, sp := range d.Specs {
				if ts, ok := sp.(*ast.TypeSpec); ok {
					pos := fset.Position(ts.Pos()).Line + lineOffset
					kind := "type"
					switch ts.Type.(type) {
					case *ast.StructType:
						kind = "struct"
						structNames = append(structNames, ts.Name.Name)
					case *ast.InterfaceType:
						kind = "interface"
					}
					res.Symbols = append(res.Symbols, CodeSymbol{Kind: kind, Name: ts.Name.Name, Line: maxInt(1, pos)})
					res.Walkthrough = append(res.Walkthrough, WalkthroughStep{
						Lines:  fmt.Sprintf("L%d", maxInt(1, pos)),
						Title:  fmt.Sprintf("Defines %s `%s`", kind, ts.Name.Name),
						Detail: fmt.Sprintf("Declares a %s named %s to model domain state or behavior contracts.", kind, ts.Name.Name),
					})
				}
			}
		case *ast.FuncDecl:
			startL := maxInt(1, fset.Position(d.Pos()).Line+lineOffset)
			endL := maxInt(startL, fset.Position(d.End()).Line+lineOffset)
			name := d.Name.Name
			kind := "func"
			if d.Recv != nil && len(d.Recv.List) > 0 {
				kind = "method"
			}
			fnNames = append(fnNames, name)
			res.Symbols = append(res.Symbols, CodeSymbol{Kind: kind, Name: name, Line: startL})

			detail := summarizeGoFuncBody(d, fset, &maxLoopDepth, &goroutines, &defers, &deferInLoop, &errChecks, &unbufferedChan, &hasSelect)
			res.Walkthrough = append(res.Walkthrough, WalkthroughStep{
				Lines:  fmt.Sprintf("L%d–L%d", startL, endL),
				Title:  fmt.Sprintf("%s `%s`", strings.Title(kind), name),
				Detail: detail,
			})
		}
	}

	var parts []string
	if file.Name != nil && file.Name.Name != "snippet" {
		parts = append(parts, fmt.Sprintf("Go package `%s`", file.Name.Name))
	} else {
		parts = append(parts, "Go code snippet")
	}
	if len(structNames) > 0 {
		parts = append(parts, fmt.Sprintf("defining type(s) %s", strings.Join(structNames, ", ")))
	}
	if len(fnNames) > 0 {
		parts = append(parts, fmt.Sprintf("with %d function(s)/method(s) (%s)", len(fnNames), strings.Join(fnNames, ", ")))
	}
	if goroutines > 0 {
		parts = append(parts, fmt.Sprintf("spawning %d concurrent goroutine(s)", goroutines))
	}
	res.Summary = strings.Join(parts, " ") + "."

	switch {
	case maxLoopDepth >= 2:
		res.Complexity = fmt.Sprintf("Nested loop depth %d detected — check for O(n^%d) time complexity on large inputs.", maxLoopDepth, maxLoopDepth)
	case maxLoopDepth == 1:
		res.Complexity = "Single-level loop detected — typically O(n) linear time relative to input collection size."
	default:
		res.Complexity = "No loops detected — constant-time O(1) control flow per invocation."
	}

	if deferInLoop {
		res.Pitfalls = append(res.Pitfalls, PitfallItem{
			Severity: "warn",
			Message:  "`defer` inside a loop does not execute until the enclosing function returns, risking resource/file-descriptor exhaustion.",
		})
	}
	if unbufferedChan && hasSelect {
		res.Pitfalls = append(res.Pitfalls, PitfallItem{
			Severity: "warn",
			Message:  "Unbuffered channel combined with `select` timeout can leak goroutines if the receiver exits early. Consider a buffered channel `make(chan T, 1)`.",
		})
	}
	if goroutines > 0 && !hasContext && !hasMutex {
		res.Pitfalls = append(res.Pitfalls, PitfallItem{
			Severity: "info",
			Message:  "Goroutine spawned without visible `context.Context` or `sync` primitives—ensure clear cancellation and ownership.",
		})
	}
	if errChecks > 0 {
		res.Suggestions = append(res.Suggestions, fmt.Sprintf("Found %d explicit error check(s); wrap propagated errors with `fmt.Errorf(\"...: %%w\", err)` for caller diagnostics.", errChecks))
	}
	if len(res.Suggestions) == 0 {
		res.Suggestions = append(res.Suggestions, "Run `go vet ./...` and `go test -race ./...` if this code is shared across goroutines.")
	}
	return res
}

func summarizeGoFuncBody(
	fn *ast.FuncDecl,
	fset *token.FileSet,
	maxLoopDepth *int,
	goroutines, defers *int,
	deferInLoop *bool,
	errChecks *int,
	unbufferedChan, hasSelect *bool,
) string {
	var notes []string
	loopDepth := 0
	localGo := 0
	localDefer := 0

	var walk func(n ast.Node)
	walk = func(n ast.Node) {
		if n == nil {
			return
		}
		switch node := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			loopDepth++
			if loopDepth > *maxLoopDepth {
				*maxLoopDepth = loopDepth
			}
			ast.Inspect(node, func(child ast.Node) bool {
				if child == node {
					return true
				}
				if _, isDefer := child.(*ast.DeferStmt); isDefer {
					*deferInLoop = true
				}
				return true
			})
			switch x := node.(type) {
			case *ast.ForStmt:
				walk(x.Body)
			case *ast.RangeStmt:
				walk(x.Body)
			}
			loopDepth--
			return
		case *ast.GoStmt:
			*goroutines++
			localGo++
		case *ast.DeferStmt:
			*defers++
			localDefer++
		case *ast.SelectStmt:
			*hasSelect = true
		case *ast.CallExpr:
			if id, ok := node.Fun.(*ast.Ident); ok && id.Name == "make" && len(node.Args) == 1 {
				if _, isChan := node.Args[0].(*ast.ChanType); isChan {
					*unbufferedChan = true
				}
			}
		case *ast.IfStmt:
			if bin, ok := node.Cond.(*ast.BinaryExpr); ok {
				if id, ok := bin.X.(*ast.Ident); ok && id.Name == "err" && bin.Op == token.NEQ {
					*errChecks++
				}
			}
		}
		ast.Inspect(n, func(child ast.Node) bool {
			if child == n {
				return true
			}
			switch child.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				walk(child)
				return false
			case *ast.GoStmt, *ast.DeferStmt, *ast.SelectStmt, *ast.CallExpr, *ast.IfStmt:
				walk(child)
				return false
			}
			return true
		})
	}
	if fn.Body != nil {
		walk(fn.Body)
	}

	if fn.Type.Params != nil {
		notes = append(notes, fmt.Sprintf("accepts %d parameter group(s)", len(fn.Type.Params.List)))
	}
	if localGo > 0 {
		notes = append(notes, fmt.Sprintf("launches %d goroutine(s)", localGo))
	}
	if localDefer > 0 {
		notes = append(notes, fmt.Sprintf("schedules %d deferred cleanup(s)", localDefer))
	}
	if len(notes) == 0 {
		return "Executes synchronous logic block."
	}
	return strings.ToUpper(notes[0][:1]) + notes[0][1:] + func() string {
		if len(notes) > 1 {
			return "; " + strings.Join(notes[1:], "; ") + "."
		}
		return "."
	}()
}

func explainPHP(code string, lines []string) ExplainResponse {
	res := ExplainResponse{
		Language:    "php",
		Mode:        "ast-engine",
		LineCount:   len(lines),
		Walkthrough: []WalkthroughStep{},
		Symbols:     []CodeSymbol{},
		Pitfalls:    []PitfallItem{},
		Suggestions: []string{},
	}

	reClass := regexp.MustCompile(`(?m)^\s*(?:readonly\s+|abstract\s+|final\s+)?class\s+(\w+)`)
	reFunc := regexp.MustCompile(`(?m)^\s*(?:public|protected|private|static|\s)*function\s+(\w+)\s*\(`)
	reLoop := regexp.MustCompile(`\b(foreach|for|while)\s*\(`)

	for i, line := range lines {
		ln := i + 1
		if m := reClass.FindStringSubmatch(line); len(m) > 1 {
			res.Symbols = append(res.Symbols, CodeSymbol{Kind: "class", Name: m[1], Line: ln})
			res.Walkthrough = append(res.Walkthrough, WalkthroughStep{
				Lines:  fmt.Sprintf("L%d", ln),
				Title:  fmt.Sprintf("Class `%s`", m[1]),
				Detail: "Defines an object-oriented PHP class encapsulating properties and methods.",
			})
		} else if m := reFunc.FindStringSubmatch(line); len(m) > 1 {
			res.Symbols = append(res.Symbols, CodeSymbol{Kind: "function", Name: m[1], Line: ln})
			res.Walkthrough = append(res.Walkthrough, WalkthroughStep{
				Lines:  fmt.Sprintf("L%d", ln),
				Title:  fmt.Sprintf("Function `%s()`", m[1]),
				Detail: "Declares callable routine/method logic.",
			})
		}
	}
	if len(res.Walkthrough) == 0 {
		res.Walkthrough = genericLineWalkthrough(lines)
	}

	loopCount := len(reLoop.FindAllString(code, -1))
	res.Summary = fmt.Sprintf("PHP 8 script (%d lines) with %d declared symbol(s) and %d loop construct(s).", len(lines), len(res.Symbols), loopCount)
	if loopCount >= 2 {
		res.Complexity = "Multiple loops present — verify whether loops are nested (O(n^2)) or sequential (O(n))."
	} else {
		res.Complexity = "Linear / constant-time flow."
	}

	if regexp.MustCompile(`[^!=]==[^=]`).MatchString(code) {
		res.Pitfalls = append(res.Pitfalls, PitfallItem{
			Severity: "warn",
			Message:  "Loose equality `==` detected; prefer strict comparison `===` to avoid unexpected PHP type juggling.",
		})
	}
	if regexp.MustCompile(`foreach\s*\([^)]*as\s*&\$\w+`).MatchString(code) && !strings.Contains(code, "unset(") {
		res.Pitfalls = append(res.Pitfalls, PitfallItem{
			Severity: "warn",
			Message:  "By-reference `foreach (... as &$v)` without `unset($v)` leaves a dangling reference after the loop.",
		})
	}
	if strings.Contains(code, "PDO") && !strings.Contains(code, "ATTR_EMULATE_PREPARES") {
		res.Suggestions = append(res.Suggestions, "Set `PDO::ATTR_EMULATE_PREPARES => false` for true MySQL native prepared statements.")
	}
	if len(res.Suggestions) == 0 {
		res.Suggestions = append(res.Suggestions, "Use strict scalar/return type hints (`declare(strict_types=1);`) for predictable PHP 8 behavior.")
	}
	return res
}

func explainSQL(code string, lines []string) ExplainResponse {
	upper := strings.ToUpper(code)
	res := ExplainResponse{
		Language:    "sql",
		Mode:        "ast-engine",
		LineCount:   len(lines),
		Walkthrough: []WalkthroughStep{},
		Symbols:     []CodeSymbol{},
		Pitfalls:    []PitfallItem{},
		Suggestions: []string{},
	}

	clauses := []struct {
		kw    string
		title string
		desc  string
	}{
		{"WITH", "CTE Definition (WITH)", "Materializes or inlines named temporary result sets before the outer query executes."},
		{"SELECT", "Projection (SELECT)", "Computes output columns, aliases, or window/aggregate expressions."},
		{"FROM", "Primary Source (FROM)", "Reads the driving base table or CTE."},
		{"LEFT JOIN", "Left Outer Join", "Preserves all rows from the left relation even when matching right rows do not exist (columns become NULL)."},
		{"INNER JOIN", "Inner Join", "Filters to rows with matching keys across both joined tables."},
		{"WHERE", "Row Filter (WHERE)", "Evaluates row-level predicates before grouping or aggregation."},
		{"GROUP BY", "Grouping (GROUP BY)", "Collapses rows into buckets so aggregates (`COUNT`, `SUM`, `AVG`) run per group."},
		{"HAVING", "Group Filter (HAVING)", "Filters aggregated groups after `GROUP BY` completes."},
		{"ORDER BY", "Sorting (ORDER BY)", "Orders the final result set; verify an index supports it to avoid filesort."},
		{"LIMIT", "Pagination (LIMIT)", "Caps the number of returned rows."},
	}

	for _, c := range clauses {
		if regexp.MustCompile(`\b` + c.kw + `\b`).MatchString(upper) {
			res.Walkthrough = append(res.Walkthrough, WalkthroughStep{
				Lines:  c.kw,
				Title:  c.title,
				Detail: c.desc,
			})
		}
	}

	hasWindow := strings.Contains(upper, "OVER (") || strings.Contains(upper, "OVER(")
	hasJoin := strings.Contains(upper, "JOIN")
	res.Summary = fmt.Sprintf("SQL statement (%d lines)%s%s.",
		len(lines),
		func() string {
			if hasJoin {
				return " combining multiple tables via JOIN"
			}
			return ""
		}(),
		func() string {
			if hasWindow {
				return " with window analytics"
			}
			return ""
		}(),
	)
	res.Complexity = "Execution cost depends on index selectivity (`EXPLAIN` key usage) and join cardinality."

	if strings.Contains(upper, "NOT IN") {
		res.Pitfalls = append(res.Pitfalls, PitfallItem{
			Severity: "warn",
			Message:  "`NOT IN (subquery)` returns 0 rows if the subquery yields any `NULL`. Prefer `NOT EXISTS`.",
		})
	}
	if strings.Contains(upper, "SELECT *") {
		res.Suggestions = append(res.Suggestions, "Replace `SELECT *` with explicit column names to enable covering index scans and avoid breaking callers.")
	}
	if !strings.Contains(upper, "LIMIT") && strings.Contains(upper, "SELECT") {
		res.Suggestions = append(res.Suggestions, "Consider adding `LIMIT` or keyset pagination (`WHERE id > ?`) on large tables.")
	}
	return res
}

func explainJS(code string, lines []string, lang string) ExplainResponse {
	res := ExplainResponse{
		Language:    lang,
		Mode:        "ast-engine",
		LineCount:   len(lines),
		Walkthrough: genericLineWalkthrough(lines),
		Symbols:     []CodeSymbol{},
		Pitfalls:    []PitfallItem{},
		Suggestions: []string{"Prefer `const` by default and explicit `try/catch` around `await` calls."},
	}
	reFn := regexp.MustCompile(`(?m)(?:function\s+(\w+)|(?:const|let)\s+(\w+)\s*=\s*(?:async\s*)?\()`)
	for i, line := range lines {
		if m := reFn.FindStringSubmatch(line); len(m) > 0 {
			name := m[1]
			if name == "" {
				name = m[2]
			}
			if name != "" {
				res.Symbols = append(res.Symbols, CodeSymbol{Kind: "function", Name: name, Line: i + 1})
			}
		}
	}
	res.Summary = fmt.Sprintf("JavaScript/TypeScript snippet (%d lines) with %d detected function(s).", len(lines), len(res.Symbols))
	res.Complexity = "Analyzed structure across top-level blocks."
	return res
}

func genericLineWalkthrough(lines []string) []WalkthroughStep {
	var steps []WalkthroughStep
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || t == "{" || t == "}" {
			continue
		}
		if len(steps) >= 8 {
			break
		}
		preview := t
		if len(preview) > 72 {
			preview = preview[:72] + "..."
		}
		steps = append(steps, WalkthroughStep{
			Lines:  fmt.Sprintf("L%d", i+1),
			Title:  preview,
			Detail: "Executes statement or declaration at this line.",
		})
	}
	return steps
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// --- 2. AI SQL Generator ---

type sqlGenRequest struct {
	Prompt    string `json:"prompt"`
	SchemaSQL string `json:"schema_sql"`
	Dialect   string `json:"dialect"` // mysql | postgresql
	APIKey    string `json:"api_key,omitempty"`
	APIBase   string `json:"api_base,omitempty"`
	Model     string `json:"model,omitempty"`
}

type SQLClauseNote struct {
	Clause string `json:"clause"`
	Detail string `json:"detail"`
}

type SQLGenResponse struct {
	SQL         string          `json:"sql"`
	Dialect     string          `json:"dialect"`
	Mode        string          `json:"mode"`
	Explanation string          `json:"explanation"`
	TablesUsed  []string        `json:"tables_used"`
	Clauses     []SQLClauseNote `json:"clauses"`
}

const DefaultSandboxSchemaDDL = `CREATE TABLE departments (
  id INT PRIMARY KEY,
  name VARCHAR(80) NOT NULL
);

CREATE TABLE employees (
  id INT PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  department_id INT NOT NULL,
  salary INT NOT NULL,
  manager_id INT NULL,
  hired_at DATE NOT NULL
);

CREATE TABLE customers (
  id INT PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  email VARCHAR(120) NOT NULL,
  tier VARCHAR(20) NOT NULL
);

CREATE TABLE orders (
  id INT PRIMARY KEY,
  customer_id INT NOT NULL,
  amount DECIMAL(10,2) NOT NULL,
  status VARCHAR(20) NOT NULL,
  created_at DATE NOT NULL
);`

func (h *Handler) handleSQLGenerator(w http.ResponseWriter, r *http.Request) {
	var req sqlGenRequest
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(req.Prompt) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "prompt cannot be empty"})
		return
	}
	if strings.TrimSpace(req.SchemaSQL) == "" {
		req.SchemaSQL = DefaultSandboxSchemaDDL
	}
	if req.Dialect == "" {
		req.Dialect = "mysql"
	}

	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	}
	if apiKey != "" {
		if llmRes, err := callLLMSQLGen(r.Context(), req, apiKey); err == nil {
			writeJSON(w, http.StatusOK, llmRes)
			return
		}
	}

	writeJSON(w, http.StatusOK, GenerateSQLFromPrompt(req.Prompt, req.SchemaSQL, req.Dialect))
}

type parsedTable struct {
	Name    string
	Columns []string
}

func parseDDLSchema(ddl string) []parsedTable {
	reTable := regexp.MustCompile(`(?is)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?[` + "`" + `"]?(\w+)[` + "`" + `"]?\s*\((.*?)\)\s*;`)
	matches := reTable.FindAllStringSubmatch(ddl, -1)
	var tables []parsedTable
	for _, m := range matches {
		name := strings.ToLower(m[1])
		body := m[2]
		var cols []string
		for _, line := range strings.Split(body, ",") {
			fields := strings.Fields(strings.TrimSpace(line))
			if len(fields) < 2 {
				continue
			}
			col := strings.Trim(fields[0], "`\"")
			up := strings.ToUpper(col)
			if up == "PRIMARY" || up == "KEY" || up == "INDEX" || up == "CONSTRAINT" || up == "UNIQUE" || up == "FOREIGN" {
				continue
			}
			cols = append(cols, strings.ToLower(col))
		}
		tables = append(tables, parsedTable{Name: name, Columns: cols})
	}
	return tables
}

// GenerateSQLFromPrompt converts natural language questions into formatted SQL queries using parsed DDL schema.
func GenerateSQLFromPrompt(prompt, schemaSQL, dialect string) SQLGenResponse {
	low := strings.ToLower(prompt)
	tables := parseDDLSchema(schemaSQL)

	limitN := extractLimit(low)
	hasAvgSalary := (strings.Contains(low, "average") || strings.Contains(low, "avg")) && strings.Contains(low, "salary")
	hasTopPerGroup := ((strings.Contains(low, "highest") || strings.Contains(low, "top") || strings.Contains(low, "earner") || strings.Contains(low, "rank")) &&
		(strings.Contains(low, "per department") || strings.Contains(low, "each department"))) ||
		strings.Contains(low, "highest-paid") || strings.Contains(low, "top earner")
	hasRevenue := strings.Contains(low, "revenue") || strings.Contains(low, "sales") || strings.Contains(low, "spent") || strings.Contains(low, "amount") || strings.Contains(low, "orders")
	hasMonthly := strings.Contains(low, "month") || strings.Contains(low, "trend")
	hasNoOrders := strings.Contains(low, "no orders") || strings.Contains(low, "without orders") || strings.Contains(low, "never ordered") || strings.Contains(low, "zero")
	hasEmployee := strings.Contains(low, "employee") || strings.Contains(low, "salary") || strings.Contains(low, "department") || strings.Contains(low, "manager") || strings.Contains(low, "hired")
	hasCustomer := strings.Contains(low, "customer") || hasRevenue || hasNoOrders

	var rawSQL string
	var explanation string
	var used []string
	var clauses []SQLClauseNote

	switch {
	case hasAvgSalary:
		rawSQL = `SELECT d.name AS department, COUNT(e.id) AS headcount, ROUND(AVG(e.salary), 2) AS avg_salary, MAX(e.salary) AS top_salary FROM departments d LEFT JOIN employees e ON e.department_id = d.id GROUP BY d.id, d.name ORDER BY avg_salary DESC;`
		explanation = "Joins `departments` to `employees` and aggregates headcount, average salary, and max salary per department."
		used = []string{"departments", "employees"}
		clauses = []SQLClauseNote{
			{Clause: "LEFT JOIN", Detail: "Keeps every department even if it currently has zero employees."},
			{Clause: "GROUP BY", Detail: "Aggregates salary metrics per department."},
		}

	case hasTopPerGroup:
		rawSQL = `WITH ranked AS (SELECT d.name AS department, e.name AS employee, e.salary, DENSE_RANK() OVER (PARTITION BY e.department_id ORDER BY e.salary DESC) AS rnk FROM employees e JOIN departments d ON d.id = e.department_id) SELECT department, employee, salary FROM ranked WHERE rnk = 1 ORDER BY salary DESC, employee ASC;`
		explanation = "Uses a CTE with `DENSE_RANK()` partitioned by `department_id` to find the top earner(s) in each department including salary ties."
		used = []string{"employees", "departments"}
		clauses = []SQLClauseNote{
			{Clause: "WITH ranked", Detail: "Ranks employees per department by descending salary."},
			{Clause: "WHERE rnk = 1", Detail: "Selects top-ranked employee(s), preserving ties."},
		}

	case hasEmployee && (strings.Contains(low, "manager") || strings.Contains(low, "without")):
		rawSQL = `SELECT e.id, e.name, d.name AS department, e.salary, COALESCE(m.name, 'Top-Level / No Manager') AS manager_name, e.hired_at FROM employees e JOIN departments d ON d.id = e.department_id LEFT JOIN employees m ON m.id = e.manager_id`
		if strings.Contains(low, "without") || strings.Contains(low, "no manager") {
			rawSQL += ` WHERE e.manager_id IS NULL`
		}
		rawSQL += ` ORDER BY e.salary DESC;`
		explanation = "Self-joins `employees` (`e`) to `employees` (`m`) on `manager_id` alongside `departments`."
		used = []string{"employees", "departments"}
		clauses = []SQLClauseNote{
			{Clause: "LEFT JOIN employees m", Detail: "Resolves each employee's manager name without dropping top-level leads."},
		}

	case hasEmployee:
		rawSQL = `SELECT e.id, e.name, d.name AS department, e.salary, e.hired_at FROM employees e JOIN departments d ON d.id = e.department_id`
		if yr := extractYear(low); yr != "" {
			rawSQL += fmt.Sprintf(` WHERE e.hired_at >= '%s-01-01'`, yr)
		}
		rawSQL += ` ORDER BY e.salary DESC`
		if limitN > 0 {
			rawSQL += fmt.Sprintf(` LIMIT %d`, limitN)
		}
		rawSQL += `;`
		explanation = "Retrieves employees joined with their department names, sorted by salary."
		used = []string{"employees", "departments"}
		clauses = []SQLClauseNote{
			{Clause: "JOIN departments", Detail: "Enriches each employee row with its human-readable department."},
		}

	case hasMonthly:
		monthExpr := `DATE_FORMAT(created_at, '%Y-%m')`
		if dialect == "postgresql" {
			monthExpr = `TO_CHAR(created_at, 'YYYY-MM')`
		}
		rawSQL = fmt.Sprintf(`SELECT %s AS month, COUNT(*) AS order_count, SUM(amount) AS monthly_revenue FROM orders WHERE status = 'paid' GROUP BY %s ORDER BY month ASC;`, monthExpr, monthExpr)
		explanation = "Groups paid orders by calendar month to produce a chronological revenue trend."
		used = []string{"orders"}
		clauses = []SQLClauseNote{
			{Clause: "WHERE status = 'paid'", Detail: "Excludes refunded or unpaid orders from revenue totals."},
			{Clause: "GROUP BY month", Detail: "Aggregates order counts and revenue per YYYY-MM bucket."},
		}

	case hasNoOrders:
		rawSQL = `SELECT c.id, c.name, c.email, c.tier FROM customers c LEFT JOIN orders o ON o.customer_id = c.id AND o.status = 'paid' WHERE o.id IS NULL ORDER BY c.id ASC;`
		explanation = "Uses a `LEFT JOIN ... WHERE o.id IS NULL` anti-join pattern to locate customers with zero paid orders safely."
		used = []string{"customers", "orders"}
		clauses = []SQLClauseNote{
			{Clause: "LEFT JOIN + IS NULL", Detail: "Safely finds unmatched customers without `NOT IN` NULL pitfalls."},
		}

	case hasCustomer:
		lim := 10
		if limitN > 0 {
			lim = limitN
		}
		statusCond := "o.status = 'paid'"
		if strings.Contains(low, "refund") {
			statusCond = "o.status = 'refunded'"
		}
		yrFilter := ""
		if yr := extractYear(low); yr != "" {
			yrFilter = fmt.Sprintf(" AND o.created_at >= '%s-01-01'", yr)
		}
		rawSQL = fmt.Sprintf(`SELECT c.id, c.name, c.tier, COUNT(o.id) AS paid_orders, COALESCE(SUM(o.amount), 0.00) AS total_revenue FROM customers c LEFT JOIN orders o ON o.customer_id = c.id AND %s%s GROUP BY c.id, c.name, c.tier ORDER BY total_revenue DESC, c.id ASC LIMIT %d;`, statusCond, yrFilter, lim)
		explanation = "Ranks customers by revenue using a `LEFT JOIN` filtered on `ON` so zero-revenue customers remain visible with `0.00`."
		used = []string{"customers", "orders"}
		clauses = []SQLClauseNote{
			{Clause: "LEFT JOIN ... ON", Detail: "Filters order status inside `ON` so customers without paid orders are retained."},
			{Clause: "COALESCE(SUM(...), 0.00)", Detail: "Converts NULL sums to 0.00."},
		}

	default:
		// Generic generation from first custom table in user-supplied DDL
		if len(tables) > 0 {
			t := tables[0]
			cols := "*"
			if len(t.Columns) > 0 {
				maxCols := len(t.Columns)
				if maxCols > 6 {
					maxCols = 6
				}
				cols = strings.Join(t.Columns[:maxCols], ", ")
			}
			lim := 25
			if limitN > 0 {
				lim = limitN
			}
			rawSQL = fmt.Sprintf(`SELECT %s FROM %s LIMIT %d;`, cols, t.Name, lim)
			used = []string{t.Name}
			explanation = fmt.Sprintf("Generated a starter projection query from custom schema table `%s`.", t.Name)
		} else {
			rawSQL = `SELECT c.name, COUNT(o.id) AS orders, COALESCE(SUM(o.amount), 0.00) AS total_revenue FROM customers c LEFT JOIN orders o ON o.customer_id = c.id AND o.status = 'paid' GROUP BY c.id, c.name ORDER BY total_revenue DESC;`
			used = []string{"customers", "orders"}
			explanation = "Generated summary revenue query across customers and orders."
		}
	}

	formatted, _ := tools.FormatSQL(rawSQL, false, true, 2)
	return SQLGenResponse{
		SQL:         formatted,
		Dialect:     dialect,
		Mode:        "schema-engine",
		Explanation: explanation,
		TablesUsed:  used,
		Clauses:     clauses,
	}
}

func extractLimit(low string) int {
	re := regexp.MustCompile(`\b(?:top|limit|first)\s+(\d+)\b`)
	if m := re.FindStringSubmatch(low); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n <= 1000 {
			return n
		}
	}
	return 0
}

func extractYear(low string) string {
	re := regexp.MustCompile(`\b(20\d{2})\b`)
	if m := re.FindStringSubmatch(low); len(m) > 1 {
		return m[1]
	}
	return ""
}

// --- 3. Live MySQL Sandbox Execution for SQL Generator ---

type sqlRunRequest struct {
	SQL string `json:"sql"`
}

type sqlRunResponse struct {
	Columns    []string   `json:"columns"`
	Rows       [][]string `json:"rows"`
	RowCount   int        `json:"row_count"`
	DurationMs int64      `json:"duration_ms"`
	Error      string     `json:"error,omitempty"`
}

func (h *Handler) handleSQLRun(w http.ResponseWriter, r *http.Request) {
	var req sqlRunRequest
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if h.sandboxDB == nil {
		writeJSON(w, http.StatusOK, sqlRunResponse{Error: "MySQL sandbox database is unavailable"})
		return
	}

	q := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(req.SQL), ";"))
	if q == "" {
		writeJSON(w, http.StatusOK, sqlRunResponse{Error: "SQL query cannot be empty"})
		return
	}
	if strings.Contains(q, ";") {
		writeJSON(w, http.StatusOK, sqlRunResponse{Error: "Only a single read-only SELECT, WITH, or EXPLAIN statement is allowed"})
		return
	}
	upper := strings.ToUpper(q)
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") && !strings.HasPrefix(upper, "EXPLAIN") {
		writeJSON(w, http.StatusOK, sqlRunResponse{Error: "Sandbox only allows read-only SELECT, WITH, or EXPLAIN queries"})
		return
	}
	for _, kw := range []string{"INSERT ", "UPDATE ", "DELETE ", "DROP ", "ALTER ", "TRUNCATE ", "CREATE ", "GRANT ", "REVOKE ", "INTO OUTFILE"} {
		if strings.Contains(upper, kw) {
			writeJSON(w, http.StatusOK, sqlRunResponse{Error: fmt.Sprintf("Forbidden keyword %q in read-only sandbox", strings.TrimSpace(kw))})
			return
		}
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.sandboxDB.QueryContext(ctx, q)
	if err != nil {
		writeJSON(w, http.StatusOK, sqlRunResponse{Error: err.Error(), DurationMs: time.Since(start).Milliseconds()})
		return
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		writeJSON(w, http.StatusOK, sqlRunResponse{Error: err.Error()})
		return
	}

	rawVals := make([][]byte, len(cols))
	scanArgs := make([]any, len(cols))
	for i := range rawVals {
		scanArgs[i] = &rawVals[i]
	}

	outRows := make([][]string, 0)
	for rows.Next() && len(outRows) < 100 {
		if err := rows.Scan(scanArgs...); err != nil {
			writeJSON(w, http.StatusOK, sqlRunResponse{Error: err.Error()})
			return
		}
		row := make([]string, len(cols))
		for i, b := range rawVals {
			if b == nil {
				row[i] = "NULL"
			} else {
				row[i] = string(b)
			}
		}
		outRows = append(outRows, row)
	}

	writeJSON(w, http.StatusOK, sqlRunResponse{
		Columns:    cols,
		Rows:       outRows,
		RowCount:   len(outRows),
		DurationMs: time.Since(start).Milliseconds(),
	})
}

// --- Optional OpenAI-Compatible LLM Integration ---

func callLLMExplain(ctx context.Context, req explainRequest, apiKey string) (ExplainResponse, error) {
	sys := `You are a senior software engineer. Explain the user's code and respond ONLY with valid JSON matching: {"language":"...","summary":"...","complexity":"...","walkthrough":[{"lines":"...","title":"...","detail":"..."}],"symbols":[{"kind":"...","name":"...","line":1}],"pitfalls":[{"severity":"warn","message":"..."}],"suggestions":["..."]}`
	user := fmt.Sprintf("Language hint: %s\nDetail: %s\n\nCode:\n%s", req.Language, req.Detail, req.Code)
	raw, err := invokeOpenAICompatible(ctx, req.APIBase, req.Model, apiKey, sys, user)
	if err != nil {
		return ExplainResponse{}, err
	}
	var parsed ExplainResponse
	if err := json.Unmarshal([]byte(extractJSONBlock(raw)), &parsed); err != nil {
		return ExplainResponse{}, err
	}
	parsed.Mode = "llm"
	parsed.LineCount = len(strings.Split(req.Code, "\n"))
	return parsed, nil
}

func callLLMSQLGen(ctx context.Context, req sqlGenRequest, apiKey string) (SQLGenResponse, error) {
	sys := `You are a SQL expert. Convert the user's request into a query for the given schema and respond ONLY with valid JSON matching: {"sql":"...","explanation":"...","tables_used":["..."],"clauses":[{"clause":"...","detail":"..."}]}`
	user := fmt.Sprintf("Dialect: %s\nSchema:\n%s\n\nRequest: %s", req.Dialect, req.SchemaSQL, req.Prompt)
	raw, err := invokeOpenAICompatible(ctx, req.APIBase, req.Model, apiKey, sys, user)
	if err != nil {
		return SQLGenResponse{}, err
	}
	var parsed SQLGenResponse
	if err := json.Unmarshal([]byte(extractJSONBlock(raw)), &parsed); err != nil {
		return SQLGenResponse{}, err
	}
	parsed.Dialect = req.Dialect
	parsed.Mode = "llm"
	return parsed, nil
}

func invokeOpenAICompatible(ctx context.Context, base, model, apiKey, sys, user string) (string, error) {
	if strings.TrimSpace(base) == "" {
		base = "https://api.openai.com/v1"
	}
	if strings.TrimSpace(model) == "" {
		model = "gpt-4o-mini"
	}
	endpoint := strings.TrimRight(base, "/") + "/chat/completions"

	bodyMap := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": user},
		},
		"temperature": 0.2,
	}
	b, _ := json.Marshal(bodyMap)

	callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(callCtx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm status %d", resp.StatusCode)
	}
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &out); err != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("invalid llm payload")
	}
	return out.Choices[0].Message.Content, nil
}

func extractJSONBlock(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
