package security

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
)

const MaxSandboxSQLRunes = 4000

var forbiddenSQLKeywords = map[string]struct{}{
	"INSERT":             {},
	"UPDATE":             {},
	"DELETE":             {},
	"DROP":               {},
	"ALTER":              {},
	"TRUNCATE":           {},
	"CREATE":             {},
	"REPLACE":            {},
	"GRANT":              {},
	"REVOKE":             {},
	"CALL":               {},
	"SET":                {},
	"DO":                 {},
	"HANDLER":            {},
	"LOCK":               {},
	"UNLOCK":             {},
	"PREPARE":            {},
	"EXECUTE":            {},
	"DEALLOCATE":         {},
	"LOAD":               {},
	"INTO":               {},
	"OUTFILE":            {},
	"DUMPFILE":           {},
	"LOAD_FILE":          {},
	"SLEEP":              {},
	"BENCHMARK":          {},
	"GET_LOCK":           {},
	"RELEASE_LOCK":       {},
	"IS_FREE_LOCK":       {},
	"IS_USED_LOCK":       {},
	"MASTER_POS_WAIT":    {},
	"SOURCE_POS_WAIT":    {},
	"INFORMATION_SCHEMA": {},
	"PERFORMANCE_SCHEMA": {},
	"MYSQL":              {},
	"SYS":                {},
	"KILL":               {},
	"SHUTDOWN":           {},
	"FLUSH":              {},
	"PURGE":              {},
	"RESET":              {},
	"BINLOG":             {},
	"RENAME":             {},
	"ANALYZE":            {},
	"ANALYSE":            {},
	"OPTIMIZE":           {},
	"REPAIR":             {},
	"PROCEDURE":          {},
}

// ValidateReadOnlySQL enforces that a sandbox SQL query is a single read-only
// SELECT, WITH, or EXPLAIN statement free of comments, stacked statements,
// write/DDL commands, sleep/benchmark primitives, and metadata schema access.
func ValidateReadOnlySQL(raw string) error {
	_, err := SanitizeReadOnlySQL(raw)
	return err
}

// SanitizeReadOnlySQL validates raw SQL and returns the comment-stripped, single-statement
// query that callers should execute so parser differentials via SQL comments cannot occur.
// Any schema names provided in forbiddenSchemas are also rejected case-insensitively.
func SanitizeReadOnlySQL(raw string, forbiddenSchemas ...string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("SQL query cannot be empty")
	}
	if utf8.RuneCountInString(trimmed) > MaxSandboxSQLRunes {
		return "", fmt.Errorf("SQL query must be %d characters or fewer", MaxSandboxSQLRunes)
	}

	stripped, err := stripSQLCommentsAndCheckSemis(trimmed)
	if err != nil {
		return "", err
	}

	words := extractSQLIdentifiersOutsideQuotes(stripped)
	if len(words) == 0 {
		return "", errors.New("SQL query cannot be empty")
	}

	first := strings.ToUpper(words[0])
	if first != "SELECT" && first != "WITH" && first != "EXPLAIN" {
		return "", errors.New("sandbox only allows read-only SELECT, WITH, or EXPLAIN queries")
	}

	blockedSchemas := make(map[string]struct{}, len(forbiddenSchemas))
	for _, s := range forbiddenSchemas {
		if u := strings.ToUpper(strings.TrimSpace(s)); u != "" {
			blockedSchemas[u] = struct{}{}
		}
	}

	for _, w := range words {
		uw := strings.ToUpper(w)
		if _, bad := forbiddenSQLKeywords[uw]; bad {
			return "", fmt.Errorf("forbidden keyword %q in read-only SQL sandbox", uw)
		}
		if _, badSchema := blockedSchemas[uw]; badSchema {
			return "", fmt.Errorf("forbidden schema reference %q in read-only SQL sandbox", w)
		}
	}

	return stripped, nil
}

