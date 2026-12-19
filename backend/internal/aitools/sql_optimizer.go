package aitools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"

	"Dnyansons/internal/security"
	"Dnyansons/internal/tools"
)

type sqlOptimizeRequest struct {
	SQL       string `json:"sql"`
	SchemaSQL string `json:"schema_sql"`
	Dialect   string `json:"dialect"` // mysql | postgresql
	APIKey    string `json:"api_key,omitempty"`
	APIBase   string `json:"api_base,omitempty"`
	Model     string `json:"model,omitempty"`
}

type SQLIssue struct {
	Severity   string `json:"severity"` // high | medium | info
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

type IndexRecommendation struct {
	Table   string   `json:"table"`
	DDL     string   `json:"ddl"`
	Columns []string `json:"columns"`
	Reason  string   `json:"reason"`
}

type SQLOptimizeResponse struct {
	Score              int                   `json:"score"`
	Dialect            string                `json:"dialect"`
	Mode               string                `json:"mode"`
	OriginalFormatted  string                `json:"original_formatted"`
	OptimizedSQL       string                `json:"optimized_sql"`
	Summary            string                `json:"summary"`
	Issues             []SQLIssue            `json:"issues"`
	RecommendedIndexes []IndexRecommendation `json:"recommended_indexes"`
	Notes              []string              `json:"notes"`
}

func (h *Handler) handleSQLOptimizer(w http.ResponseWriter, r *http.Request) {
	var req sqlOptimizeRequest
	if code, msg := security.DecodeJSONBody(w, r, 1<<20, &req); code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}
	if strings.TrimSpace(req.SQL) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sql query cannot be empty"})
		return
	}
	if strings.TrimSpace(req.SchemaSQL) == "" {
		req.SchemaSQL = DefaultSandboxSchemaDDL
	}
	if strings.TrimSpace(req.Dialect) == "" {
		req.Dialect = "mysql"
	}

	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	}
	if apiKey != "" {
		if resp, err := callLLMSQLOptimizer(r.Context(), req, apiKey); err == nil {
			writeJSON(w, http.StatusOK, resp)
			return
		}
	}

	writeJSON(w, http.StatusOK, AnalyzeAndOptimizeSQL(req.SQL, req.SchemaSQL, req.Dialect))
}

var (
	reYearPred     = regexp.MustCompile(`(?i)\bYEAR\s*\(\s*([a-zA-Z0-9_.]+)\s*\)\s*=\s*(\d{4})\b`)
	reDateFuncPred = regexp.MustCompile(`(?i)\bDATE\s*\(\s*([a-zA-Z0-9_.]+)\s*\)\s*=\s*'(\d{4}-\d{2}-\d{2})'`)
	reCaseFuncPred = regexp.MustCompile(`(?i)\b(LOWER|UPPER)\s*\(\s*([a-zA-Z0-9_.]+)\s*\)\s*=`)
	reLikeLeadWild = regexp.MustCompile(`(?i)\bLIKE\s+'%[^']*'`)
	reOffsetClause = regexp.MustCompile(`(?i)\bOFFSET\s+(\d+)\b`)
	reSelectStar   = regexp.MustCompile(`(?is)^\s*SELECT\s+\*\s+FROM\b`)
	reOrderRand    = regexp.MustCompile(`(?i)\bORDER\s+BY\s+RAND\s*\(\s*\)`)
	reNotInSub     = regexp.MustCompile(`(?is)\b([a-zA-Z0-9_.]+)\s+NOT\s+IN\s*\(\s*SELECT\s+([a-zA-Z0-9_.]+)\s+FROM\s+([a-zA-Z0-9_]+)(?:\s+(?:AS\s+)?([a-zA-Z0-9_]+))?(?:\s+WHERE\s+([^)]+))?\s*\)`)
	reWhereOr      = regexp.MustCompile(`(?is)\bWHERE\b.*?\bOR\b`)
	reFromJoinTbl  = regexp.MustCompile(`(?i)\b(?:FROM|JOIN)\s+([a-zA-Z0-9_]+)(?:\s+(?:AS\s+)?([a-zA-Z0-9_]+))?`)
	reEqPred       = regexp.MustCompile(`(?i)\b(?:([a-zA-Z0-9_]+)\.)?([a-zA-Z0-9_]+)\s*(?:=|IN\s*\()`)
	reRangePred    = regexp.MustCompile(`(?i)\b(?:([a-zA-Z0-9_]+)\.)?([a-zA-Z0-9_]+)\s*(?:>=|<=|<>|!=|>|<|BETWEEN\b)`)
	reOrderByCols  = regexp.MustCompile(`(?is)\bORDER\s+BY\s+([a-zA-Z0-9_.,\s]+?)(?:\bLIMIT\b|\bOFFSET\b|;|$)`)
	reGroupByCols  = regexp.MustCompile(`(?is)\bGROUP\s+BY\s+([a-zA-Z0-9_.,\s]+?)(?:\bHAVING\b|\bORDER\b|\bLIMIT\b|;|$)`)
)

