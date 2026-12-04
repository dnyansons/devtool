package tools

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"Dnyansons/internal/models"
)

// Handler exposes HTTP endpoints for the 7 developer tools and saved tool snippets.
type Handler struct {
	db *sql.DB
}

// NewHandler creates a tools HTTP handler backed by MySQL for snippet storage.
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// RegisterRoutes mounts all developer tool endpoints on the given ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tools/json", h.handleJSON)
	mux.HandleFunc("POST /api/tools/base64", h.handleBase64)
	mux.HandleFunc("POST /api/tools/jwt", h.handleJWT)
	mux.HandleFunc("POST /api/tools/sql", h.handleSQL)
	mux.HandleFunc("POST /api/tools/url", h.handleURL)
	mux.HandleFunc("POST /api/tools/cron", h.handleCron)
	mux.HandleFunc("POST /api/tools/regex", h.handleRegex)

	mux.HandleFunc("GET /api/snippets", h.listSnippets)
	mux.HandleFunc("POST /api/snippets", h.createSnippet)
	mux.HandleFunc("DELETE /api/snippets/{id}", h.deleteSnippet)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeInternalError(w http.ResponseWriter, contextMsg string, err error) {
	log.Printf("tools handler error (%s): %v", contextMsg, err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 2<<20))
	return dec.Decode(dst)
}

// --- 1. JSON Formatter & Validator ---

type jsonRequest struct {
	Input    string `json:"input"`
	Mode     string `json:"mode"`   // format | minify | validate
	Indent   string `json:"indent"` // 2 | 4 | tab
	SortKeys bool   `json:"sort_keys"`
}

