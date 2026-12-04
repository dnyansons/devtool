package security

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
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
	"OPTIMIZE":           {},
	"REPAIR":             {},
}

// ValidateReadOnlySQL enforces that a sandbox SQL query is a single read-only
// SELECT, WITH, or EXPLAIN statement free of comments, stacked statements,
// write/DDL commands, sleep/benchmark primitives, and metadata schema access.
func ValidateReadOnlySQL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("SQL query cannot be empty")
	}
	if utf8.RuneCountInString(trimmed) > MaxSandboxSQLRunes {
		return fmt.Errorf("SQL query must be %d characters or fewer", MaxSandboxSQLRunes)
	}

	stripped, err := stripSQLCommentsAndCheckSemis(trimmed)
	if err != nil {
		return err
	}

	words := extractSQLIdentifiersOutsideQuotes(stripped)
	if len(words) == 0 {
		return errors.New("SQL query cannot be empty")
	}

	first := strings.ToUpper(words[0])
	if first != "SELECT" && first != "WITH" && first != "EXPLAIN" {
		return errors.New("sandbox only allows read-only SELECT, WITH, or EXPLAIN queries")
	}

	for _, w := range words {
		uw := strings.ToUpper(w)
		if _, bad := forbiddenSQLKeywords[uw]; bad {
			return fmt.Errorf("forbidden keyword %q in read-only SQL sandbox", uw)
		}
	}

	return nil
}

// stripSQLCommentsAndCheckSemis removes SQL comments outside quoted literals/identifiers,
// rejects unclosed block comments, and rejects multiple semicolon-separated statements.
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

		// Block comment: /* ... */
		if ch == '/' && i+1 < len(s) && s[i+1] == '*' {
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
