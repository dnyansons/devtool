package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	Port          string
	UnixSocket    string
	DBPath        string
	JWTSecret     string
	FrontendDir   string
	AllowOrigin   string
	AdminEmail    string
	AdminPassword string
}

func Load() Config {
	port := getEnv("PORT", "8090")
	unixSocket := getEnv("UNIX_SOCKET", "")
	dbPath := getEnv("DB_PATH", defaultDBPath())
	jwtSecret := getEnv("JWT_SECRET", "dnyansonsdesk-dev-secret-change-in-prod-2026")
	frontendDir := getEnv("FRONTEND_DIR", defaultFrontendDir())
	allowOrigin := getEnv("CORS_ORIGIN", "*")
	adminEmail := getEnv("ADMIN_EMAIL", "admin@dnyansonsdesk.in")
	adminPassword := getEnv("ADMIN_PASSWORD", "admin123")

	return Config{
		Port:          port,
		UnixSocket:    unixSocket,
		DBPath:        dbPath,
		JWTSecret:     jwtSecret,
		FrontendDir:   frontendDir,
		AllowOrigin:   allowOrigin,
		AdminEmail:    adminEmail,
		AdminPassword: adminPassword,
	}
}

func defaultFrontendDir() string {
	candidates := []string{
		filepath.Join("..", "frontend", "dist"),
		filepath.Join("frontend", "dist"),
		filepath.Join("salon", "frontend", "dist"),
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
		return filepath.Join("data", "salon.db")
	}
	if _, err := os.Stat(filepath.Join("backend", "go.mod")); err == nil {
		return filepath.Join("backend", "data", "salon.db")
	}
	if _, err := os.Stat(filepath.Join("salon", "backend", "go.mod")); err == nil {
		return filepath.Join("salon", "backend", "data", "salon.db")
	}
	return filepath.Join("data", "salon.db")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