// SanitizeSQLError converts internal MySQL/driver errors into safe sandbox error messages.
func SanitizeSQLError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "SQL execution timed out (5s limit)"
	}
	var myErr *mysql.MySQLError
	if errors.As(err, &myErr) {
		switch myErr.Number {
		case 1044, 1045, 1049, 1142, 1143, 1227, 1290, 1792:
			log.Printf("sql sandbox permission error (code %d): %v", myErr.Number, err)
			return "SQL query rejected by sandbox permissions"
		default:
			return myErr.Message
		}
	}
	log.Printf("sql sandbox execution error: %v", err)
	return "SQL execution failed in sandbox"
}

// stripSQLCommentsAndCheckSemis removes SQL comments outside quoted literals/identifiers,
// rejects MySQL executable/hint comments, unclosed block comments, and multiple statements.
func stripSQLCommentsAndCheckSemis(s string) (string, error) {
	var out strings.Builder
	out.Grow(len(s))

	var quote byte
	semiCount := 0
	lastNonSpacePos := -1

	i := 0
	for i < len(s) {
		ch := s[i]

		if quote != 0 {
			out.WriteByte(ch)
			if ch == '\\' && i+1 < len(s) && quote != '`' {
				i++
				out.WriteByte(s[i])
			} else if ch == quote {
				if i+1 < len(s) && s[i+1] == quote {
					i++
					out.WriteByte(s[i])
				} else {
					quote = 0
				}
			}
			lastNonSpacePos = out.Len() - 1
			i++
			continue
		}

		if ch == '\'' || ch == '"' || ch == '`' {
			quote = ch
			out.WriteByte(ch)
			lastNonSpacePos = out.Len() - 1
			i++
			continue
		}

		// Line comment: -- or #
		if (ch == '-' && i+1 < len(s) && s[i+1] == '-') || ch == '#' {
			out.WriteByte(' ')
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		}

		// Block comment: /* ... */ (reject MySQL executable /*! or optimizer /*+ comments)
		if ch == '/' && i+1 < len(s) && s[i+1] == '*' {
			if i+2 < len(s) && (s[i+2] == '!' || s[i+2] == '+') {
				return "", errors.New("executable or optimizer hint SQL comments are not allowed in the sandbox")
			}
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				return "", errors.New("unclosed SQL block comment")
			}
			out.WriteByte(' ')
			i = i + 2 + end + 2
			continue
		}

		if ch == ';' {
			semiCount++
			if semiCount > 1 {
				return "", errors.New("only a single SELECT/WITH query is allowed in the sandbox")
			}
			out.WriteByte(';')
			i++
			continue
		}

		out.WriteByte(ch)
		if !unicode.IsSpace(rune(ch)) {
			if semiCount > 0 {
				return "", errors.New("only a single SELECT/WITH query is allowed in the sandbox")
			}
			lastNonSpacePos = out.Len() - 1
		}
		i++
	}

	if quote != 0 {
		return "", errors.New("unclosed quoted literal in SQL query")
	}

	res := out.String()
	if semiCount == 1 {
		_ = lastNonSpacePos
		res = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(res), ";"))
	}
	return strings.TrimSpace(res), nil
}

// extractSQLIdentifiersOutsideQuotes collects alphanumeric/underscore tokens outside single/double quotes.
// Backtick-quoted identifiers are included so schema names like `mysql`.`user` are still inspected.
func extractSQLIdentifiersOutsideQuotes(s string) []string {
	var words []string
	var cur strings.Builder
	var quote byte

	flush := func() {
		if cur.Len() > 0 {
			words = append(words, cur.String())
			cur.Reset()
		}
	}

	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == quote {
				if i+1 < len(s) && s[i+1] == quote {
					i++
					continue
				}
				quote = 0
			}
			continue
		}

		if ch == '\'' || ch == '"' {
			flush()
			quote = ch
			continue
		}

		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' {
			cur.WriteByte(ch)
		} else {
			flush()
		}
	}
	flush()
	return words
}
