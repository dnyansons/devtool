package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"kreport/internal/db"
	"kreport/internal/httputil"
	"kreport/internal/models"
)

type contextKey string

const authContextKey contextKey = "kreport_auth"

type Claims struct {
	UserID int64  `json:"uid"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

type AuthContext struct {
	Claims Claims
	User   models.User
}

func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

func IssueToken(claims Claims, secret string) (string, error) {
	headerBytes, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	header := base64.RawURLEncoding.EncodeToString(headerBytes)
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := header + "." + payload
	return signingInput + "." + computeHMAC(signingInput, secret), nil
}

func VerifyToken(token, secret string, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("malformed token")
	}
	signingInput := parts[0] + "." + parts[1]
	expectedSig := computeHMAC(signingInput, secret)
	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return Claims{}, errors.New("invalid signature")
	}
	rawPayload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, errors.New("invalid payload encoding")
	}
	var claims Claims
	if err := json.Unmarshal(rawPayload, &claims); err != nil {
		return Claims{}, errors.New("invalid payload json")
	}
	if claims.Exp <= now.Unix() {
		return Claims{}, errors.New("token expired")
	}
	if claims.UserID <= 0 {
		return Claims{}, errors.New("invalid claims")
	}
	return claims, nil
}

func computeHMAC(input, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func GetAuth(ctx context.Context) (AuthContext, bool) {
	v, ok := ctx.Value(authContextKey).(AuthContext)
	return v, ok
}

func WithAuth(ctx context.Context, ac AuthContext) context.Context {
	return context.WithValue(ctx, authContextKey, ac)
}

func RequireAuth(conn *sql.DB, secret string, nowFn func() time.Time) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid authorization token")
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			claims, err := VerifyToken(token, secret, nowFn())
			if err != nil {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Session expired or invalid. Please log in again.")
				return
			}

			var user models.User
			var isActive int
			var createdAt string
			err = conn.QueryRow(`
				SELECT id, name, email, mobile, role, is_active, created_at
				FROM users WHERE id = ?`,
				claims.UserID,
			).Scan(&user.ID, &user.Name, &user.Email, &user.Mobile, &user.Role, &isActive, &createdAt)
			if err != nil || isActive == 0 {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User account inactive or not found")
				return
			}
			user.IsActive = isActive == 1
			user.CreatedAt = db.ParseTime(createdAt)

			next.ServeHTTP(w, r.WithContext(WithAuth(r.Context(), AuthContext{
				Claims: claims,
				User:   user,
			})))
		})
	}
}
