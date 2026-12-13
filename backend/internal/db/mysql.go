package db

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"Dnyansons/internal/config"
	_ "github.com/go-sql-driver/mysql"
)

// Connect initializes MySQL connections for the primary app DB and SQL sandbox DB,
// ensures schemas exist, and prepares sandbox sample tables.
func Connect(cfg config.Config) (*sql.DB, *sql.DB, error) {
	if !cfg.SandboxCredentialsIsolated() {
		log.Printf("warning: SANDBOX_DB_USER matches DB_USER; configure a dedicated SELECT-only MySQL user for %s in production", cfg.SandboxDB)
	}
	if cfg.CodeRunnerMode == "local" {
		log.Printf("warning: CODE_RUNNER_MODE=local executes user Go/PHP/Node code directly on host; use docker or disabled in production")
	}

	appDB, appErr := openAndPing(cfg.DSN(cfg.DBName))
	sandboxDB, sandboxErr := openAndPing(cfg.SandboxDSN(cfg.SandboxDB))

	// Fall back to bootstrap creation for local environments where databases do not exist yet.
	if appErr != nil || sandboxErr != nil {
		if appDB != nil {
			_ = appDB.Close()
		}
		if sandboxDB != nil {
			_ = sandboxDB.Close()
		}
		if err := ensureDatabasesExist(cfg); err != nil {
			return nil, nil, err
		}
		var err error
		appDB, err = openAndPing(cfg.DSN(cfg.DBName))
		if err != nil {
			return nil, nil, fmt.Errorf("open app db: %w", err)
		}
		sandboxDB, err = openAndPing(cfg.SandboxDSN(cfg.SandboxDB))
		if err != nil {
			_ = appDB.Close()
			return nil, nil, fmt.Errorf("open sandbox db: %w", err)
		}
	}

	configurePool(appDB)
	if err := migrateAppSchema(appDB); err != nil {
		_ = appDB.Close()
		_ = sandboxDB.Close()
		return nil, nil, fmt.Errorf("migrate app schema: %w", err)
	}

	// Seed sandbox tables using a temporary multi-statement connection, keeping runtime sandboxDB single-statement only.
	if seedConn, err := openAndPing(cfg.DSN(cfg.SandboxDB)); err == nil {
		if seedErr := seedSandboxSchema(seedConn); seedErr != nil {
			log.Printf("warning: sandbox schema seed failed: %v", seedErr)
		}
		_ = seedConn.Close()
	} else {
		log.Printf("warning: sandbox seed connection failed: %v", err)
	}

	configurePool(sandboxDB)
	return appDB, sandboxDB, nil
}

func openAndPing(dsn string) (*sql.DB, error) {
	d, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := d.Ping(); err != nil {
		_ = d.Close()
		return nil, err
	}
	return d, nil
}

func quoteMySQLIdent(ident string) string {
	return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
}

func ensureDatabasesExist(cfg config.Config) error {
	bootstrapDB, err := sql.Open("mysql", cfg.DSN(""))
	if err != nil {
		return fmt.Errorf("open bootstrap mysql: %w", err)
	}
	defer bootstrapDB.Close()

	if err := bootstrapDB.Ping(); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}

	if _, err := bootstrapDB.Exec(fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS %s CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		quoteMySQLIdent(cfg.DBName),
	)); err != nil {
		return fmt.Errorf("create database %s: %w", cfg.DBName, err)
	}

	if _, err := bootstrapDB.Exec(fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS %s CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		quoteMySQLIdent(cfg.SandboxDB),
	)); err != nil {
		return fmt.Errorf("create sandbox database %s: %w", cfg.SandboxDB, err)
	}
	return nil
}

func configurePool(d *sql.DB) {
	d.SetMaxOpenConns(20)
	d.SetMaxIdleConns(5)
	d.SetConnMaxLifetime(5 * time.Minute)
}

