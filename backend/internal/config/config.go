package config

import (
	"fmt"
	"os"
)

// Config holds server, database, and runtime tool paths.
type Config struct {
	Port            string
	UnixSocket      string
	DistDir         string
	CanonicalOrigin string
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	SandboxDB       string
	PHPBin          string
	GoBin           string
	NodeBin         string
}

// Load reads configuration from environment variables with sensible local defaults.
func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8080"),
		UnixSocket:      getEnv("UNIX_SOCKET", ""),
		DistDir:         getEnv("DIST_DIR", ""),
		CanonicalOrigin: getEnv("CANONICAL_ORIGIN", ""),
		DBHost:          getEnv("DB_HOST", "127.0.0.1"),
		DBPort:          getEnv("DB_PORT", "3306"),
		DBUser:          getEnv("DB_USER", "root"),
		DBPassword:      getEnv("DB_PASSWORD", ""),
		DBName:          getEnv("DB_NAME", "Dnyansons"),
		SandboxDB:       getEnv("SANDBOX_DB_NAME", "Dnyansons_sandbox"),
		PHPBin:          getEnv("PHP_BIN", detectPHP()),
		GoBin:           getEnv("GO_BIN", detectGo()),
		NodeBin:         getEnv("NODE_BIN", detectNode()),
	}
}

// DSN builds the MySQL Data Source Name for the target database.
func (c Config) DSN(dbName string) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		dbName,
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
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
