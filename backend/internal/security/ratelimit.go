package security

import (
	"encoding/json"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type tierConfig struct {
	name          string
	requestsPerMn float64
	burst         float64
}

var (
	tierContact = tierConfig{name: "contact", requestsPerMn: 5, burst: 3}
	tierExec    = tierConfig{name: "exec", requestsPerMn: 15, burst: 5}
	tierAI      = tierConfig{name: "ai", requestsPerMn: 30, burst: 10}
	tierAdmin   = tierConfig{name: "admin", requestsPerMn: 60, burst: 20}
	tierAPI     = tierConfig{name: "api", requestsPerMn: 120, burst: 30}
)

type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimiter implements per-tier, per-IP token-bucket rate limiting with automatic stale eviction.
type RateLimiter struct {
	mu         sync.Mutex
	buckets    map[string]*tokenBucket
	nowFn      func() time.Time
	lastPrune  time.Time
	maxEntries int
}

// NewRateLimiter creates an in-memory rate limiter safe for concurrent HTTP use.
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		buckets:    make(map[string]*tokenBucket),
		nowFn:      time.Now,
		lastPrune:  time.Now(),
		maxEntries: 50000,
	}
}

func classifyRoute(method, path string) (tierConfig, bool) {
	if !strings.HasPrefix(path, "/api/") {
		return tierConfig{}, false
	}
	if method == http.MethodGet && path == "/api/health" {
		return tierConfig{}, false
	}
	if strings.HasPrefix(path, "/api/admin/") {
		return tierAdmin, true
	}
	if method == http.MethodPost && path == "/api/contact" {
		return tierContact, true
	}
	if method == http.MethodPost && ((strings.HasPrefix(path, "/api/questions/") && strings.HasSuffix(path, "/run")) || path == "/api/ai/sql-run") {
		return tierExec, true
	}
	if method == http.MethodPost && (path == "/api/chat" || strings.HasPrefix(path, "/api/ai/")) {
		return tierAI, true
	}
	return tierAPI, true
}

// Allow checks and consumes one token for the given tier and client IP.
// Returns (allowed, remaining, retryAfterSeconds).
func (rl *RateLimiter) Allow(tier tierConfig, ip string) (bool, int, int) {
	now := rl.nowFn()
	key := tier.name + ":" + ip
	refillPerSec := tier.requestsPerMn / 60.0

	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastPrune) > 5*time.Minute || len(rl.buckets) > rl.maxEntries {
		rl.pruneLocked(now)
	}

	b, ok := rl.buckets[key]
	if !ok {
		b = &tokenBucket{
			tokens:   tier.burst,
			lastSeen: now,
		}
		rl.buckets[key] = b
	} else {
		elapsed := now.Sub(b.lastSeen).Seconds()
		if elapsed > 0 {
			b.tokens = math.Min(tier.burst, b.tokens+elapsed*refillPerSec)
		}
		b.lastSeen = now
	}

	if b.tokens < 1.0 {
		needed := 1.0 - b.tokens
		retryAfter := int(math.Ceil(needed / refillPerSec))
		if retryAfter < 1 {
			retryAfter = 1
		}
		return false, 0, retryAfter
	}

	b.tokens -= 1.0
	return true, int(math.Floor(b.tokens)), 0
}

func (rl *RateLimiter) pruneLocked(now time.Time) {
	cutoff := now.Add(-15 * time.Minute)
	for k, b := range rl.buckets {
		if b.lastSeen.Before(cutoff) {
			delete(rl.buckets, k)
		}
	}
	// Emergency cap if still above maxEntries under heavy spoofed traffic
	if len(rl.buckets) > rl.maxEntries {
		for k := range rl.buckets {
			delete(rl.buckets, k)
			if len(rl.buckets) <= rl.maxEntries/2 {
				break
			}
		}
	}
	rl.lastPrune = now
}

// ClientIP extracts the client IP address, trusting proxy headers only when trustProxy is true.
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			for _, part := range strings.Split(xff, ",") {
				candidate := strings.TrimSpace(part)
				if ip := net.ParseIP(candidate); ip != nil {
					return ip.String()
				}
			}
		}
		if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
			if ip := net.ParseIP(xrip); ip != nil {
				return ip.String()
			}
		}
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if addr := strings.TrimSpace(r.RemoteAddr); addr != "" {
		return addr
	}
	return "unknown"
}

// RateLimitMiddleware applies tiered per-IP rate limiting to API routes.
func RateLimitMiddleware(rl *RateLimiter, trustProxy, disabled bool, next http.Handler) http.Handler {
	if disabled || rl == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		tier, limited := classifyRoute(r.Method, r.URL.Path)
		if !limited {
			next.ServeHTTP(w, r)
			return
		}

		ip := ClientIP(r, trustProxy)
		allowed, remaining, retryAfter := rl.Allow(tier, ip)
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(int(tier.requestsPerMn)))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "rate limit exceeded; please retry shortly",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
