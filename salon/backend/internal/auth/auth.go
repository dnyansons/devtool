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

	"salon/internal/db"
	"salon/internal/httputil"
	"salon/internal/models"
	"salon/internal/subscription"
)

type contextKey string

const authContextKey contextKey = "salon_auth"
const adminContextKey contextKey = "platform_admin_auth"

type Claims struct {
	UserID    int64  `json:"uid"`
	SalonID   int64  `json:"sid"`
	SalonSlug string `json:"slug"`
	Role      string `json:"role"`
	Exp       int64  `json:"exp"`
}

type AdminClaims struct {
	Email string `json:"email"`
	Scope string `json:"scope"`
	Exp   int64  `json:"exp"`
}

type AuthContext struct {
	Claims       Claims
	Salon        models.Salon
	User         models.User
	Subscription models.SubscriptionInfo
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
	return signJWT(claims, secret)
}

func IssueAdminToken(claims AdminClaims, secret string) (string, error) {
	return signJWT(claims, secret+"|platform_admin")
}

func signJWT(payloadObj interface{}, secret string) (string, error) {
	headerBytes, _ := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	payloadBytes, err := json.Marshal(payloadObj)
	if err != nil {
		return "", err
	}
	header := base64.RawURLEncoding.EncodeToString(headerBytes)
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := header + "." + payload
	sig := computeHMAC(signingInput, secret)
	return signingInput + "." + sig, nil
}

func VerifyToken(token, secret string, now time.Time) (Claims, error) {
	var claims Claims
	if err := verifyJWT(token, secret, &claims); err != nil {
		return Claims{}, err
	}
	if claims.Exp <= now.Unix() {
		return Claims{}, errors.New("token expired")
	}
	if claims.SalonID <= 0 || claims.UserID <= 0 {
		return Claims{}, errors.New("invalid claims")
	}
	return claims, nil
}

func VerifyAdminToken(token, secret string, now time.Time) (AdminClaims, error) {
	var claims AdminClaims
	if err := verifyJWT(token, secret+"|platform_admin", &claims); err != nil {
		return AdminClaims{}, err
	}
	if claims.Exp <= now.Unix() {
		return AdminClaims{}, errors.New("admin token expired")
	}
	if claims.Scope != "platform_admin" || claims.Email == "" {
		return AdminClaims{}, errors.New("invalid admin scope")
	}
	return claims, nil
}

func verifyJWT(token, secret string, dst interface{}) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errors.New("malformed token")
	}
	signingInput := parts[0] + "." + parts[1]
	expectedSig := computeHMAC(signingInput, secret)
	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return errors.New("invalid signature")
	}
	rawPayload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return errors.New("invalid payload encoding")
	}
	if err := json.Unmarshal(rawPayload, dst); err != nil {
		return errors.New("invalid payload json")
	}
	return nil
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

func GetAdmin(ctx context.Context) (AdminClaims, bool) {
	v, ok := ctx.Value(adminContextKey).(AdminClaims)
	return v, ok
}

func RequirePlatformAdmin(secret string, nowFn func() time.Time) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				httputil.WriteError(w, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "Platform admin authorization required")
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			claims, err := VerifyAdminToken(token, secret, nowFn())
			if err != nil {
				httputil.WriteError(w, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "Invalid or expired platform admin session")
				return
			}
			ctx := context.WithValue(r.Context(), adminContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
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
			now := nowFn()
			claims, err := VerifyToken(token, secret, now)
			if err != nil {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Session expired or invalid. Please log in again.")
				return
			}

			salon, err := db.GetSalonByID(conn, claims.SalonID)
			if err != nil {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Salon account not found")
				return
			}

			var user models.User
			var isActive int
			var createdAt string
			err = conn.QueryRow(`
				SELECT id, salon_id, name, email, role, is_active, created_at
				FROM users WHERE id = ? AND salon_id = ?`,
				claims.UserID, claims.SalonID,
			).Scan(&user.ID, &user.SalonID, &user.Name, &user.Email, &user.Role, &isActive, &createdAt)
			if err != nil || isActive == 0 {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "User account inactive or not found")
				return
			}
			user.IsActive = isActive == 1
			user.CreatedAt = db.ParseTime(createdAt)

			subInfo := subscription.EvaluateAccess(salon, now)
			ctx := WithAuth(r.Context(), AuthContext{
				Claims:       claims,
				Salon:        salon,
				User:         user,
				Subscription: subInfo,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireActiveSubscription(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := GetAuth(r.Context())
		if !ok {
			httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			return
		}
		if !ac.Subscription.IsAccessible {
			httputil.WriteError(w, http.StatusPaymentRequired, "SUBSCRIPTION_REQUIRED",
				"Your 7-day free trial or billing cycle has ended. Please subscribe to Basic (₹499), Standard (₹749), or Premium (₹1,499) to continue.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireModule(module string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ac, ok := GetAuth(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				return
			}
			if !ac.Subscription.IsAccessible {
				httputil.WriteError(w, http.StatusPaymentRequired, "SUBSCRIPTION_REQUIRED",
					"Your 7-day free trial has ended. Subscribe to continue using your salon workspace.")
				return
			}
			if !subscription.HasModule(ac.Subscription, module) {
				reqPlan := subscription.RequiredPlanForModule(module)
				httputil.WritePlanError(w, http.StatusForbidden, "PLAN_UPGRADE_REQUIRED",
					"This module is not included in your current plan. Upgrade to "+strings.Title(reqPlan)+" to unlock it.",
					reqPlan)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
