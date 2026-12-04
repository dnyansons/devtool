package security

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
