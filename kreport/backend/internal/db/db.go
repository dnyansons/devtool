package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"kreport/internal/models"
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
		`CREATE TABLE IF NOT EXISTS center_profile (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			name TEXT NOT NULL,
			tagline TEXT NOT NULL DEFAULT '',
			owner_name TEXT NOT NULL DEFAULT '',
			phone TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			address TEXT NOT NULL DEFAULT '',
			city TEXT NOT NULL DEFAULT '',
			state TEXT NOT NULL DEFAULT '',
			pincode TEXT NOT NULL DEFAULT '',
			gst_number TEXT NOT NULL DEFAULT '',
			upi_id TEXT NOT NULL DEFAULT '',
			receipt_footer TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			mobile TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'operator',
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS clients (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			client_code TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			mobile TEXT NOT NULL,
			alt_mobile TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			aadhar_number TEXT NOT NULL DEFAULT '',
			pan_number TEXT NOT NULL DEFAULT '',
			dob TEXT NOT NULL DEFAULT '',
			gender TEXT NOT NULL DEFAULT '',
			guardian_name TEXT NOT NULL DEFAULT '',
			occupation TEXT NOT NULL DEFAULT '',
			address TEXT NOT NULL DEFAULT '',
			city TEXT NOT NULL DEFAULT '',
			state TEXT NOT NULL DEFAULT '',
			pincode TEXT NOT NULL DEFAULT '',
			reference_by TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS services (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			service_code TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL,
			category TEXT NOT NULL DEFAULT 'General',
			charges REAL NOT NULL DEFAULT 0,
			gst_pct REAL NOT NULL DEFAULT 0,
			turnaround_days TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS bills (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bill_number TEXT NOT NULL UNIQUE,
			client_id INTEGER NOT NULL REFERENCES clients(id) ON DELETE RESTRICT,
			bill_date TEXT NOT NULL,
			subtotal REAL NOT NULL DEFAULT 0,
			discount_amount REAL NOT NULL DEFAULT 0,
			tax_pct REAL NOT NULL DEFAULT 0,
			tax_amount REAL NOT NULL DEFAULT 0,
			total_amount REAL NOT NULL DEFAULT 0,
			paid_amount REAL NOT NULL DEFAULT 0,
			payment_status TEXT NOT NULL DEFAULT 'unpaid',
			payment_method TEXT NOT NULL DEFAULT '',
			feedback_token TEXT NOT NULL UNIQUE,
			notes TEXT NOT NULL DEFAULT '',
			created_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS data_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			entry_number TEXT NOT NULL UNIQUE,
			entry_date TEXT NOT NULL,
			client_id INTEGER NOT NULL REFERENCES clients(id) ON DELETE RESTRICT,
			service_id INTEGER REFERENCES services(id) ON DELETE SET NULL,
			service_name TEXT NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 1,
			unit_charges REAL NOT NULL DEFAULT 0,
			extra_charges REAL NOT NULL DEFAULT 0,
			total_charges REAL NOT NULL DEFAULT 0,
			reference_no TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			remarks TEXT NOT NULL DEFAULT '',
			bill_id INTEGER REFERENCES bills(id) ON DELETE SET NULL,
			created_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS bill_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bill_id INTEGER NOT NULL REFERENCES bills(id) ON DELETE CASCADE,
			entry_id INTEGER REFERENCES data_entries(id) ON DELETE SET NULL,
			service_id INTEGER REFERENCES services(id) ON DELETE SET NULL,
			description TEXT NOT NULL,
			reference_no TEXT NOT NULL DEFAULT '',
			qty INTEGER NOT NULL DEFAULT 1,
			unit_price REAL NOT NULL DEFAULT 0,
			extra_charge REAL NOT NULL DEFAULT 0,
			line_total REAL NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS feedbacks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			client_id INTEGER REFERENCES clients(id) ON DELETE SET NULL,
			bill_id INTEGER REFERENCES bills(id) ON DELETE SET NULL,
			feedback_token TEXT NOT NULL DEFAULT '',
			client_name TEXT NOT NULL,
			client_mobile TEXT NOT NULL DEFAULT '',
			service_name TEXT NOT NULL DEFAULT '',
			rating INTEGER NOT NULL,
			speed_rating INTEGER NOT NULL DEFAULT 5,
			staff_rating INTEGER NOT NULL DEFAULT 5,
			would_recommend INTEGER NOT NULL DEFAULT 1,
			comments TEXT NOT NULL DEFAULT '',
			source TEXT NOT NULL DEFAULT 'counter',
			status TEXT NOT NULL DEFAULT 'published',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS feedback_links (
			token TEXT PRIMARY KEY,
			client_id INTEGER REFERENCES clients(id) ON DELETE CASCADE,
			bill_id INTEGER REFERENCES bills(id) ON DELETE SET NULL,
			service_name TEXT NOT NULL DEFAULT '',
			submitted INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_clients_name ON clients(name);`,
		`CREATE INDEX IF NOT EXISTS idx_clients_mobile ON clients(mobile);`,
		`CREATE INDEX IF NOT EXISTS idx_clients_aadhar ON clients(aadhar_number);`,
		`CREATE INDEX IF NOT EXISTS idx_entries_date ON data_entries(entry_date DESC, id DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_entries_client ON data_entries(client_id);`,
		`CREATE INDEX IF NOT EXISTS idx_entries_status ON data_entries(status);`,
		`CREATE INDEX IF NOT EXISTS idx_bills_date ON bills(bill_date DESC, id DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_bills_client ON bills(client_id);`,
		`CREATE INDEX IF NOT EXISTS idx_feedbacks_created ON feedbacks(created_at DESC);`,
	}

	for _, s := range stmts {
		if _, err := conn.Exec(s); err != nil {
			return fmt.Errorf("exec migration: %w", err)
		}
	}
	return ensureDefaultCenterProfile(conn)
}

func ensureDefaultCenterProfile(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM center_profile WHERE id = 1`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := FormatTime(time.Now().UTC())
	_, err := conn.Exec(`
		INSERT INTO center_profile (
			id, name, tagline, owner_name, phone, email, address, city, state, pincode, gst_number, upi_id, receipt_footer, updated_at
		) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"KReport Service Kendra",
		"Client Services, Documentation, Reports & Instant Billing",
		"Center Administrator",
		"+91 98200 11223",
		"desk@kreport.in",
		"Office 104, Seva Arcade, MG Road",
		"Pune",
		"Maharashtra",
		"411001",
		"",
		"kreport@okaxis",
		"Thank you for visiting KReport Service Kendra. Please share your feedback!",
		now,
	)
	return err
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

func GetCenterProfile(conn *sql.DB) (models.CenterProfile, error) {
	var p models.CenterProfile
	err := conn.QueryRow(`
		SELECT id, name, tagline, owner_name, phone, email, address, city, state, pincode, gst_number, upi_id, receipt_footer, updated_at
		FROM center_profile WHERE id = 1`,
	).Scan(
		&p.ID, &p.Name, &p.Tagline, &p.OwnerName, &p.Phone, &p.Email,
		&p.Address, &p.City, &p.State, &p.Pincode, &p.GSTNumber, &p.UPIID, &p.ReceiptFooter, &p.UpdatedAt,
	)
	return p, err
}