func migrateAppSchema(d *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS interview_questions (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	slug VARCHAR(120) NOT NULL UNIQUE,
	category VARCHAR(40) NOT NULL,
	title VARCHAR(255) NOT NULL,
	difficulty VARCHAR(20) NOT NULL DEFAULT 'medium',
	language VARCHAR(30) NOT NULL DEFAULT 'go',
	tags_json JSON NOT NULL,
	summary TEXT NOT NULL,
	prompt MEDIUMTEXT NOT NULL,
	code_snippet MEDIUMTEXT NOT NULL,
	options_json JSON NOT NULL,
	correct_option VARCHAR(40) NOT NULL DEFAULT '',
	starter_code MEDIUMTEXT NOT NULL,
	solution_code MEDIUMTEXT NOT NULL,
	expected_output MEDIUMTEXT NOT NULL,
	explanation MEDIUMTEXT NOT NULL,
	hints_json JSON NOT NULL,
	test_cases_json JSON NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_category (category),
	INDEX idx_difficulty (difficulty)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_progress (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	session_key VARCHAR(120) NOT NULL,
	question_id BIGINT NOT NULL,
	status VARCHAR(20) NOT NULL DEFAULT 'unsolved',
	bookmarked TINYINT(1) NOT NULL DEFAULT 0,
	user_code MEDIUMTEXT NOT NULL,
	notes TEXT NOT NULL,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	UNIQUE KEY uq_session_question (session_key, question_id),
	CONSTRAINT fk_progress_question FOREIGN KEY (question_id) REFERENCES interview_questions(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS tool_snippets (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	session_key VARCHAR(120) NOT NULL,
	tool_slug VARCHAR(50) NOT NULL,
	title VARCHAR(180) NOT NULL,
	input_payload MEDIUMTEXT NOT NULL,
	config_json JSON NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_session_tool (session_key, tool_slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS tech_comparisons (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	slug VARCHAR(140) NOT NULL UNIQUE,
	title VARCHAR(255) NOT NULL,
	category VARCHAR(60) NOT NULL,
	left_name VARCHAR(80) NOT NULL,
	right_name VARCHAR(80) NOT NULL,
	summary TEXT NOT NULL,
	verdict TEXT NOT NULL,
	left_code MEDIUMTEXT NOT NULL,
	right_code MEDIUMTEXT NOT NULL,
	code_language VARCHAR(30) NOT NULL DEFAULT 'text',
	rows_json JSON NOT NULL,
	choose_left_json JSON NOT NULL,
	choose_right_json JSON NOT NULL,
	tags_json JSON NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_cmp_category (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS contact_inquiries (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	session_key VARCHAR(120) NOT NULL DEFAULT '',
	name VARCHAR(120) NOT NULL,
	email VARCHAR(180) NOT NULL,
	company VARCHAR(160) NOT NULL DEFAULT '',
	service VARCHAR(120) NOT NULL,
	tech_stack VARCHAR(120) NOT NULL DEFAULT '',
	budget VARCHAR(80) NOT NULL DEFAULT '',
	message TEXT NOT NULL,
	status VARCHAR(30) NOT NULL DEFAULT 'new',
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_contact_created (created_at),
	INDEX idx_contact_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS study_guides (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	slug VARCHAR(140) NOT NULL UNIQUE,
	title VARCHAR(255) NOT NULL,
	stack VARCHAR(50) NOT NULL,
	level VARCHAR(30) NOT NULL DEFAULT 'core',
	read_minutes INT NOT NULL DEFAULT 8,
	summary TEXT NOT NULL,
	sections_json JSON NOT NULL,
	cheatsheet_json JSON NOT NULL,
	tags_json JSON NOT NULL,
	interview_category VARCHAR(50) NOT NULL DEFAULT '',
	related_tool_id VARCHAR(50) NOT NULL DEFAULT '',
	related_comparison VARCHAR(140) NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_study_stack (stack)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS site_analytics (
	id BIGINT AUTO_INCREMENT PRIMARY KEY,
	session_key VARCHAR(120) NOT NULL DEFAULT '',
	event_type VARCHAR(40) NOT NULL DEFAULT 'pageview',
	path VARCHAR(255) NOT NULL,
	title VARCHAR(255) NOT NULL DEFAULT '',
	referrer VARCHAR(255) NOT NULL DEFAULT '',
	meta_json JSON NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_analytics_created (created_at),
	INDEX idx_analytics_path (path),
	INDEX idx_analytics_type (event_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
	_, err := d.Exec(schema)
	return err
}

func seedSandboxSchema(d *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS departments (
	id INT PRIMARY KEY,
	name VARCHAR(80) NOT NULL
);

CREATE TABLE IF NOT EXISTS employees (
	id INT PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	department_id INT NOT NULL,
	salary INT NOT NULL,
	manager_id INT NULL,
	hired_at DATE NOT NULL
);

CREATE TABLE IF NOT EXISTS customers (
	id INT PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	email VARCHAR(120) NOT NULL,
	tier VARCHAR(20) NOT NULL
);

CREATE TABLE IF NOT EXISTS orders (
	id INT PRIMARY KEY,
	customer_id INT NOT NULL,
	amount DECIMAL(10,2) NOT NULL,
	status VARCHAR(20) NOT NULL,
	created_at DATE NOT NULL
);

INSERT IGNORE INTO departments (id, name) VALUES
	(1, 'Engineering'),
	(2, 'Platform'),
	(3, 'Product');

INSERT IGNORE INTO employees (id, name, department_id, salary, manager_id, hired_at) VALUES
	(1, 'Alice Chen', 1, 145000, NULL, '2021-03-15'),
	(2, 'Bob Patel', 1, 132000, 1, '2022-06-01'),
	(3, 'Carol Diaz', 1, 132000, 1, '2023-01-10'),
	(4, 'David Kim', 2, 128000, NULL, '2021-11-20'),
	(5, 'Eva Novak', 2, 118000, 4, '2024-02-14'),
	(6, 'Frank Ortiz', 3, 110000, NULL, '2022-09-05'),
	(7, 'Grace Liu', 3, 102000, 6, '2024-07-01');

INSERT IGNORE INTO customers (id, name, email, tier) VALUES
	(1, 'Acme Corp', 'ops@acme.io', 'enterprise'),
	(2, 'BrightLabs', 'dev@brightlabs.dev', 'pro'),
	(3, 'CloudNine', 'team@cloudnine.app', 'pro'),
	(4, 'DeltaSoft', 'hello@deltasoft.co', 'free');

INSERT IGNORE INTO orders (id, customer_id, amount, status, created_at) VALUES
	(101, 1, 1200.00, 'paid', '2026-01-10'),
	(102, 1, 850.00, 'paid', '2026-02-15'),
	(103, 2, 420.00, 'paid', '2026-02-18'),
	(104, 2, 190.00, 'refunded', '2026-03-01'),
	(105, 3, 640.00, 'paid', '2026-03-12'),
	(106, 1, 1500.00, 'paid', '2026-04-02');
`
	_, err := d.Exec(schema)
	return err
}
