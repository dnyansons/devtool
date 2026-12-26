package main

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"Dnyansons/internal/admin"
	"Dnyansons/internal/aitools"
	"Dnyansons/internal/analytics"
	"Dnyansons/internal/chat"
	"Dnyansons/internal/comparisons"
	"Dnyansons/internal/config"
	"Dnyansons/internal/contact"
	"Dnyansons/internal/db"
	"Dnyansons/internal/interview"
	"Dnyansons/internal/security"
	"Dnyansons/internal/seed"
	"Dnyansons/internal/seo"
	"Dnyansons/internal/study"
	"Dnyansons/internal/tools"
)

func main() {
	cfg := config.Load()

	appDB, sandboxDB, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}
	defer appDB.Close()
	defer sandboxDB.Close()

	if err := seed.EnsureSeeded(appDB); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	handler := buildHandler(cfg, appDB, sandboxDB)
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var ln net.Listener
	if cfg.UnixSocket != "" {
		_ = os.Remove(cfg.UnixSocket)
		ln, err = net.Listen("unix", cfg.UnixSocket)
		if err != nil {
			log.Fatalf("unix socket listen error: %v", err)
		}
		_ = os.Chmod(cfg.UnixSocket, 0o600)
		defer os.Remove(cfg.UnixSocket)
		log.Printf("Dnyansons Go API listening on unix://%s (MySQL: %s:%s/%s)", cfg.UnixSocket, cfg.DBHost, cfg.DBPort, cfg.DBName)
	} else {
		srv.Addr = ":" + cfg.Port
		ln, err = net.Listen("tcp", srv.Addr)
		if err != nil {
			log.Fatalf("tcp listen error: %v", err)
		}
		log.Printf("Dnyansons Go API listening on http://localhost%s (MySQL: %s:%s/%s)", srv.Addr, cfg.DBHost, cfg.DBPort, cfg.DBName)
	}

	errCh := make(chan error, 1)
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case serveErr := <-errCh:
		if serveErr != nil {
			log.Fatalf("server error: %v", serveErr)
		}
	case <-sigCtx.Done():
		log.Printf("shutting down gracefully...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
	}
}

func buildHandler(cfg config.Config, appDB, sandboxDB *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		dbOK := appDB != nil && appDB.Ping() == nil
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":  "ok",
			"mysql":   dbOK,
			"service": "Dnyansons-api",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})

	toolsHandler := tools.NewHandler(appDB)
	toolsHandler.RegisterRoutes(mux)

	runner := interview.NewRunner(cfg, sandboxDB)
	interviewHandler := interview.NewHandler(appDB, runner)
	interviewHandler.RegisterRoutes(mux)

	aiHandler := aitools.NewHandler(sandboxDB, cfg.DBName)
	aiHandler.RegisterRoutes(mux)

	comparisonsHandler := comparisons.NewHandler(appDB)
	comparisonsHandler.RegisterRoutes(mux)

	studyHandler := study.NewHandler(appDB)
	studyHandler.RegisterRoutes(mux)

	contactHandler := contact.NewHandler(appDB)
	contactHandler.RegisterRoutes(mux)

	chatHandler := chat.NewHandler(appDB)
	chatHandler.RegisterRoutes(mux)

	analyticsHandler := analytics.NewHandler(appDB, cfg.AnalyticsToken)
	analyticsHandler.RegisterRoutes(mux)

	adminHandler := admin.NewHandler(appDB, sandboxDB, cfg)
	adminHandler.RegisterRoutes(mux)

	seoHandler := seo.NewHandler(appDB, cfg.CanonicalOrigin, cfg.GAMeasurementID)
	seoHandler.RegisterRoutes(mux)

	distDir := resolveDistDir(cfg.DistDir)
	var fileServer http.Handler
	if distDir != "" {
		fileServer = http.FileServer(http.Dir(distDir))
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "API endpoint not found"})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if distDir == "" {
			http.NotFound(w, r)
			return
		}
		cleanURLPath := path.Clean("/" + r.URL.Path)
		for _, seg := range strings.Split(strings.TrimPrefix(cleanURLPath, "/"), "/") {
			if strings.HasPrefix(seg, ".") {
				http.NotFound(w, r)
				return
			}
		}
		target := filepath.Join(distDir, filepath.FromSlash(strings.TrimPrefix(cleanURLPath, "/")))
		if st, err := os.Stat(target); err == nil && !st.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else if strings.HasPrefix(r.URL.Path, "/images/") || r.URL.Path == "/favicon.ico" || r.URL.Path == "/favicon.svg" {
				w.Header().Set("Cache-Control", "public, max-age=86400")
			}
			fileServer.ServeHTTP(w, r)
			return
		}
		if isStaticAssetPath(cleanURLPath) {
			http.NotFound(w, r)
			return
		}
		seoHandler.ServeSPAWithMeta(w, r, distDir)
	})

	limiter := security.NewRateLimiter()
	rateLimited := security.RateLimitMiddleware(limiter, cfg.TrustProxy, cfg.RateLimitDisabled, mux)
	return securityHeadersMiddleware(cfg.GAMeasurementID, corsMiddleware(cfg, gzipMiddleware(rateLimited)))
}

func isStaticAssetPath(cleanPath string) bool {
	if strings.HasPrefix(cleanPath, "/assets/") || strings.HasPrefix(cleanPath, "/images/") {
		return true
	}
	switch strings.ToLower(path.Ext(cleanPath)) {
	case ".js", ".mjs", ".css", ".map", ".svg", ".png", ".jpg", ".jpeg", ".webp", ".ico", ".woff", ".woff2":
		return true
	default:
		return false
	}
}