// AnalyzeAndOptimizeSQL inspects a SQL query against parsed DDL tables, identifies anti-patterns,
// rewrites non-sargable/NULL-unsafe constructs, and recommends leftmost-prefix composite indexes.
func AnalyzeAndOptimizeSQL(rawSQL, schemaSQL, dialect string) SQLOptimizeResponse {
	if strings.TrimSpace(dialect) == "" {
		dialect = "mysql"
	}
	trimmed := strings.TrimSpace(rawSQL)
	if !strings.HasSuffix(trimmed, ";") {
		trimmed += ";"
	}
	origFmt := formatSQLOrRaw(trimmed)

	tables := parseDDLSchema(schemaSQL)
	tableMap := make(map[string]parsedTable, len(tables))
	for _, t := range tables {
		tableMap[t.Name] = t
	}
	pks := parsePrimaryKeys(schemaSQL)

	rewritten := trimmed
	score := 100
	var issues []SQLIssue
	var notes []string

	// Extract referenced tables and aliases
	aliasToTable := make(map[string]string)
	var orderedTables []string
	sqlKeywords := map[string]bool{
		"WHERE": true, "JOIN": true, "LEFT": true, "RIGHT": true, "INNER": true,
		"OUTER": true, "ON": true, "GROUP": true, "ORDER": true, "LIMIT": true, "SET": true,
	}
	for _, m := range reFromJoinTbl.FindAllStringSubmatch(trimmed, -1) {
		tbl := strings.ToLower(m[1])
		if tbl == "" {
			continue
		}
		if _, exists := aliasToTable[tbl]; !exists {
			aliasToTable[tbl] = tbl
			orderedTables = append(orderedTables, tbl)
		}
		if len(m) > 2 && m[2] != "" && !sqlKeywords[strings.ToUpper(m[2])] {
			aliasToTable[strings.ToLower(m[2])] = tbl
		}
	}

	// 1. Non-sargable YEAR(col) = YYYY
	if reYearPred.MatchString(rewritten) {
		score -= 18
		rewritten = reYearPred.ReplaceAllStringFunc(rewritten, func(expr string) string {
			sub := reYearPred.FindStringSubmatch(expr)
			if len(sub) < 3 {
				return expr
			}
			col := sub[1]
			yr, err := strconv.Atoi(sub[2])
			if err != nil {
				return expr
			}
			return fmt.Sprintf("%s >= '%04d-01-01' AND %s < '%04d-01-01'", col, yr, col, yr+1)
		})
		issues = append(issues, SQLIssue{
			Severity:   "high",
			Title:      "Non-sargable YEAR() predicate bypasses index range scans",
			Detail:     "Calling YEAR(column) forces the engine to evaluate the function on every row, disabling B-Tree range lookups.",
			Suggestion: "Rewrote to an explicit half-open date range (`col >= 'YYYY-01-01' AND col < 'YYYY+1-01-01'`).",
		})
	}

	// 2. Non-sargable DATE(col) = 'YYYY-MM-DD'
	if reDateFuncPred.MatchString(rewritten) {
		score -= 16
		rewritten = reDateFuncPred.ReplaceAllStringFunc(rewritten, func(expr string) string {
			sub := reDateFuncPred.FindStringSubmatch(expr)
			if len(sub) < 3 {
				return expr
			}
			col := sub[1]
			dateStr := sub[2]
			nextDay := addOneDay(dateStr)
			return fmt.Sprintf("%s >= '%s 00:00:00' AND %s < '%s 00:00:00'", col, dateStr, col, nextDay)
		})
		issues = append(issues, SQLIssue{
			Severity:   "high",
			Title:      "Non-sargable DATE() filter prevents index usage",
			Detail:     "Wrapping DATETIME/TIMESTAMP columns in DATE(col) triggers full table/index scans.",
			Suggestion: "Rewrote to explicit day bounds (`>= YYYY-MM-DD 00:00:00 AND < next_day 00:00:00`).",
		})
	}

	// 3. LOWER()/UPPER() filter
	if m := reCaseFuncPred.FindStringSubmatch(rewritten); len(m) >= 3 {
		score -= 12
		issues = append(issues, SQLIssue{
			Severity:   "medium",
			Title:      fmt.Sprintf("Function %s(%s) disables standard B-Tree equality lookup", strings.ToUpper(m[1]), m[2]),
			Detail:     "Case-folding functions on indexed columns block index seeks unless a functional or generated column index exists.",
			Suggestion: "In MySQL 8+, use a case-insensitive collation (`utf8mb4_0900_ai_ci`) or index a `GENERATED ALWAYS ... VIRTUAL` column.",
		})
	}

	// 4. NOT IN (SELECT ...) NULL trap
	if sub := reNotInSub.FindStringSubmatch(rewritten); len(sub) >= 4 {
		score -= 20
		outerCol := sub[1]
		if !strings.Contains(outerCol, ".") && len(orderedTables) > 0 {
			outerPrefix := orderedTables[0]
			for alias, tbl := range aliasToTable {
				if tbl == orderedTables[0] && alias != tbl {
					outerPrefix = alias
					break
				}
			}
			outerCol = outerPrefix + "." + outerCol
		}
		innerCol := sub[2]
		innerTbl := sub[3]
		innerAlias := sub[4]
		if innerAlias == "" {
			innerAlias = strings.ToLower(innerTbl[:1])
			if len(orderedTables) > 0 && strings.EqualFold(innerAlias, orderedTables[0][:1]) {
				innerAlias = "sub_" + innerTbl
			}
		}
		innerWhere := strings.TrimSpace(sub[5])
		joinCol := innerAlias + "." + stripQual(innerCol)
		corrCond := fmt.Sprintf("%s = %s", joinCol, outerCol)
		if innerWhere != "" {
			corrCond += " AND " + innerWhere
		}
		replacement := fmt.Sprintf("NOT EXISTS (SELECT 1 FROM %s %s WHERE %s)", innerTbl, innerAlias, corrCond)
		rewritten = reNotInSub.ReplaceAllString(rewritten, replacement)
		issues = append(issues, SQLIssue{
			Severity:   "high",
			Title:      "NOT IN (subquery) breaks when any subquery row is NULL",
			Detail:     "Under SQL three-valued logic, if the subquery yields a single NULL, `col NOT IN (...)` evaluates to UNKNOWN and drops every row.",
			Suggestion: "Rewrote to `NOT EXISTS (SELECT 1 FROM ...)` which handles NULL safely and short-circuits on first match.",
		})
	}

	// 5. Leading wildcard LIKE '%...'
	if reLikeLeadWild.MatchString(rewritten) {
		score -= 16
		issues = append(issues, SQLIssue{
			Severity:   "high",
			Title:      "Leading wildcard LIKE '%...' prevents B-Tree prefix seeks",
			Detail:     "A leading `%` forces a full scan of every row/index leaf.",
			Suggestion: "Switch to prefix matching (`LIKE 'prefix%'`) or add a `FULLTEXT INDEX` (`MATCH(...) AGAINST(...)`).",
		})
		notes = append(notes, "Replace `LIKE '%keyword%'` with `FULLTEXT` search or an inverted search token table for high-volume tables.")
	}

	// 6. Deep OFFSET pagination
	if m := reOffsetClause.FindStringSubmatch(rewritten); len(m) >= 2 {
		offsetN, _ := strconv.Atoi(m[1])
		sev := "info"
		if offsetN >= 100 {
			sev = "high"
			score -= 15
		} else if offsetN > 0 {
			sev = "medium"
			score -= 8
		}
		issues = append(issues, SQLIssue{
			Severity:   sev,
			Title:      fmt.Sprintf("OFFSET %d scans and discards prior rows", offsetN),
			Detail:     "Large OFFSET values scale linearly (`O(offset + limit)`), slowing down deep pages and holding buffer pool pages.",
			Suggestion: "Use keyset/cursor pagination (`WHERE id < :last_seen_id ORDER BY id DESC LIMIT K`) or a Deferred Join on the PK.",
		})
		notes = append(notes, "Keyset pattern: `WHERE id < :last_seen_id ORDER BY id DESC LIMIT N` stays O(log N) regardless of page depth.")
	}

	// 7. ORDER BY RAND()
	if reOrderRand.MatchString(rewritten) {
		score -= 22
		issues = append(issues, SQLIssue{
			Severity:   "high",
			Title:      "ORDER BY RAND() assigns random weights and sorts the entire table",
			Detail:     "Forces full table scan + filesort (`Using temporary; Using filesort`).",
			Suggestion: "Sample random primary keys in application code (`WHERE id >= FLOOR(RAND() * MAX_ID) LIMIT 1`) or cache shuffled IDs.",
		})
	}

	// 8. OR across WHERE conditions
	if reWhereOr.MatchString(rewritten) {
		score -= 10
		issues = append(issues, SQLIssue{
			Severity:   "medium",
			Title:      "WHERE ... OR ... across columns can block single composite index use",
			Detail:     "Unless MySQL chooses `index_merge` on separate single-column indexes, OR predicates often degrade to full scans.",
			Suggestion: "Consider splitting unrelated predicates into two indexed queries combined with `UNION ALL` (or `UNION`).",
		})
	}

	// 9. SELECT * expansion when single known table schema is provided
	if reSelectStar.MatchString(rewritten) {
		score -= 10
		expanded := false
		if len(orderedTables) == 1 {
			if tbl, ok := tableMap[orderedTables[0]]; ok && len(tbl.Columns) > 0 {
				cols := strings.Join(tbl.Columns, ", ")
				rewritten = reSelectStar.ReplaceAllString(rewritten, "SELECT "+cols+" FROM")
				expanded = true
			}
		}
		detail := "Returning all columns increases row-read I/O, prevents `Using index` covering scans, and breaks consumers if columns change."
		sug := "Project only the columns your endpoint/UI actually renders."
		if expanded {
			sug = fmt.Sprintf("Expanded `SELECT *` using schema columns for `%s`—trim unused columns to unlock a smaller covering index.", orderedTables[0])
		}
		issues = append(issues, SQLIssue{
			Severity:   "medium",
			Title:      "Avoid SELECT * in production queries",
			Detail:     detail,
			Suggestion: sug,
		})
	}

	// 10. Unindexed write hazard
	upperStart := strings.ToUpper(strings.TrimSpace(rewritten))
	if (strings.HasPrefix(upperStart, "UPDATE ") || strings.HasPrefix(upperStart, "DELETE ")) &&
		!strings.Contains(upperStart, " WHERE ") {
		score -= 30
		issues = append(issues, SQLIssue{
			Severity:   "high",
			Title:      "Unfiltered UPDATE/DELETE lacks a WHERE clause",
			Detail:     "Modifies every row in the table and acquires full-table InnoDB locks.",
			Suggestion: "Add an indexed `WHERE` filter (and chunk large batch deletes with `ORDER BY id LIMIT 5000`).",
		})
	}

	optFmt := formatSQLOrRaw(rewritten)

	indexes := buildIndexRecommendations(rewritten, orderedTables, aliasToTable, tableMap, pks)
	if len(indexes) > 0 && len(issues) == 0 {
		notes = append(notes, "Query predicates are clean and sargable; ensure the recommended composite index exists in InnoDB.")
	}

	if score < 25 {
		score = 25
	}

	if len(issues) == 0 {
		issues = append(issues, SQLIssue{
			Severity:   "info",
			Title:      "Clean, sargable query structure detected",
			Detail:     "No major anti-patterns (`YEAR(col)`, leading `%` wildcards, `NOT IN` NULL traps, or `SELECT *`) were found.",
			Suggestion: "Run EXPLAIN in the live MySQL sandbox below to confirm index usage and `Extra: Using index`.",
		})
	}

	summary := fmt.Sprintf("Query health score %d/100 with %d finding(s) and %d index recommendation(s).", score, len(issues), len(indexes))
	if len(issues) == 1 && issues[0].Severity == "info" {
		summary = fmt.Sprintf("Query health score %d/100—predicates look clean; %d index recommendation(s) generated.", score, len(indexes))
	}

	return SQLOptimizeResponse{
		Score:              score,
		Dialect:            dialect,
		Mode:               "local-analyzer",
		OriginalFormatted:  origFmt,
		OptimizedSQL:       optFmt,
		Summary:            summary,
		Issues:             issues,
		RecommendedIndexes: indexes,
		Notes:              notes,
	}
}

