package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	Port        string
	UnixSocket  string
	DBPath      string
	JWTSecret   string
	FrontendDir string
	AllowOrigin string
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8091"),
		UnixSocket:  getEnv("UNIX_SOCKET", ""),
		DBPath:      getEnv("DB_PATH", defaultDBPath()),
		JWTSecret:   getEnv("JWT_SECRET", "kreport-dev-secret-change-in-prod-2026"),
		FrontendDir: getEnv("FRONTEND_DIR", defaultFrontendDir()),
		AllowOrigin: getEnv("CORS_ORIGIN", "*"),
	}
}

func defaultFrontendDir() string {
	candidates := []string{
		filepath.Join("..", "frontend", "dist"),
		filepath.Join("frontend", "dist"),
		filepath.Join("kreport", "frontend", "dist"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(filepath.Join(c, "index.html")); err == nil && !info.IsDir() {
			return c
		}
	}
	return candidates[0]
}

func defaultDBPath() string {
	if _, err := os.Stat("go.mod"); err == nil {
		return filepath.Join("data", "kreport.db")
	}
	if _, err := os.Stat(filepath.Join("backend", "go.mod")); err == nil {
		return filepath.Join("backend", "data", "kreport.db")
	}
	if _, err := os.Stat(filepath.Join("kreport", "backend", "go.mod")); err == nil {
		return filepath.Join("kreport", "backend", "data", "kreport.db")
	}
	return filepath.Join("data", "kreport.db")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