type jsonStats struct {
	Valid    bool   `json:"valid"`
	RootType string `json:"root_type,omitempty"`
	Keys     int    `json:"keys"`
	MaxDepth int    `json:"max_depth"`
	Bytes    int    `json:"bytes"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
}

type jsonResponse struct {
	Valid  bool      `json:"valid"`
	Output string    `json:"output"`
	Error  string    `json:"error,omitempty"`
	Stats  jsonStats `json:"stats"`
}

func (h *Handler) handleJSON(w http.ResponseWriter, r *http.Request) {
	var req jsonRequest
	if err := decodeBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	res := ProcessJSON(req)
	writeJSON(w, http.StatusOK, res)
}

// ProcessJSON validates, formats, minifies, and optionally sorts keys in JSON input.
func ProcessJSON(req jsonRequest) jsonResponse {
	raw := strings.TrimSpace(req.Input)
	if raw == "" {
		return jsonResponse{Valid: false, Error: "Input is empty", Stats: jsonStats{Valid: false}}
	}

	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		line, col := computeOffsetLineCol(raw, err)
		return jsonResponse{
			Valid: false,
			Error: err.Error(),
			Stats: jsonStats{
				Valid:  false,
				Bytes:  len(raw),
				Line:   line,
				Column: col,
			},
		}
	}

	keys, depth := inspectJSONValue(parsed, 1)
	rootType := detectJSONType(parsed)

	var outBytes []byte
	var err error
	if req.Mode == "minify" {
		if req.SortKeys {
			outBytes, err = marshalSorted(parsed, "")
		} else {
			var buf bytes.Buffer
			err = json.Compact(&buf, []byte(raw))
			outBytes = buf.Bytes()
		}
	} else {
		indentStr := "  "
		switch req.Indent {
		case "4":
			indentStr = "    "
		case "tab":
			indentStr = "\t"
		}
		if req.SortKeys {
			outBytes, err = marshalSorted(parsed, indentStr)
		} else {
			var buf bytes.Buffer
			err = json.Indent(&buf, []byte(raw), "", indentStr)
			outBytes = buf.Bytes()
		}
	}

	if err != nil {
		return jsonResponse{Valid: false, Error: err.Error()}
	}

	out := string(outBytes)
	return jsonResponse{
		Valid:  true,
		Output: out,
		Stats: jsonStats{
			Valid:    true,
			RootType: rootType,
			Keys:     keys,
			MaxDepth: depth,
			Bytes:    len(out),
		},
	}
}

func computeOffsetLineCol(src string, err error) (int, int) {
	var synErr *json.SyntaxError
	if !errors.As(err, &synErr) {
		return 1, 1
	}
	offset := int(synErr.Offset)
	if offset > len(src) {
		offset = len(src)
	}
	line, col := 1, 1
	for i := 0; i < offset; i++ {
		if src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

func detectJSONType(v any) string {
	switch v.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

func inspectJSONValue(v any, depth int) (int, int) {
	switch val := v.(type) {
	case map[string]any:
		keys := len(val)
		maxD := depth
		for _, child := range val {
			ck, cd := inspectJSONValue(child, depth+1)
			keys += ck
			if cd > maxD {
				maxD = cd
			}
		}
		return keys, maxD
	case []any:
		keys := 0
		maxD := depth
		for _, child := range val {
			ck, cd := inspectJSONValue(child, depth+1)
			keys += ck
			if cd > maxD {
				maxD = cd
			}
		}
		return keys, maxD
	default:
		return 0, depth
	}
}

func marshalSorted(v any, indent string) ([]byte, error) {
	if indent == "" {
		return json.Marshal(v)
	}
	return json.MarshalIndent(v, "", indent)
}

// --- 2. Base64 Encoder / Decoder ---

type base64Request struct {
	Input   string `json:"input"`
	Mode    string `json:"mode"` // encode | decode
	URLSafe bool   `json:"url_safe"`
	NoPad   bool   `json:"no_pad"`
}

type base64Response struct {
	Output string `json:"output"`
	Hex    string `json:"hex,omitempty"`
	Bytes  int    `json:"bytes"`
	Error  string `json:"error,omitempty"`
}

func (h *Handler) handleBase64(w http.ResponseWriter, r *http.Request) {
	var req base64Request
	if err := decodeBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	enc := base64.StdEncoding
	if req.URLSafe {
		if req.NoPad {
			enc = base64.RawURLEncoding
		} else {
			enc = base64.URLEncoding
		}
	} else if req.NoPad {
		enc = base64.RawStdEncoding
	}

	if req.Mode == "decode" {
		cleaned := strings.TrimSpace(req.Input)
		decoded, err := decodeFlexibleBase64(cleaned, req.URLSafe)
		if err != nil {
			writeJSON(w, http.StatusOK, base64Response{Error: "Invalid Base64 input: " + err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, base64Response{
			Output: string(decoded),
			Hex:    hex.EncodeToString(decoded),
			Bytes:  len(decoded),
		})
		return
	}

	encoded := enc.EncodeToString([]byte(req.Input))
	writeJSON(w, http.StatusOK, base64Response{
		Output: encoded,
		Hex:    hex.EncodeToString([]byte(req.Input)),
		Bytes:  len(encoded),
	})
}

func decodeFlexibleBase64(s string, preferURL bool) ([]byte, error) {
	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	if preferURL {
		encodings = []*base64.Encoding{
			base64.URLEncoding,
			base64.RawURLEncoding,
			base64.StdEncoding,
			base64.RawStdEncoding,
		}
	}
	var lastErr error
	for _, e := range encodings {
		if b, err := e.DecodeString(s); err == nil {
			return b, nil
		} else {
			lastErr = err
		}
	}
	return nil, lastErr
}

// --- 3. JWT Decoder ---

type jwtRequest struct {
	Token  string `json:"token"`
	Secret string `json:"secret,omitempty"`
}

type jwtClaimInfo struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Note  string `json:"note,omitempty"`
}

type jwtResponse struct {
	ValidFormat    bool           `json:"valid_format"`
	Header         map[string]any `json:"header,omitempty"`
	Payload        map[string]any `json:"payload,omitempty"`
	HeaderPretty   string         `json:"header_pretty,omitempty"`
	PayloadPretty  string         `json:"payload_pretty,omitempty"`
	Signature      string         `json:"signature,omitempty"`
	Algorithm      string         `json:"algorithm,omitempty"`
	Expired        *bool          `json:"expired,omitempty"`
	ExpiryNote     string         `json:"expiry_note,omitempty"`
	SignatureValid *bool          `json:"signature_valid,omitempty"`
	Claims         []jwtClaimInfo `json:"claims,omitempty"`
	Error          string         `json:"error,omitempty"`
}

func (h *Handler) handleJWT(w http.ResponseWriter, r *http.Request) {
	var req jwtRequest
	if err := decodeBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	writeJSON(w, http.StatusOK, DecodeJWT(req.Token, req.Secret))
}

// DecodeJWT parses header, payload, claims, expiration, and verifies HMAC signatures if secret is provided.
func DecodeJWT(token, secret string) jwtResponse {
	token = strings.TrimSpace(token)
	if token == "" {
		return jwtResponse{Error: "JWT token is empty"}
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return jwtResponse{Error: fmt.Sprintf("Expected 3 dot-separated segments, got %d", len(parts))}
	}

	hdrBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return jwtResponse{Error: "Failed to decode JWT header: " + err.Error()}
	}
	payBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return jwtResponse{Error: "Failed to decode JWT payload: " + err.Error()}
	}

	var hdr map[string]any
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil {
		return jwtResponse{Error: "Header is not valid JSON: " + err.Error()}
	}
	var payload map[string]any
	if err := json.Unmarshal(payBytes, &payload); err != nil {
		return jwtResponse{Error: "Payload is not valid JSON: " + err.Error()}
	}

	hdrPretty, _ := json.MarshalIndent(hdr, "", "  ")
	payPretty, _ := json.MarshalIndent(payload, "", "  ")

	alg, _ := hdr["alg"].(string)
	res := jwtResponse{
		ValidFormat:   true,
		Header:        hdr,
		Payload:       payload,
		HeaderPretty:  string(hdrPretty),
		PayloadPretty: string(payPretty),
		Signature:     parts[2],
		Algorithm:     alg,
		Claims:        extractJWTClaims(payload),
	}

	if expRaw, ok := payload["exp"]; ok {
		if expSec, ok := toFloat64(expRaw); ok {
			expTime := time.Unix(int64(expSec), 0).UTC()
			isExpired := time.Now().UTC().After(expTime)
			res.Expired = &isExpired
			diff := time.Until(expTime).Round(time.Second)
			if isExpired {
				res.ExpiryNote = fmt.Sprintf("Expired %s ago (%s)", (-diff).String(), expTime.Format(time.RFC3339))
			} else {
				res.ExpiryNote = fmt.Sprintf("Valid for %s (%s)", diff.String(), expTime.Format(time.RFC3339))
			}
		}
	}

	if secret != "" {
		valid, errMsg := verifyHMACJWT(alg, parts[0]+"."+parts[1], parts[2], secret)
		if errMsg != "" {
			res.Error = errMsg
		} else {
			res.SignatureValid = &valid
		}
	}

	return res
}

func extractJWTClaims(payload map[string]any) []jwtClaimInfo {
	known := []struct {
		key  string
		desc string
		time bool
	}{
		{"iss", "Issuer", false},
		{"sub", "Subject", false},
		{"aud", "Audience", false},
		{"exp", "Expiration Time", true},
		{"nbf", "Not Before", true},
		{"iat", "Issued At", true},
		{"jti", "JWT ID", false},
	}
	var out []jwtClaimInfo
	for _, k := range known {
		val, ok := payload[k.key]
		if !ok {
			continue
		}
		note := k.desc
		if k.time {
			if sec, ok := toFloat64(val); ok {
				note = fmt.Sprintf("%s (%s)", k.desc, time.Unix(int64(sec), 0).UTC().Format(time.RFC3339))
			}
		}
		out = append(out, jwtClaimInfo{
			Key:   k.key,
			Value: fmt.Sprintf("%v", val),
			Note:  note,
		})
	}
	return out
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func verifyHMACJWT(alg, signingInput, sigB64, secret string) (bool, string) {
	var hashFn func() hash.Hash
	switch strings.ToUpper(alg) {
	case "HS256":
		hashFn = sha256.New
	case "HS384":
		hashFn = sha512.New384
	case "HS512":
		hashFn = sha512.New
	default:
		return false, fmt.Sprintf("HMAC verification supports HS256/HS384/HS512 (token uses %q)", alg)
	}
	mac := hmac.New(hashFn, []byte(secret))
	mac.Write([]byte(signingInput))
	expected := mac.Sum(nil)
	got, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil {
		return false, ""
	}
	return hmac.Equal(expected, got), ""
}

// --- 4. SQL Formatter ---

type sqlFormatRequest struct {
	Input     string `json:"input"`
	Mode      string `json:"mode"` // format | minify
	Uppercase bool   `json:"uppercase"`
	Indent    int    `json:"indent"`
}

type sqlFormatResponse struct {
	Output string `json:"output"`
	Tokens int    `json:"tokens"`
}

func (h *Handler) handleSQL(w http.ResponseWriter, r *http.Request) {
	var req sqlFormatRequest
	if err := decodeBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.Indent <= 0 {
		req.Indent = 2
	}
	out, count := FormatSQL(req.Input, req.Mode == "minify", req.Uppercase, req.Indent)
	writeJSON(w, http.StatusOK, sqlFormatResponse{Output: out, Tokens: count})
}

var sqlClauseBreaks = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "GROUP BY": true,
	"HAVING": true, "ORDER BY": true, "LIMIT": true, "OFFSET": true,
	"INNER JOIN": true, "LEFT JOIN": true, "RIGHT JOIN": true,
	"FULL JOIN": true, "CROSS JOIN": true, "JOIN": true,
	"UNION": true, "UNION ALL": true, "EXCEPT": true, "INTERSECT": true,
	"INSERT INTO": true, "VALUES": true, "UPDATE": true, "SET": true,
	"DELETE FROM": true, "WITH": true, "RETURNING": true,
}

var sqlFunctions = map[string]bool{
	"COUNT": true, "SUM": true, "AVG": true, "MIN": true, "MAX": true,
	"COALESCE": true, "ROUND": true, "DATE_FORMAT": true, "TO_CHAR": true,
	"RANK": true, "DENSE_RANK": true, "ROW_NUMBER": true, "CAST": true,
	"IFNULL": true, "NULLIF": true, "CONCAT": true, "LOWER": true, "UPPER": true,
	"TRIM": true, "LENGTH": true, "SUBSTRING": true, "NOW": true, "YEAR": true, "MONTH": true, "DAY": true,
}

func isSQLFunc(word string) bool {
	up := strings.ToUpper(word)
	return sqlFunctions[up] || !sqlKeywords[up]
}

var sqlKeywords = map[string]bool{
	"SELECT": true, "DISTINCT": true, "FROM": true, "WHERE": true, "AND": true, "OR": true, "NOT": true,
	"IN": true, "IS": true, "NULL": true, "AS": true, "ON": true, "USING": true,
	"INNER": true, "LEFT": true, "RIGHT": true, "FULL": true, "OUTER": true, "CROSS": true, "JOIN": true,
	"GROUP": true, "BY": true, "HAVING": true, "ORDER": true, "ASC": true, "DESC": true,
	"LIMIT": true, "OFFSET": true, "UNION": true, "ALL": true, "EXCEPT": true, "INTERSECT": true,
	"INSERT": true, "INTO": true, "VALUES": true, "UPDATE": true, "SET": true, "DELETE": true,
	"CREATE": true, "TABLE": true, "INDEX": true, "IF": true, "EXISTS": true, "PRIMARY": true, "KEY": true,
	"WITH": true, "RECURSIVE": true, "CASE": true, "WHEN": true, "THEN": true, "ELSE": true, "END": true,
	"OVER": true, "PARTITION": true, "ROWS": true, "BETWEEN": true, "LIKE": true, "ILIKE": true,
	"COUNT": true, "SUM": true, "AVG": true, "MIN": true, "MAX": true, "COALESCE": true, "ROUND": true,
	"DATE_FORMAT": true, "TO_CHAR": true, "IFNULL": true, "NULLIF": true,
	"RANK": true, "DENSE_RANK": true, "ROW_NUMBER": true, "CAST": true, "TRUE": true, "FALSE": true,
	"RETURNING": true, "EXPLAIN": true, "ANALYZE": true,
}

type sqlTok struct {
	kind string // word | str | comment | punct | space
	val  string
}

// FormatSQL formats or minifies SQL statements cleanly while preserving string literals and comments.
func FormatSQL(input string, minify bool, uppercase bool, indentSize int) (string, int) {
	tokens := tokenizeSQL(input)
	var nonSpace []sqlTok
	for _, t := range tokens {
		if t.kind != "space" {
			nonSpace = append(nonSpace, t)
		}
	}
	if len(nonSpace) == 0 {
		return "", 0
	}

	// Merge two-word clauses like GROUP BY, ORDER BY, LEFT JOIN, UNION ALL, etc.
	merged := mergeSQLTwoWordClauses(nonSpace)

	if minify {
		var b strings.Builder
		for i, t := range merged {
			val := formatSQLWord(t, uppercase)
			if i > 0 && needsSQLSpace(merged[i-1], t) {
				b.WriteByte(' ')
			}
			b.WriteString(val)
		}
		return strings.TrimSpace(b.String()), len(merged)
	}

	indentUnit := strings.Repeat(" ", indentSize)
	var b strings.Builder
	depth := 0
	inSelectList := false
	selectDepth := 0

	writeIndent := func(extra int) {
		lvl := depth + extra
		if lvl < 0 {
			lvl = 0
		}
		b.WriteString(strings.Repeat(indentUnit, lvl))
	}

	for i, t := range merged {
		upper := strings.ToUpper(t.val)
		val := formatSQLWord(t, uppercase)

		if t.kind == "comment" {
			if i > 0 {
				b.WriteByte('\n')
				writeIndent(0)
			}
			b.WriteString(val)
			continue
		}

		if t.val == "(" {
			if i > 0 && needsSQLSpace(merged[i-1], t) {
				b.WriteByte(' ')
			}
			b.WriteByte('(')
			depth++
			continue
		}
		if t.val == ")" {
			if depth > 0 {
				depth--
			}
			b.WriteByte(')')
			continue
		}

		if t.val == ";" {
			b.WriteString(";\n\n")
			inSelectList = false
			continue
		}

		if t.val == "," {
			b.WriteByte(',')
			if inSelectList && depth == selectDepth {
				b.WriteByte('\n')
				writeIndent(1)
			}
			continue
		}

		if t.kind == "word" && sqlClauseBreaks[upper] {
			if upper == "SELECT" {
				inSelectList = true
				selectDepth = depth
			} else {
				inSelectList = false
			}
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") && !strings.HasSuffix(b.String(), "(") {
				b.WriteByte('\n')
				writeIndent(0)
			}
			b.WriteString(val)
			if upper == "SELECT" {
				b.WriteByte('\n')
				writeIndent(1)
			}
			continue
		}

		if t.kind == "word" && (upper == "AND" || upper == "OR") {
			b.WriteByte('\n')
			writeIndent(1)
			b.WriteString(val)
			continue
		}

		if i > 0 {
			prev := merged[i-1]
			prevUpper := strings.ToUpper(prev.val)
			if !(prev.val == "," && inSelectList && depth == selectDepth) && !(prev.kind == "word" && prevUpper == "SELECT") && needsSQLSpace(prev, t) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(val)
	}

	return strings.TrimSpace(b.String()), len(merged)
}

func formatSQLWord(t sqlTok, uppercase bool) string {
	if t.kind != "word" {
		return t.val
	}
	parts := strings.Fields(t.val)
	allKeywords := true
	for _, p := range parts {
		if !sqlKeywords[strings.ToUpper(p)] {
			allKeywords = false
			break
		}
	}
	if !allKeywords {
		return t.val
	}
	if uppercase {
		return strings.ToUpper(t.val)
	}
	return strings.ToLower(t.val)
}

func needsSQLSpace(prev, curr sqlTok) bool {
	if prev.val == "(" || prev.val == "." || curr.val == "." || curr.val == "," || curr.val == ";" || curr.val == ")" {
		return false
	}
	if curr.val == "(" && prev.kind == "word" && isSQLFunc(prev.val) {
		return false
	}
	return true
}

func mergeSQLTwoWordClauses(toks []sqlTok) []sqlTok {
	pairs := map[string]bool{
		"GROUP BY": true, "ORDER BY": true, "INNER JOIN": true, "LEFT JOIN": true,
		"RIGHT JOIN": true, "FULL JOIN": true, "CROSS JOIN": true,
		"UNION ALL": true, "INSERT INTO": true, "DELETE FROM": true,
	}
	var out []sqlTok
	for i := 0; i < len(toks); i++ {
		if i+1 < len(toks) && toks[i].kind == "word" && toks[i+1].kind == "word" {
			combo := strings.ToUpper(toks[i].val) + " " + strings.ToUpper(toks[i+1].val)
			if pairs[combo] {
				out = append(out, sqlTok{kind: "word", val: toks[i].val + " " + toks[i+1].val})
				i++
				continue
			}
		}
		out = append(out, toks[i])
	}
	return out
}

func tokenizeSQL(s string) []sqlTok {
	var out []sqlTok
	n := len(s)
	i := 0
	for i < n {
		c := s[i]
		if unicode.IsSpace(rune(c)) {
			j := i + 1
			for j < n && unicode.IsSpace(rune(s[j])) {
				j++
			}
			out = append(out, sqlTok{kind: "space", val: s[i:j]})
			i = j
			continue
		}
		if c == '-' && i+1 < n && s[i+1] == '-' {
			j := i + 2
			for j < n && s[j] != '\n' {
				j++
			}
			out = append(out, sqlTok{kind: "comment", val: s[i:j]})
			i = j
			continue
		}
		if c == '/' && i+1 < n && s[i+1] == '*' {
			j := i + 2
			for j+1 < n && !(s[j] == '*' && s[j+1] == '/') {
				j++
			}
			if j+1 < n {
				j += 2
			} else {
				j = n
			}
			out = append(out, sqlTok{kind: "comment", val: s[i:j]})
			i = j
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote := c
			j := i + 1
			for j < n {
				if s[j] == '\\' && j+1 < n {
					j += 2
					continue
				}
				if s[j] == quote {
					if j+1 < n && s[j+1] == quote {
						j += 2
						continue
					}
					j++
					break
				}
				j++
			}
			out = append(out, sqlTok{kind: "str", val: s[i:j]})
			i = j
			continue
		}
		if unicode.IsLetter(rune(c)) || unicode.IsDigit(rune(c)) || c == '_' {
			j := i + 1
			for j < n && (unicode.IsLetter(rune(s[j])) || unicode.IsDigit(rune(s[j])) || s[j] == '_') {
				j++
			}
			out = append(out, sqlTok{kind: "word", val: s[i:j]})
			i = j
			continue
		}
		// Two-char operators
		if i+1 < n {
			two := s[i : i+2]
			if two == "<=" || two == ">=" || two == "<>" || two == "!=" || two == "::" || two == "||" {
				out = append(out, sqlTok{kind: "punct", val: two})
				i += 2
				continue
			}
		}
		out = append(out, sqlTok{kind: "punct", val: s[i : i+1]})
		i++
	}
	return out
}

// --- 5. URL Encoder / Decoder ---

type urlParam struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type urlRequest struct {
	Input     string     `json:"input"`
	Mode      string     `json:"mode"`      // encode | decode | parse | build
	Component bool       `json:"component"` // QueryEscape vs PathEscape/full URL
	Scheme    string     `json:"scheme,omitempty"`
	Host      string     `json:"host,omitempty"`
	Path      string     `json:"path,omitempty"`
	Fragment  string     `json:"fragment,omitempty"`
	Params    []urlParam `json:"params,omitempty"`
}

type urlResponse struct {
	Output   string     `json:"output"`
	Scheme   string     `json:"scheme,omitempty"`
	Host     string     `json:"host,omitempty"`
	Port     string     `json:"port,omitempty"`
	Path     string     `json:"path,omitempty"`
	Fragment string     `json:"fragment,omitempty"`
	Params   []urlParam `json:"params,omitempty"`
	Error    string     `json:"error,omitempty"`
}

func (h *Handler) handleURL(w http.ResponseWriter, r *http.Request) {
	var req urlRequest
	if err := decodeBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	switch req.Mode {
	case "build":
		u := url.URL{
			Scheme:   req.Scheme,
			Host:     req.Host,
			Path:     req.Path,
			Fragment: req.Fragment,
		}
		q := url.Values{}
		for _, p := range req.Params {
			if p.Key != "" {
				q.Add(p.Key, p.Value)
			}
		}
		u.RawQuery = q.Encode()
		writeJSON(w, http.StatusOK, urlResponse{Output: u.String()})
		return

	case "decode":
		var out string
		var err error
		if req.Component {
			out, err = url.QueryUnescape(req.Input)
		} else {
			out, err = url.PathUnescape(req.Input)
		}
		if err != nil {
			writeJSON(w, http.StatusOK, urlResponse{Error: err.Error()})
			return
		}
		res := urlResponse{Output: out}
		populateParsedURL(&res, out)
		writeJSON(w, http.StatusOK, res)
		return

	case "parse":
		res := urlResponse{Output: req.Input}
		if !populateParsedURL(&res, req.Input) {
			res.Error = "Could not parse as a valid URL"
		}
		writeJSON(w, http.StatusOK, res)
		return

	default: // encode
		var out string
		if req.Component {
			out = url.QueryEscape(req.Input)
		} else {
			u, err := url.Parse(req.Input)
			if err == nil && u.Scheme != "" {
				out = u.String()
			} else {
				out = url.PathEscape(req.Input)
			}
		}
		res := urlResponse{Output: out}
		populateParsedURL(&res, req.Input)
		writeJSON(w, http.StatusOK, res)
	}
}

func populateParsedURL(res *urlResponse, raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	res.Scheme = u.Scheme
	res.Host = u.Hostname()
	res.Port = u.Port()
	res.Path = u.Path
	res.Fragment = u.Fragment
	q := u.Query()
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range q[k] {
			res.Params = append(res.Params, urlParam{Key: k, Value: v})
		}
	}
	return true
}

// --- 6. Cron Expression Generator & Parser ---

type cronRequest struct {
	Expression string `json:"expression"`
	Count      int    `json:"count"`
}

type cronResponse struct {
	Valid       bool     `json:"valid"`
	Expression  string   `json:"expression"`
	Description string   `json:"description"`
	NextRuns    []string `json:"next_runs"`
	Error       string   `json:"error,omitempty"`
}

func (h *Handler) handleCron(w http.ResponseWriter, r *http.Request) {
	var req cronRequest
	if err := decodeBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	count := req.Count
	if count <= 0 || count > 20 {
		count = 10
	}
	writeJSON(w, http.StatusOK, EvaluateCron(req.Expression, time.Now(), count))
}

type cronSchedule struct {
	minutes [60]bool
	hours   [24]bool
	dom     [32]bool // 1..31
	months  [13]bool // 1..12
	dow     [7]bool  // 0..6 (Sun=0)
	domWild bool
	dowWild bool
}

var cronMacros = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

// EvaluateCron parses a 5-field cron expression, returns a human summary and next execution times.
func EvaluateCron(expr string, from time.Time, count int) cronResponse {
	trimmed := strings.TrimSpace(expr)
	if macro, ok := cronMacros[strings.ToLower(trimmed)]; ok {
		trimmed = macro
	}
	fields := strings.Fields(trimmed)
	if len(fields) != 5 {
		return cronResponse{
			Valid:      false,
			Expression: expr,
			Error:      fmt.Sprintf("Cron expression must have 5 fields (minute hour day-of-month month day-of-week); got %d", len(fields)),
		}
	}

	var sched cronSchedule
	var err error

	if err = parseCronField(fields[0], 0, 59, nil, sched.minutes[:]); err != nil {
		return cronResponse{Valid: false, Expression: expr, Error: "Minute field: " + err.Error()}
	}
	if err = parseCronField(fields[1], 0, 23, nil, sched.hours[:]); err != nil {
		return cronResponse{Valid: false, Expression: expr, Error: "Hour field: " + err.Error()}
	}
	sched.domWild = fields[2] == "*"
	if err = parseCronField(fields[2], 1, 31, nil, sched.dom[:]); err != nil {
		return cronResponse{Valid: false, Expression: expr, Error: "Day-of-month field: " + err.Error()}
	}
	monthNames := map[string]int{
		"JAN": 1, "FEB": 2, "MAR": 3, "APR": 4, "MAY": 5, "JUN": 6,
		"JUL": 7, "AUG": 8, "SEP": 9, "OCT": 10, "NOV": 11, "DEC": 12,
	}
	if err = parseCronField(fields[3], 1, 12, monthNames, sched.months[:]); err != nil {
		return cronResponse{Valid: false, Expression: expr, Error: "Month field: " + err.Error()}
	}
	dowNames := map[string]int{
		"SUN": 0, "MON": 1, "TUE": 2, "WED": 3, "THU": 4, "FRI": 5, "SAT": 6,
	}
	sched.dowWild = fields[4] == "*"
	var dowTmp [8]bool
	if err = parseCronField(fields[4], 0, 7, dowNames, dowTmp[:]); err != nil {
		return cronResponse{Valid: false, Expression: expr, Error: "Day-of-week field: " + err.Error()}
	}
	for i := 0; i < 7; i++ {
		sched.dow[i] = dowTmp[i]
	}
	if dowTmp[7] {
		sched.dow[0] = true
	}

	runs := nextCronRuns(sched, from, count)
	return cronResponse{
		Valid:       true,
		Expression:  strings.Join(fields, " "),
		Description: describeCron(fields),
		NextRuns:    runs,
	}
}

func parseCronField(field string, min, max int, names map[string]int, out []bool) error {
	parts := strings.Split(field, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return fmt.Errorf("empty segment in %q", field)
		}
		step := 1
		rangePart := part
		if strings.Contains(part, "/") {
			halves := strings.Split(part, "/")
			if len(halves) != 2 {
				return fmt.Errorf("invalid step %q", part)
			}
			rangePart = halves[0]
			s, err := strconv.Atoi(halves[1])
			if err != nil || s <= 0 {
				return fmt.Errorf("invalid step value %q", halves[1])
			}
			step = s
		}

		start, end := min, max
		if rangePart != "*" {
			if strings.Contains(rangePart, "-") {
				bounds := strings.Split(rangePart, "-")
				if len(bounds) != 2 {
					return fmt.Errorf("invalid range %q", rangePart)
				}
				var err error
				start, err = parseCronVal(bounds[0], min, max, names)
				if err != nil {
					return err
				}
				end, err = parseCronVal(bounds[1], min, max, names)
				if err != nil {
					return err
				}
				if start > end {
					return fmt.Errorf("range start %d exceeds end %d", start, end)
				}
			} else {
				val, err := parseCronVal(rangePart, min, max, names)
				if err != nil {
					return err
				}
				start = val
				if strings.Contains(part, "/") {
					end = max
				} else {
					end = val
				}
			}
		}

		for v := start; v <= end; v += step {
			out[v] = true
		}
	}
	return nil
}

func parseCronVal(s string, min, max int, names map[string]int) (int, error) {
	if names != nil {
		if v, ok := names[strings.ToUpper(s)]; ok {
			return v, nil
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid token %q", s)
	}
	if v < min || v > max {
		return 0, fmt.Errorf("value %d out of range [%d..%d]", v, min, max)
	}
	return v, nil
}

func nextCronRuns(s cronSchedule, from time.Time, count int) []string {
	t := from.Truncate(time.Minute).Add(time.Minute)
	limit := t.Add(4 * 365 * 24 * time.Hour)
	var runs []string

	for len(runs) < count && t.Before(limit) {
		if !s.months[int(t.Month())] {
			t = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location()).AddDate(0, 1, 0)
			continue
		}
		domMatch := s.dom[t.Day()]
		dowMatch := s.dow[int(t.Weekday())]
		var dayMatch bool
		if !s.domWild && !s.dowWild {
			dayMatch = domMatch || dowMatch
		} else {
			dayMatch = domMatch && dowMatch
		}
		if !dayMatch {
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).AddDate(0, 0, 1)
			continue
		}
		if !s.hours[t.Hour()] {
			t = t.Truncate(time.Hour).Add(time.Hour)
			continue
		}
		if !s.minutes[t.Minute()] {
			t = t.Add(time.Minute)
			continue
		}
		runs = append(runs, t.Format("Mon, 02 Jan 2006 15:04"))
		t = t.Add(time.Minute)
	}
	return runs
}

func describeCron(f []string) string {
	min, hr, dom, mon, dow := f[0], f[1], f[2], f[3], f[4]
	if min == "*" && hr == "*" && dom == "*" && mon == "*" && dow == "*" {
		return "Every minute"
	}
	var parts []string
	switch {
	case strings.HasPrefix(min, "*/"):
		parts = append(parts, "Every "+strings.TrimPrefix(min, "*/")+" minutes")
	case min == "0" && hr == "*":
		parts = append(parts, "At the start of every hour")
	case min == "*" && hr == "*":
		parts = append(parts, "Every minute")
	default:
		if hr == "*" {
			parts = append(parts, fmt.Sprintf("At minute %s of every hour", min))
		} else if strings.HasPrefix(hr, "*/") {
			parts = append(parts, fmt.Sprintf("At minute %s, every %s hours", min, strings.TrimPrefix(hr, "*/")))
		} else {
			parts = append(parts, fmt.Sprintf("At %s:%s", pad2(hr), pad2(min)))
		}
	}
	if dom != "*" {
		parts = append(parts, "on day "+dom+" of the month")
	}
	if mon != "*" {
		parts = append(parts, "in month "+mon)
	}
	if dow != "*" {
		parts = append(parts, "on weekday(s) "+dow)
	}
	return strings.Join(parts, ", ")
}

func pad2(s string) string {
	if len(s) == 1 && s[0] >= '0' && s[0] <= '9' {
		return "0" + s
	}
	return s
}

// --- 7. Regex Tester ---

type regexRequest struct {
	Pattern     string `json:"pattern"`
	Flags       string `json:"flags"` // g, i, m, s
	Text        string `json:"text"`
	Replacement string `json:"replacement"`
}

type regexMatch struct {
	Index  int      `json:"index"`
	Start  int      `json:"start"`
	End    int      `json:"end"`
	Value  string   `json:"value"`
	Groups []string `json:"groups"`
}

type regexResponse struct {
	Valid       bool         `json:"valid"`
	MatchCount  int          `json:"match_count"`
	Matches     []regexMatch `json:"matches"`
	Replaced    string       `json:"replaced,omitempty"`
	Error       string       `json:"error,omitempty"`
}

func (h *Handler) handleRegex(w http.ResponseWriter, r *http.Request) {
	var req regexRequest
	if err := decodeBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	writeJSON(w, http.StatusOK, TestRegex(req))
}

// TestRegex compiles a regular expression with inline flags and returns all matches and capture groups.
func TestRegex(req regexRequest) regexResponse {
	if req.Pattern == "" {
		return regexResponse{Valid: true, Matches: []regexMatch{}, Replaced: req.Text}
	}
	var prefixFlags strings.Builder
	for _, ch := range req.Flags {
		switch ch {
		case 'i', 'm', 's':
			prefixFlags.WriteRune(ch)
		}
	}
	expr := req.Pattern
	if prefixFlags.Len() > 0 {
		expr = "(?" + prefixFlags.String() + ")" + expr
	}

	re, err := regexp.Compile(expr)
	if err != nil {
		return regexResponse{Valid: false, Error: err.Error()}
	}

	global := strings.Contains(req.Flags, "g")
	var idxs [][]int
	if global {
		idxs = re.FindAllStringSubmatchIndex(req.Text, -1)
	} else {
		if loc := re.FindStringSubmatchIndex(req.Text); loc != nil {
			idxs = [][]int{loc}
		}
	}

	matches := make([]regexMatch, 0, len(idxs))
	for i, loc := range idxs {
		if len(loc) < 2 {
			continue
		}
		var groups []string
		for g := 2; g+1 < len(loc); g += 2 {
			if loc[g] >= 0 && loc[g+1] >= 0 {
				groups = append(groups, req.Text[loc[g]:loc[g+1]])
			} else {
				groups = append(groups, "")
			}
		}
		matches = append(matches, regexMatch{
			Index:  i + 1,
			Start:  loc[0],
			End:    loc[1],
			Value:  req.Text[loc[0]:loc[1]],
			Groups: groups,
		})
	}

	replaced := ""
	if req.Replacement != "" {
		if global {
			replaced = re.ReplaceAllString(req.Text, req.Replacement)
		} else {
			loc := re.FindStringIndex(req.Text)
			if loc != nil {
				expanded := re.ExpandString(nil, req.Replacement, req.Text, re.FindStringSubmatchIndex(req.Text))
				replaced = req.Text[:loc[0]] + string(expanded) + req.Text[loc[1]:]
			} else {
				replaced = req.Text
			}
		}
	}

	return regexResponse{
		Valid:      true,
		MatchCount: len(matches),
		Matches:    matches,
		Replaced:   replaced,
	}
}

// --- Saved Tool Snippets (MySQL) ---

func sessionKeyFromRequest(r *http.Request) string {
	s := strings.TrimSpace(r.Header.Get("X-Session-Key"))
	if s == "" {
		s = strings.TrimSpace(r.URL.Query().Get("session_key"))
	}
	if s == "" {
		return "default-workspace"
	}
	if len(s) > 120 {
		return s[:120]
	}
	return s
}

func (h *Handler) listSnippets(w http.ResponseWriter, r *http.Request) {
	sessionKey := sessionKeyFromRequest(r)
	toolSlug := strings.TrimSpace(r.URL.Query().Get("tool_slug"))

	query := `SELECT id, session_key, tool_slug, title, input_payload, config_json, created_at
		FROM tool_snippets WHERE session_key = ?`
	args := []any{sessionKey}
	if toolSlug != "" {
		query += ` AND tool_slug = ?`
		args = append(args, toolSlug)
	}
	query += ` ORDER BY created_at DESC LIMIT 50`

	rows, err := h.db.Query(query, args...)
	if err != nil {
		writeInternalError(w, "listSnippets", err)
		return
	}
	defer rows.Close()

	items := make([]models.ToolSnippet, 0)
	for rows.Next() {
		var s models.ToolSnippet
		if err := rows.Scan(&s.ID, &s.SessionKey, &s.ToolSlug, &s.Title, &s.Input, &s.ConfigJSON, &s.CreatedAt); err != nil {
			writeInternalError(w, "listSnippets:scan", err)
			return
		}
		items = append(items, s)
	}
	writeJSON(w, http.StatusOK, map[string]any{"snippets": items})
}

func (h *Handler) createSnippet(w http.ResponseWriter, r *http.Request) {
	sessionKey := sessionKeyFromRequest(r)
	var body struct {
		ToolSlug   string `json:"tool_slug"`
		Title      string `json:"title"`
		Input      string `json:"input"`
		ConfigJSON string `json:"config_json"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if body.ToolSlug == "" || body.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tool_slug and title are required"})
		return
	}
	if body.ConfigJSON == "" {
		body.ConfigJSON = "{}"
	} else if !json.Valid([]byte(body.ConfigJSON)) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "config_json must be valid JSON"})
		return
	}
	res, err := h.db.Exec(
		`INSERT INTO tool_snippets (session_key, tool_slug, title, input_payload, config_json) VALUES (?, ?, ?, ?, ?)`,
		sessionKey, body.ToolSlug, body.Title, body.Input, body.ConfigJSON,
	)
	if err != nil {
		writeInternalError(w, "createSnippet", err)
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "ok": true})
}

func (h *Handler) deleteSnippet(w http.ResponseWriter, r *http.Request) {
	sessionKey := sessionKeyFromRequest(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	_, err = h.db.Exec(`DELETE FROM tool_snippets WHERE id = ? AND session_key = ?`, id, sessionKey)
	if err != nil {
		writeInternalError(w, "deleteSnippet", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