func resolveDistDir(configured string) string {
	candidates := []string{
		configured,
		filepath.Join("..", "frontend", "dist"),
		"dist",
	}
	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return ""
}

func buildContentSecurityPolicy(gaMeasurementID string) string {
	adScriptSrc := "https://pagead2.googlesyndication.com https://*.googlesyndication.com https://partner.googleadservices.com https://adservice.google.com https://www.googletagservices.com https://www.google.com https://www.gstatic.com https://ep1.adtrafficquality.google https://ep2.adtrafficquality.google https://*.adtrafficquality.google https://fundingchoicesmessages.google.com"
	adImgSrc := "https://pagead2.googlesyndication.com https://*.googlesyndication.com https://*.doubleclick.net https://*.adtrafficquality.google https://www.google.com https://*.google.com https://csi.gstatic.com https://*.gstatic.com"
	adConnectSrc := "https://pagead2.googlesyndication.com https://*.googlesyndication.com https://*.doubleclick.net https://*.adtrafficquality.google https://csi.gstatic.com https://*.gstatic.com https://www.google.com https://adservice.google.com https://fundingchoicesmessages.google.com"
	frameSrc := "'self' https://*.safeframe.googlesyndication.com https://*.googlesyndication.com https://*.doubleclick.net https://www.google.com https://ep1.adtrafficquality.google https://ep2.adtrafficquality.google https://*.adtrafficquality.google https://fundingchoicesmessages.google.com"

	scriptSrc := "'self' 'unsafe-inline' " + adScriptSrc
	imgSrc := "'self' data: blob: " + adImgSrc
	connectSrc := "'self' " + adConnectSrc
	if strings.TrimSpace(gaMeasurementID) != "" {
		scriptSrc += " https://www.googletagmanager.com"
		imgSrc += " https://www.google-analytics.com https://*.google-analytics.com"
		connectSrc += " https://www.google-analytics.com https://*.google-analytics.com https://*.analytics.google.com https://www.googletagmanager.com"
	}
	return "default-src 'self'; script-src " + scriptSrc + "; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com data:; img-src " + imgSrc + "; connect-src " + connectSrc + "; frame-src " + frameSrc + "; frame-ancestors 'self'; base-uri 'self'; form-action 'self'"
}

func securityHeadersMiddleware(gaMeasurementID string, next http.Handler) http.Handler {
	csp := buildContentSecurityPolicy(gaMeasurementID)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
		w.Header().Set("Content-Security-Policy", csp)
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func isOriginAllowed(origin string, allowed []string) bool {
	for _, item := range allowed {
		if item == "*" || strings.EqualFold(origin, item) {
			return true
		}
	}
	return false
}

func corsMiddleware(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			origin := strings.TrimRight(strings.TrimSpace(r.Header.Get("Origin")), "/")
			if len(cfg.AllowedOrigins) == 0 {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Add("Vary", "Origin")
				if origin != "" {
					if !isOriginAllowed(origin, cfg.AllowedOrigins) {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusForbidden)
						_ = json.NewEncoder(w).Encode(map[string]string{"error": "origin not allowed"})
						return
					}
					w.Header().Set("Access-Control-Allow-Origin", origin)
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Session-Key, X-Admin-Token, X-Analytics-Token")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gz          *gzip.Writer
	wroteHeader bool
	useGzip     bool
	wantsBr     bool
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	if g.wroteHeader {
		return
	}
	g.wroteHeader = true
	if code != http.StatusNoContent && code != http.StatusNotModified && code != http.StatusPartialContent && g.Header().Get("Content-Encoding") == "" {
		ct := strings.ToLower(g.Header().Get("Content-Type"))
		if shouldGzipContentType(ct, g.wantsBr) {
			g.Header().Del("Content-Length")
			g.Header().Set("Content-Encoding", "gzip")
			g.Header().Add("Vary", "Accept-Encoding")
			if gz, err := gzip.NewWriterLevel(g.ResponseWriter, gzip.BestSpeed); err == nil {
				g.gz = gz
				g.useGzip = true
			}
		}
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponseWriter) Write(p []byte) (int, error) {
	if !g.wroteHeader {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(p))
		}
		g.WriteHeader(http.StatusOK)
	}
	if g.useGzip && g.gz != nil {
		return g.gz.Write(p)
	}
	return g.ResponseWriter.Write(p)
}

func (g *gzipResponseWriter) Close() {
	if g.gz != nil {
		_ = g.gz.Close()
	}
}

func shouldGzipContentType(ct string, wantsBr bool) bool {
	if strings.Contains(ct, "application/json") ||
		strings.Contains(ct, "application/xml") ||
		strings.Contains(ct, "text/plain") ||
		strings.Contains(ct, "image/svg+xml") {
		return true
	}
	if !wantsBr && (strings.Contains(ct, "text/html") ||
		strings.Contains(ct, "application/javascript") ||
		strings.Contains(ct, "text/css")) {
		return true
	}
	return false
}

func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ae := strings.ToLower(r.Header.Get("Accept-Encoding"))
		if r.Method == http.MethodHead || !strings.Contains(ae, "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		grw := &gzipResponseWriter{
			ResponseWriter: w,
			wantsBr:        strings.Contains(ae, "br"),
		}
		defer grw.Close()
		next.ServeHTTP(grw, r)
	})
}

var _ io.Writer = (*gzipResponseWriter)(nil)
