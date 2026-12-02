package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"devforge/internal/aitools"
	"devforge/internal/comparisons"
	"devforge/internal/config"
	"devforge/internal/db"
	"devforge/internal/interview"
	"devforge/internal/seed"
	"devforge/internal/seo"
	"devforge/internal/tools"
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

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		dbOK := appDB.Ping() == nil
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":  "ok",
			"mysql":   dbOK,
			"service": "devforge-api",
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

	seoHandler := seo.NewHandler(appDB)
	seoHandler.RegisterRoutes(mux)

	// Optional static frontend serving if built into ../frontend/dist
	distDir := filepath.Join("..", "frontend", "dist")
	if info, err := os.Stat(distDir); err == nil && info.IsDir() {
		fs := http.FileServer(http.Dir(distDir))
		mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			target := filepath.Join(distDir, filepath.Clean(r.URL.Path))
			if st, err := os.Stat(target); err == nil && !st.IsDir() {
				fs.ServeHTTP(w, r)
				return
			}
			seoHandler.ServeSPAWithMeta(w, r, distDir)
		})
	}

	addr := ":" + cfg.Port
	log.Printf("DevForge Go API listening on http://localhost%s (MySQL: %s:%s/%s)", addr, cfg.DBHost, cfg.DBPort, cfg.DBName)
	if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Session-Key")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