func buildIndexRecommendations(
	query string,
	orderedTables []string,
	aliasToTable map[string]string,
	tableMap map[string]parsedTable,
	pks map[string]string,
) []IndexRecommendation {
	if len(orderedTables) == 0 {
		return nil
	}

	whereSlice := extractWhereSection(query)
	eqByTbl := make(map[string][]string)
	rangeByTbl := make(map[string][]string)
	sortByTbl := make(map[string][]string)

	defaultTbl := orderedTables[0]

	addUnique := func(m map[string][]string, tbl, col string) {
		if tbl == "" || col == "" {
			return
		}
		if tMeta, ok := tableMap[tbl]; ok && len(tMeta.Columns) > 0 && !containsStr(tMeta.Columns, col) {
			return
		}
		if !containsStr(m[tbl], col) {
			m[tbl] = append(m[tbl], col)
		}
	}

	resolveTbl := func(qual string) string {
		if qual != "" {
			if mapped, ok := aliasToTable[strings.ToLower(qual)]; ok {
				return mapped
			}
			return strings.ToLower(qual)
		}
		if len(orderedTables) == 1 {
			return defaultTbl
		}
		// Match unambiguously against tableMap
		return defaultTbl
	}

	for _, m := range reEqPred.FindAllStringSubmatch(whereSlice, -1) {
		col := strings.ToLower(m[2])
		tbl := resolveColTable(strings.ToLower(m[1]), col, orderedTables, aliasToTable, tableMap, defaultTbl)
		addUnique(eqByTbl, tbl, col)
	}
	for _, m := range reRangePred.FindAllStringSubmatch(whereSlice, -1) {
		col := strings.ToLower(m[2])
		tbl := resolveColTable(strings.ToLower(m[1]), col, orderedTables, aliasToTable, tableMap, defaultTbl)
		addUnique(rangeByTbl, tbl, col)
	}
	if ob := reOrderByCols.FindStringSubmatch(query); len(ob) >= 2 {
		for _, part := range strings.Split(ob[1], ",") {
			fields := strings.Fields(strings.TrimSpace(part))
			if len(fields) == 0 {
				continue
			}
			qual, col := splitQual(strings.ToLower(fields[0]))
			if strings.EqualFold(col, "rand()") {
				continue
			}
			tbl := resolveColTable(qual, col, orderedTables, aliasToTable, tableMap, resolveTbl(qual))
			addUnique(sortByTbl, tbl, col)
		}
	}
	if gb := reGroupByCols.FindStringSubmatch(query); len(gb) >= 2 {
		for _, part := range strings.Split(gb[1], ",") {
			fields := strings.Fields(strings.TrimSpace(part))
			if len(fields) == 0 {
				continue
			}
			qual, col := splitQual(strings.ToLower(fields[0]))
			tbl := resolveColTable(qual, col, orderedTables, aliasToTable, tableMap, resolveTbl(qual))
			addUnique(eqByTbl, tbl, col)
		}
	}

	var recs []IndexRecommendation
	for _, tbl := range orderedTables {
		var cols []string
		for _, c := range eqByTbl[tbl] {
			if !containsStr(cols, c) {
				cols = append(cols, c)
			}
		}
		for _, c := range rangeByTbl[tbl] {
			if !containsStr(cols, c) {
				cols = append(cols, c)
			}
		}
		for _, c := range sortByTbl[tbl] {
			if !containsStr(cols, c) {
				cols = append(cols, c)
			}
		}
		if len(cols) == 0 {
			continue
		}
		pkCol := pks[tbl]
		if len(cols) == 1 && pkCol != "" && cols[0] == pkCol {
			continue // Already satisfied by PRIMARY KEY lookup
		}
		if len(cols) > 4 {
			cols = cols[:4]
		}

		idxName := fmt.Sprintf("idx_%s_%s", tbl, strings.Join(cols, "_"))
		if len(idxName) > 60 {
			idxName = idxName[:60]
		}
		ddl := fmt.Sprintf("CREATE INDEX %s ON %s (%s);", idxName, tbl, strings.Join(cols, ", "))
		reason := fmt.Sprintf(
			"Orders columns following Leftmost Prefix: equality filters (%s) before range/sort predicates (%s).",
			orNone(eqByTbl[tbl]),
			orNone(append(append([]string{}, rangeByTbl[tbl]...), sortByTbl[tbl]...)),
		)
		recs = append(recs, IndexRecommendation{
			Table:   tbl,
			DDL:     ddl,
			Columns: cols,
			Reason:  reason,
		})
	}
	return recs
}

