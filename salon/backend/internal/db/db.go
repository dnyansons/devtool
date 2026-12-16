package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"salon/internal/models"
)

func Open(dbPath string) (*sql.DB, error) {
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("create db directory: %w", err)
			}
		}
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single connection keeps SQLite writes serial and avoids busy lock errors on Windows.
	conn.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	}
	for _, p := range pragmas {
		if _, err := conn.Exec(p); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("apply pragma %q: %w", p, err)
		}
	}

	if err := Migrate(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("migrate schema: %w", err)
	}

	return conn, nil
}

func Migrate(conn *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS salons (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			slug TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			owner_name TEXT NOT NULL,
			phone TEXT NOT NULL,
			email TEXT NOT NULL,
			address TEXT NOT NULL DEFAULT '',
			city TEXT NOT NULL DEFAULT '',
			state TEXT NOT NULL DEFAULT '',
			pincode TEXT NOT NULL DEFAULT '',
			tagline TEXT NOT NULL DEFAULT '',
			gst_number TEXT NOT NULL DEFAULT '',
			opening_hours TEXT NOT NULL DEFAULT '',
			website TEXT NOT NULL DEFAULT '',
			instagram TEXT NOT NULL DEFAULT '',
			about TEXT NOT NULL DEFAULT '',
			logo_url TEXT NOT NULL DEFAULT '',
			upi_id TEXT NOT NULL DEFAULT '',
			plan_code TEXT NOT NULL DEFAULT 'premium',
			subscription_status TEXT NOT NULL DEFAULT 'trialing',
			trial_started_at TEXT NOT NULL,
			trial_ends_at TEXT NOT NULL,
			current_period_start TEXT,
			current_period_end TEXT,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			email TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'owner',
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			UNIQUE(salon_id, email)
		);`,
		`CREATE TABLE IF NOT EXISTS subscription_payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			plan_code TEXT NOT NULL,
			amount_inr INTEGER NOT NULL,
			payment_method TEXT NOT NULL,
			reference_id TEXT NOT NULL,
			period_start TEXT NOT NULL,
			period_end TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS customers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			phone TEXT NOT NULL,
			email TEXT NOT NULL DEFAULT '',
			gender TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS service_categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			created_at TEXT NOT NULL,
			UNIQUE(salon_id, name)
		);`,
		`CREATE TABLE IF NOT EXISTS services (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			category TEXT NOT NULL,
			duration_min INTEGER NOT NULL DEFAULT 30,
			price_inr REAL NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS staff (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			phone TEXT NOT NULL,
			email TEXT NOT NULL DEFAULT '',
			role TEXT NOT NULL,
			commission_pct REAL NOT NULL DEFAULT 15,
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS appointments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE RESTRICT,
			staff_id INTEGER REFERENCES staff(id) ON DELETE SET NULL,
			appointment_date TEXT NOT NULL,
			start_time TEXT NOT NULL,
			end_time TEXT NOT NULL,
			total_duration_min INTEGER NOT NULL DEFAULT 30,
			estimated_amount REAL NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'scheduled',
			notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS appointment_services (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			appointment_id INTEGER NOT NULL REFERENCES appointments(id) ON DELETE CASCADE,
			service_id INTEGER NOT NULL REFERENCES services(id) ON DELETE RESTRICT,
			service_name TEXT NOT NULL,
			duration_min INTEGER NOT NULL,
			price_inr REAL NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS invoices (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			invoice_number TEXT NOT NULL,
			customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE RESTRICT,
			appointment_id INTEGER REFERENCES appointments(id) ON DELETE SET NULL,
			invoice_date TEXT NOT NULL,
			subtotal REAL NOT NULL DEFAULT 0,
			discount_amount REAL NOT NULL DEFAULT 0,
			tax_pct REAL NOT NULL DEFAULT 0,
			tax_amount REAL NOT NULL DEFAULT 0,
			total_amount REAL NOT NULL DEFAULT 0,
			paid_amount REAL NOT NULL DEFAULT 0,
			payment_status TEXT NOT NULL DEFAULT 'unpaid',
			payment_method TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			UNIQUE(salon_id, invoice_number)
		);`,
		`CREATE TABLE IF NOT EXISTS invoice_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			invoice_id INTEGER NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
			service_id INTEGER REFERENCES services(id) ON DELETE SET NULL,
			staff_id INTEGER REFERENCES staff(id) ON DELETE SET NULL,
			description TEXT NOT NULL,
			qty INTEGER NOT NULL DEFAULT 1,
			unit_price REAL NOT NULL,
			line_total REAL NOT NULL,
			commission_pct REAL NOT NULL DEFAULT 0,
			commission_amount REAL NOT NULL DEFAULT 0
		);`,
		`CREATE INDEX IF NOT EXISTS idx_customers_salon ON customers(salon_id, name);`,
		`CREATE INDEX IF NOT EXISTS idx_service_categories_salon ON service_categories(salon_id, name);`,
		`CREATE INDEX IF NOT EXISTS idx_services_salon ON services(salon_id, category);`,
		`CREATE INDEX IF NOT EXISTS idx_staff_salon ON staff(salon_id, is_active);`,
		`CREATE INDEX IF NOT EXISTS idx_appointments_salon_date ON appointments(salon_id, appointment_date, start_time);`,
		`CREATE INDEX IF NOT EXISTS idx_invoices_salon_date ON invoices(salon_id, invoice_date, payment_status);`,
		`CREATE TABLE IF NOT EXISTS platform_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS subscription_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			salon_id INTEGER NOT NULL REFERENCES salons(id) ON DELETE CASCADE,
			plan_code TEXT NOT NULL,
			amount_inr INTEGER NOT NULL,
			payment_method TEXT NOT NULL,
			reference_id TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			admin_note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			reviewed_at TEXT
		);`,
		`CREATE INDEX IF NOT EXISTS idx_sub_requests_status ON subscription_requests(status, created_at);`,
	}

	for _, s := range stmts {
		if _, err := conn.Exec(s); err != nil {
			return fmt.Errorf("exec migration: %w", err)
		}
	}
	if err := ensureSalonColumns(conn); err != nil {
		return err
	}
	return ensureServiceCategories(conn)
}

func ensureServiceCategories(conn *sql.DB) error {
	now := FormatTime(time.Now().UTC())
	// Seed default Haircut, Facial, Grooming for any salon with zero categories yet.
	rows, err := conn.Query(`
		SELECT s.id FROM salons s
		WHERE NOT EXISTS (SELECT 1 FROM service_categories sc WHERE sc.salon_id = s.id)`)
	if err == nil {
		var salonIDs []int64
		for rows.Next() {
			var id int64
			if rows.Scan(&id) == nil {
				salonIDs = append(salonIDs, id)
			}
		}
		_ = rows.Close()
		for _, sid := range salonIDs {
			for _, cat := range []string{"Haircut", "Facial", "Grooming"} {
				_, _ = conn.Exec(`INSERT OR IGNORE INTO service_categories (salon_id, name, created_at) VALUES (?, ?, ?)`, sid, cat, now)
			}
		}
	}
	// Ensure any custom category already stored on services exists in service_categories.
	_, _ = conn.Exec(`
		INSERT OR IGNORE INTO service_categories (salon_id, name, created_at)
		SELECT DISTINCT salon_id, category, ? FROM services WHERE TRIM(category) != ''`, now)
	return nil
}

func ensureSalonColumns(conn *sql.DB) error {
	existing := make(map[string]bool)
	rows, err := conn.Query(`PRAGMA table_info(salons)`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			existing[name] = true
		}
	}
	_ = rows.Close()

	extras := []struct {
		col string
		def string
	}{
		{"state", "TEXT NOT NULL DEFAULT ''"},
		{"pincode", "TEXT NOT NULL DEFAULT ''"},
		{"tagline", "TEXT NOT NULL DEFAULT ''"},
		{"gst_number", "TEXT NOT NULL DEFAULT ''"},
		{"opening_hours", "TEXT NOT NULL DEFAULT ''"},
		{"website", "TEXT NOT NULL DEFAULT ''"},
		{"instagram", "TEXT NOT NULL DEFAULT ''"},
		{"about", "TEXT NOT NULL DEFAULT ''"},
		{"logo_url", "TEXT NOT NULL DEFAULT ''"},
		{"upi_id", "TEXT NOT NULL DEFAULT ''"},
	}
	for _, ex := range extras {
		if !existing[ex.col] {
			if _, err := conn.Exec(fmt.Sprintf(`ALTER TABLE salons ADD COLUMN %s %s;`, ex.col, ex.def)); err != nil {
				return fmt.Errorf("add salons.%s: %w", ex.col, err)
			}
		}
	}
	// Backfill sample UPI IDs for pre-seeded demo salons when empty.
	_, _ = conn.Exec(`UPDATE salons SET upi_id = 'luxeaura@okaxis' WHERE slug = 'luxe-aura' AND upi_id = ''`)
	_, _ = conn.Exec(`UPDATE salons SET upi_id = 'urbantrim@okaxis' WHERE slug = 'urban-trim' AND upi_id = ''`)
	_, _ = conn.Exec(`UPDATE salons SET upi_id = 'glowgrace@okaxis' WHERE slug = 'glow-grace' AND upi_id = ''`)
	return nil
}

func FormatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func ParseTime(raw string) time.Time {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

const salonSelectCols = `
	id, slug, name, owner_name, phone, email, address, city,
	state, pincode, tagline, gst_number, opening_hours, website, instagram, about, logo_url, upi_id,
	plan_code, subscription_status, trial_started_at, trial_ends_at,
	current_period_start, current_period_end, created_at`

func GetSalonByID(conn *sql.DB, salonID int64) (models.Salon, error) {
	return scanSalon(conn.QueryRow(`SELECT`+salonSelectCols+` FROM salons WHERE id = ?`, salonID))
}

func GetSalonBySlug(conn *sql.DB, slug string) (models.Salon, error) {
	return scanSalon(conn.QueryRow(`SELECT`+salonSelectCols+` FROM salons WHERE LOWER(slug) = LOWER(?)`, slug))
}

func scanSalon(row *sql.Row) (models.Salon, error) {
	var s models.Salon
	var trialStart, trialEnd, createdAt string
	var periodStart, periodEnd sql.NullString

	err := row.Scan(
		&s.ID, &s.Slug, &s.Name, &s.OwnerName, &s.Phone, &s.Email, &s.Address, &s.City,
		&s.State, &s.Pincode, &s.Tagline, &s.GSTNumber, &s.OpeningHours, &s.Website, &s.Instagram, &s.About, &s.LogoURL, &s.UPIID,
		&s.PlanCode, &s.SubscriptionStatus, &trialStart, &trialEnd,
		&periodStart, &periodEnd, &createdAt,
	)
	if err != nil {
		return s, err
	}

	s.TrialStartedAt = ParseTime(trialStart)
	s.TrialEndsAt = ParseTime(trialEnd)
	s.CreatedAt = ParseTime(createdAt)

	if periodStart.Valid && periodStart.String != "" {
		t := ParseTime(periodStart.String)
		s.CurrentPeriodStart = &t
	}
	if periodEnd.Valid && periodEnd.String != "" {
		t := ParseTime(periodEnd.String)
		s.CurrentPeriodEnd = &t
	}
	return s, nil
}

func GetPlatformCollectionSettings(conn *sql.DB) models.PlatformCollectionSettings {
	cfg := models.PlatformCollectionSettings{
		UPIID:          strings.TrimSpace(os.Getenv("DNYANSONS_UPI_ID")),
		UPIName:        strings.TrimSpace(os.Getenv("DNYANSONS_UPI_NAME")),
		BankDetails:    strings.TrimSpace(os.Getenv("DNYANSONS_BANK_DETAILS")),
		WhatsAppNumber: strings.TrimSpace(os.Getenv("DNYANSONS_WHATSAPP")),
	}
	if cfg.UPIName == "" {
		cfg.UPIName = "DnyansonsDesk"
	}
	if cfg.WhatsAppNumber == "" {
		cfg.WhatsAppNumber = "918459504084"
	}

	rows, err := conn.Query(`SELECT key, value FROM platform_settings`)
	if err != nil {
		return cfg
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if rows.Scan(&k, &v) != nil {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "upi_id":
			cfg.UPIID = v
		case "upi_name":
			if v != "" {
				cfg.UPIName = v
			}
		case "bank_details":
			cfg.BankDetails = v
		case "whatsapp_number":
			if v != "" {
				cfg.WhatsAppNumber = v
			}
		}
	}
	return cfg
}

func SavePlatformCollectionSettings(conn *sql.DB, cfg models.PlatformCollectionSettings, now time.Time) error {
	ts := FormatTime(now)
	pairs := []struct {
		k string
		v string
	}{
		{"upi_id", strings.TrimSpace(cfg.UPIID)},
		{"upi_name", strings.TrimSpace(cfg.UPIName)},
		{"bank_details", strings.TrimSpace(cfg.BankDetails)},
		{"whatsapp_number", strings.TrimSpace(cfg.WhatsAppNumber)},
	}
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, p := range pairs {
		if _, err := tx.Exec(`
			INSERT INTO platform_settings (key, value, updated_at)
			VALUES (?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			p.k, p.v, ts,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

