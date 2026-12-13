package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds server, database, security, and runtime tool paths.
type Config struct {
	Port              string
	UnixSocket        string
	DistDir           string
	CanonicalOrigin   string
	GAMeasurementID   string
	AnalyticsToken    string
	AdminToken        string
	AllowedOrigins    []string
	TrustProxy        bool
	RateLimitDisabled bool
	CodeRunnerMode    string // disabled | docker | local
	DockerGoImage     string
	DockerPHPImage    string
	DockerNodeImage   string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	SandboxDB         string
	SandboxDBUser     string
	SandboxDBPassword string
	PHPBin            string
	GoBin             string
	NodeBin           string
}

// Load reads configuration from environment variables with fail-closed security defaults.
func Load() Config {
	mode := strings.ToLower(strings.TrimSpace(getEnv("CODE_RUNNER_MODE", "disabled")))
	if mode != "local" && mode != "docker" && mode != "disabled" {
		mode = "disabled"
	}

	analyticsToken := strings.TrimSpace(getEnv("ANALYTICS_TOKEN", ""))
	adminToken := strings.TrimSpace(getEnv("ADMIN_TOKEN", ""))

	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "")
	sandboxUser := strings.TrimSpace(getEnv("SANDBOX_DB_USER", ""))
	sandboxPassword := getEnv("SANDBOX_DB_PASSWORD", "")
	if sandboxUser == "" {
		sandboxUser = dbUser
		if sandboxPassword == "" {
			sandboxPassword = dbPassword
		}
	}

	return Config{
		Port:              getEnv("PORT", "8080"),
		UnixSocket:        getEnv("UNIX_SOCKET", ""),
		DistDir:           getEnv("DIST_DIR", ""),
		CanonicalOrigin:   strings.TrimRight(strings.TrimSpace(getEnv("CANONICAL_ORIGIN", "")), "/"),
		GAMeasurementID:   strings.TrimSpace(getEnv("GA_MEASUREMENT_ID", "")),
		AnalyticsToken:    analyticsToken,
		AdminToken:        adminToken,
		AllowedOrigins:    parseCSV(getEnv("ALLOWED_ORIGINS", "")),
		TrustProxy:        parseBoolEnv("TRUST_PROXY"),
		RateLimitDisabled: parseBoolEnv("RATE_LIMIT_DISABLED"),
		CodeRunnerMode:    mode,
		DockerGoImage:     getEnv("DOCKER_GO_IMAGE", "golang:1.22-alpine"),
		DockerPHPImage:    getEnv("DOCKER_PHP_IMAGE", "php:8.2-cli-alpine"),
		DockerNodeImage:   getEnv("DOCKER_NODE_IMAGE", "node:20-alpine"),
		DBHost:            getEnv("DB_HOST", "127.0.0.1"),
		DBPort:            getEnv("DB_PORT", "3306"),
		DBUser:            dbUser,
		DBPassword:        dbPassword,
		DBName:            getEnv("DB_NAME", "Dnyansons"),
		SandboxDB:         getEnv("SANDBOX_DB_NAME", "Dnyansons_sandbox"),
		SandboxDBUser:     sandboxUser,
		SandboxDBPassword: sandboxPassword,
		PHPBin:            getEnv("PHP_BIN", detectPHP()),
		GoBin:             getEnv("GO_BIN", detectGo()),
		NodeBin:           getEnv("NODE_BIN", detectNode()),
	}
}

// SandboxCredentialsIsolated reports whether the SQL sandbox uses a separate MySQL user from the primary app DB.
func (c Config) SandboxCredentialsIsolated() bool {
	return strings.TrimSpace(c.SandboxDBUser) != "" && c.SandboxDBUser != c.DBUser
}

// DSN builds the MySQL Data Source Name for the primary database (with multiStatements for schema migrations).
func (c Config) DSN(dbName string) string {
	return c.dsnWithCreds(c.DBUser, c.DBPassword, dbName, true)
}

// SandboxDSN builds the MySQL Data Source Name for read-only sandbox queries (with multiStatements disabled).
func (c Config) SandboxDSN(dbName string) string {
	user := strings.TrimSpace(c.SandboxDBUser)
	pass := c.SandboxDBPassword
	if user == "" {
		user = c.DBUser
		pass = c.DBPassword
	}
	return c.dsnWithCreds(user, pass, dbName, false)
}

func (c Config) dsnWithCreds(user, password, dbName string, multiStatements bool) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=%t",
		user,
		password,
		c.DBHost,
		c.DBPort,
		dbName,
		multiStatements,
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseBoolEnv(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func parseCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		trimmed := strings.TrimRight(strings.TrimSpace(part), "/")
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func detectPHP() string {
	candidates := []string{
		`C:\xampp\php\php.exe`,
		`D:\xampp7\php\php.exe`,
		"php",
	}
	for _, path := range candidates {
		if path == "php" {
			return path
		}
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return "php"
}

func detectGo() string {
	candidates := []string{
		`C:\Program Files\Go\bin\go.exe`,
		`C:\Go\bin\go.exe`,
		"go",
	}
	for _, path := range candidates {
		if path == "go" {
			return path
		}
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return "go"
}

func detectNode() string {
	candidates := []string{
		`C:\Program Files\nodejs\node.exe`,
		"node",
	}
	for _, path := range candidates {
		if path == "node" {
			return path
		}
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return "node"
}