func parsePrimaryKeys(ddl string) map[string]string {
	out := make(map[string]string)
	reTable := regexp.MustCompile(`(?is)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?[` + "`" + `"]?(\w+)[` + "`" + `"]?\s*\((.*?)\)\s*;`)
	for _, m := range reTable.FindAllStringSubmatch(ddl, -1) {
		tbl := strings.ToLower(m[1])
		for _, line := range strings.Split(m[2], ",") {
			up := strings.ToUpper(line)
			if strings.Contains(up, "PRIMARY KEY") {
				fields := strings.Fields(strings.TrimSpace(line))
				if len(fields) > 0 && strings.ToUpper(fields[0]) != "PRIMARY" {
					out[tbl] = strings.ToLower(strings.Trim(fields[0], "`\""))
				}
			}
		}
	}
	return out
}

func extractWhereSection(query string) string {
	low := strings.ToLower(query)
	idx := strings.Index(low, " where ")
	if idx == -1 {
		return ""
	}
	rest := query[idx+7:]
	for _, stop := range []string{" group by ", " order by ", " limit ", ";"} {
		if pos := strings.Index(strings.ToLower(rest), stop); pos != -1 {
			rest = rest[:pos]
		}
	}
	return rest
}

func resolveColTable(qual, col string, ordered []string, aliasToTable map[string]string, tableMap map[string]parsedTable, fallback string) string {
	if qual != "" {
		if mapped, ok := aliasToTable[qual]; ok {
			return mapped
		}
		return qual
	}
	for _, tbl := range ordered {
		if tMeta, ok := tableMap[tbl]; ok && containsStr(tMeta.Columns, col) {
			return tbl
		}
	}
	return fallback
}

