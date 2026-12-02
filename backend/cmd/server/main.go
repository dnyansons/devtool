package main

import (
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"Dnyansons/internal/aitools"
	"Dnyansons/internal/comparisons"
	"Dnyansons/internal/config"
	"Dnyansons/internal/db"
	"Dnyansons/internal/interview"
	"Dnyansons/internal/seed"
	"Dnyansons/internal/seo"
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
	if cfg.UnixSocket != "" {
		_ = os.Remove(cfg.UnixSocket)
		ln, err := net.Listen("unix", cfg.UnixSocket)
		if err != nil {
			log.Fatalf("unix socket listen error: %v", err)
		}
		_ = os.Chmod(cfg.UnixSocket, 0o600)
		defer os.Remove(cfg.UnixSocket)
		log.Printf("Dnyansons Go API listening on unix://%s (MySQL: %s:%s/%s)", cfg.UnixSocket, cfg.DBHost, cfg.DBPort, cfg.DBName)
		if err := http.Serve(ln, handler); err != nil {
			log.Fatalf("server error: %v", err)
		}
		return
	}

	addr := ":" + cfg.Port
	log.Printf("Dnyansons Go API listening on http://localhost%s (MySQL: %s:%s/%s)", addr, cfg.DBHost, cfg.DBPort, cfg.DBName)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server error: %v", err)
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

	aiHandler := aitools.NewHandler(sandboxDB)
	aiHandler.RegisterRoutes(mux)

	comparisonsHandler := comparisons.NewHandler(appDB)
	comparisonsHandler.RegisterRoutes(mux)

	seoHandler := seo.NewHandler(appDB, cfg.CanonicalOrigin)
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
			} else if r.URL.Path == "/favicon.ico" || r.URL.Path == "/favicon.svg" {
				w.Header().Set("Cache-Control", "public, max-age=86400")
			}
			fileServer.ServeHTTP(w, r)
			return
		}
		seoHandler.ServeSPAWithMeta(w, r, distDir)
	})

	return securityHeadersMiddleware(corsMiddleware(gzipMiddleware(mux)))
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

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Session-Key")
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
