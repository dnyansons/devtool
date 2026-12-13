package security

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

// DecodeJSONBody reads and decodes a bounded JSON request body, distinguishing
// oversized payloads (413) from malformed JSON (400).
func DecodeJSONBody(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) (int, string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return http.StatusRequestEntityTooLarge, "request body exceeds maximum allowed size"
		}
		return http.StatusBadRequest, "invalid JSON request body"
	}

	// Reject unexpected trailing JSON objects/tokens
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return http.StatusBadRequest, "invalid JSON request body"
	}
	return 0, ""
}

// SessionKeyFromRequest extracts a sanitized workspace session identifier exclusively
// from the X-Session-Key header (never from URL query parameters) to prevent URL leakage.
func SessionKeyFromRequest(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("X-Session-Key"))
	if raw == "" {
		return "default-workspace"
	}
	var b strings.Builder
	b.Grow(len(raw))
	for _, ch := range raw {
		if ch < 0x20 || ch == 0x7f {
			continue
		}
		rl := utf8.RuneLen(ch)
		if rl <= 0 || b.Len()+rl > 120 {
			break
		}
		b.WriteRune(ch)
	}
	cleaned := strings.TrimSpace(b.String())
	if cleaned == "" {
		return "default-workspace"
	}
	return cleaned
}