func splitQual(s string) (string, string) {
	if idx := strings.LastIndex(s, "."); idx != -1 {
		return s[:idx], s[idx+1:]
	}
	return "", s
}

func stripQual(s string) string {
	_, col := splitQual(s)
	return col
}

func containsStr(slice []string, target string) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

func orNone(vals []string) string {
	if len(vals) == 0 {
		return "none"
	}
	var uniq []string
	for _, v := range vals {
		if !containsStr(uniq, v) {
			uniq = append(uniq, v)
		}
	}
	return strings.Join(uniq, ", ")
}

func addOneDay(ymd string) string {
	parts := strings.Split(ymd, "-")
	if len(parts) != 3 {
		return ymd
	}
	y, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	d, _ := strconv.Atoi(parts[2])
	// Simple safe month/day wrap using stdlib-free check? Keep standard calendar increment with days in month
	days := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if (y%4 == 0 && y%100 != 0) || y%400 == 0 {
		days[2] = 29
	}
	if m >= 1 && m <= 12 {
		d++
		if d > days[m] {
			d = 1
			m++
			if m > 12 {
				m = 1
				y++
			}
		}
	}
	return fmt.Sprintf("%04d-%02d-%02d", y, m, d)
}

func callLLMSQLOptimizer(ctx context.Context, req sqlOptimizeRequest, apiKey string) (SQLOptimizeResponse, error) {
	sys := `You are a senior MySQL/PostgreSQL performance engineer. Inspect the user query and schema DDL, rewrite non-sargable/slow patterns cleanly, and recommend composite indexes. Respond ONLY with valid JSON matching: {"score":85,"summary":"...","optimized_sql":"...","issues":[{"severity":"high","title":"...","detail":"...","suggestion":"..."}],"recommended_indexes":[{"table":"orders","ddl":"CREATE INDEX ...","columns":["..."],"reason":"..."}],"notes":["..."]}`
	user := fmt.Sprintf("Dialect: %s\nSchema DDL:\n%s\n\nQuery:\n%s", req.Dialect, req.SchemaSQL, req.SQL)
	raw, err := invokeOpenAICompatible(ctx, req.APIBase, req.Model, apiKey, sys, user)
	if err != nil {
		return SQLOptimizeResponse{}, err
	}
	var parsed SQLOptimizeResponse
	if err := json.Unmarshal([]byte(extractJSONBlock(raw)), &parsed); err != nil {
		return SQLOptimizeResponse{}, err
	}
	parsed.Dialect = req.Dialect
	parsed.Mode = "llm"
	parsed.OriginalFormatted = formatSQLOrRaw(req.SQL)
	if parsed.OptimizedSQL != "" {
		parsed.OptimizedSQL = formatSQLOrRaw(parsed.OptimizedSQL)
	}
	return parsed, nil
}

func formatSQLOrRaw(raw string) string {
	formatted, _ := tools.FormatSQL(raw, false, true, 2)
	if strings.TrimSpace(formatted) == "" {
		return raw
	}
	return formatted
}
