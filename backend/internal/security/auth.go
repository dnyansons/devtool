package security

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// IsTokenAuthorized validates an HTTP request against expectedToken using constant-time comparison,
// checking both the specified custom header and an "Authorization: Bearer <token>" header.
func IsTokenAuthorized(r *http.Request, expectedToken, customHeader string) bool {
	expected := strings.TrimSpace(expectedToken)
	if expected == "" {
		return false
	}
	var candidate string
	if customHeader != "" {
		candidate = strings.TrimSpace(r.Header.Get(customHeader))
	}
	if candidate == "" {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
			candidate = strings.TrimSpace(auth[7:])
		}
	}
	if len(candidate) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(expected)) == 1
}
