package seed

import "Dnyansons/internal/models"

func additionalGoStudyGuides() []models.StudyGuide {
	return []models.StudyGuide{
		{
			Slug:              "go-interfaces-slices-maps-memory",
			Title:             "Go Internals: Slices, Maps, Interfaces, Generics & Escape Analysis",
			Stack:             "go",
			Level:             "intermediate",
			ReadMinutes:       14,
			Summary:           "Understand Go's runtime memory layouts: slice header aliasing, full-slice expressions, map bucket mechanics, iface vs eface, type constraints, and stack vs heap allocation.",
			InterviewCategory: "go",
			RelatedToolID:     "json-to-code",
			RelatedComparison: "go-vs-php",
			Tags:              []string{"Go", "Slices", "Maps", "Interfaces", "Generics", "Memory"},
			Sections: []models.StudySection{
				{
					Heading: "1. Slice Headers, Capacity Doubling & Backing-Array Aliasing",
					Body: "A Go slice is a tiny 24-byte value descriptor (`reflect.SliceHeader`: **Data pointer**, **Len**, **Cap**). Passing a slice by value copies only that 24-byte header—the underlying array is still shared.\n" +
						"- Calling `append` while `len < cap` mutates the backing array in place and can silently overwrite elements seen by another slice sharing that array.\n" +
						"- Use a **3-index full slice expression** `sub := s[:2:2]` (`cap == len`) to force the next `append` onto a fresh backing array.",
					CodeSnippet: `base := []int{10, 20, 30, 40}
// Safe: cap is clamped to 2, so append allocates a separate array
safe := base[:2:2]
safe = append(safe, 999)
// base stays [10, 20, 30, 40]; safe is [10, 20, 999]

// Preallocate exact capacity to avoid repeated reallocations + copies
out := make([]string, 0, len(base))`,
					Language:    "go",
					KeyTakeaway: "Clamp capacity with `s[low:high:high]` when handing sub-slices to callers that might call `append`.",
				},
				{
					Heading: "2. Map Internals, Random Iteration & Concurrency Rules",
					Body: "Go maps compile to pointers to `runtime.hmap` hash tables backed by buckets holding up to 8 key/value slots.\n" +
						"- **Nil maps**: Reading from a `nil` map returns the zero value safely, whereas **writing to a nil map panics** immediately.\n" +
						"- **Randomized iteration**: Map iteration deliberately starts at a random bucket offset—never rely on key insertion order; sort keys explicitly instead.\n" +
						"- **Bucket memory retention**: Deleting keys clears entries inside buckets without shrinking already allocated bucket arrays; copy surviving entries to a new map if memory shrinks dramatically.",
					CodeSnippet: `// Always initialize before writing
counts := make(map[string]int, 64)
counts["orders"]++

// Deterministic output: sort keys before iterating
keys := make([]string, 0, len(counts))
for k := range counts {
	keys = append(keys, k)
}
sort.Strings(keys)`,
					Language:    "go",
					KeyTakeaway: "Maps are reference descriptors without built-in locks: initialize with capacity hints and guard shared writes with `sync.RWMutex`.",
				},
				{
					Heading: "3. Interface Internals (eface vs iface) & Consumer Design",
					Body: "At runtime, Go distinguishes empty interfaces (`any` / `eface`: type pointer + data pointer) from non-empty interfaces (`iface`: `itab` method table + data pointer).\n" +
						"- **Keep interfaces small and consumer-owned**: Define 1–2 method interfaces (`io.Reader`, `Store`) in the consuming package, not giant 15-method interfaces in the implementation package.\n" +
						"- **Watch value vs pointer method sets**: A pointer receiver `*Repo` implements `Repo` ONLY for pointer values, whereas a value receiver works for both values and pointers.\n" +
						"- **Avoid typed-nil interfaces**: Return concrete `nil` explicitly for `error` rather than returning an untyped concrete pointer variable.",
					CodeSnippet: `// Consumer package declares minimal interface it needs
type UserFinder interface {
	FindByID(ctx context.Context, id int64) (*User, error)
}

// Return explicit nil instead of var customErr *AppError
func Check(id int64) error {
	if id <= 0 {
		return &AppError{Code: "INVALID_ID"}
	}
	return nil
}`,
					Language:    "go",
					KeyTakeaway: "Accept minimal interfaces, return concrete structs (`return nil` explicitly for `error`).",
				},
				{
					Heading: "4. Type Parameters & Generics Without Over-Abstraction",
					Body: "Go 1.18+ generics replace repetitive container helpers and type assertions without sacrificing compile-time safety.\n" +
						"- Use `comparable` when keys go into a map or need `==` / `!=` checks.\n" +
						"- Use tilde constraints (`~int | ~string`) so custom defined types (`type UserID int64`) also satisfy the constraint.\n" +
						"- Keep interfaces when runtime polymorphism/mocking is the goal; use generics when algorithm logic is identical across concrete types.",
					CodeSnippet: `type ID interface {
	~int64 | ~string
}

func IndexBy[T any, K comparable](items []T, keyFn func(T) K) map[K]T {
	m := make(map[K]T, len(items))
	for _, item := range items {
		m[keyFn(item)] = item
	}
	return m
}`,
					Language:    "go",
					KeyTakeaway: "Use generics for shared data structures and slice/map helpers; keep interfaces for behavioral abstraction.",
				},
				{
					Heading: "5. Stack vs Heap Escape Analysis & GC Pressure",
					Body: "Every heap allocation eventually becomes work for Go's garbage collector. The compiler decides at compile time via escape analysis (`go build -gcflags='-m'`) whether a variable lives cheaply on a goroutine's stack or escapes to the heap.\n" +
						"- **Common causes of heap escapes**: Returning pointers to large/unknown-lifetime locals (though small value structs often stay stack-friendly), storing values inside interface parameters (`fmt.Println`, `any`), or capturing variables in spawned goroutines.\n" +
						"- **Practical optimization**: Pass small structs by value, reuse scratch buffers with `sync.Pool` only for hot allocations proven by `pprof`, and append into preallocated slices (`make([]T, 0, n)`).",
					CodeSnippet: `// Inspect compiler escape decisions locally:
// go test -bench=. -benchmem
// go build -gcflags="-m=2" ./...

// Prefer pre-sized strings.Builder over + concatenation in loops
var b strings.Builder
b.Grow(256)
for _, part := range parts {
	b.WriteString(part)
}`,
					Language:    "go",
					KeyTakeaway: "Measure allocations with `go test -bench=. -benchmem` and inspect escapes with `-gcflags='-m'` before micro-optimizing.",
				},
			},
			Cheatsheet: []string{
				"Slice copies share the underlying array until append exceeds cap; use s[a:b:b] to isolate appends.",
				"Preallocate slices and maps (make([]T, 0, n), make(map[K]V, n)) on hot code paths.",
				"Never rely on Go map iteration order; sort keys explicitly before serializing or printing.",
				"Always initialize maps with make() or composite literals before writing keys.",
				"An interface is == nil only when BOTH dynamic type and dynamic pointer are nil.",
				"Use ~T union constraints in generics so named domain types satisfy the type constraint.",
				"Use strings.Builder with Grow() when assembling dynamic strings inside loops.",
			},
		},
		{
			Slug:              "go-database-sql-and-mysql",
			Title:             "Go database/sql & MySQL: Connection Pools, Tx Safety & Null Handling",
			Stack:             "go",
			Level:             "intermediate",
			ReadMinutes:       13,
			Summary:           "Production guide to Go's sql.DB pool tuning, QueryContext timeouts, closing rows without leaks, transaction wrappers, sql.Null types, and avoiding N+1 queries.",
			InterviewCategory: "go",
			RelatedToolID:     "sql",
			RelatedComparison: "mysql-vs-postgresql",
			Tags:              []string{"Go", "MySQL", "database/sql", "Transactions", "Connection Pool"},
			Sections: []models.StudySection{
				{
					Heading: "1. Tuning sql.DB Connection Pools for MySQL",
					Body: "`*sql.DB` is **not** a single connection—it is a concurrency-safe pool manager. Opening a fresh `sql.Open()` per HTTP request causes TCP exhaustion and latency spikes.\n" +
						"- **`SetMaxOpenConns(n)`**: Caps concurrent connections to MySQL (e.g., 25–50 per service instance, staying safely under MySQL `max_connections`).\n" +
						"- **`SetMaxIdleConns(n)`**: Keeps warm connections ready to reuse instead of redialing TLS/auth on every spike (usually 50–100% of `MaxOpenConns`).\n" +
						"- **`SetConnMaxLifetime` & `SetConnMaxIdleTime`**: Rotates connections before MySQL's `wait_timeout` drops them silently.",
					CodeSnippet: `db, err := sql.Open("mysql", dsn)
if err != nil {
	return nil, fmt.Errorf("open mysql: %w", err)
}
db.SetMaxOpenConns(30)
db.SetMaxIdleConns(15)
db.SetConnMaxLifetime(5 * time.Minute)
db.SetConnMaxIdleTime(2 * time.Minute)

ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()
if err := db.PingContext(ctx); err != nil {
	return nil, fmt.Errorf("ping mysql: %w", err)
}`,
					Language:    "go",
					KeyTakeaway: "Instantiate `sql.DB` once at startup, verify with `PingContext`, and align `ConnMaxLifetime` below MySQL's `wait_timeout`.",
				},
				{
					Heading: "2. QueryContext, Defer rows.Close() & Checking rows.Err()",
					Body: "Every open `*sql.Rows` holds an active MySQL connection from your pool until fully read or explicitly closed.\n" +
						"- Always pass request `ctx` (`QueryContext`, `QueryRowContext`, `ExecContext`) so cancelled HTTP requests abort slow DB queries.\n" +
						"- Call `defer rows.Close()` right after checking `err != nil`.\n" +
						"- **Always check `rows.Err()`** after the `for rows.Next()` loop—mid-stream network timeouts return `false` from `Next()` and hide the error inside `rows.Err()`!",
					CodeSnippet: `rows, err := db.QueryContext(ctx,
	"SELECT id, title FROM articles WHERE status = ? ORDER BY id DESC LIMIT ?",
	"published", 20,
)
if err != nil {
	return nil, fmt.Errorf("query articles: %w", err)
}
defer rows.Close()

var out []Article
for rows.Next() {
	var a Article
	if err := rows.Scan(&a.ID, &a.Title); err != nil {
		return nil, fmt.Errorf("scan article: %w", err)
	}
	out = append(out, a)
}
if err := rows.Err(); err != nil {
	return nil, fmt.Errorf("iterate articles: %w", err)
}`,
					Language:    "go",
					KeyTakeaway: "Missing `defer rows.Close()` exhausts the connection pool; missing `rows.Err()` silently drops truncated result errors.",
				},
				{
					Heading: "3. Bulletproof Transaction Helper Pattern",
					Body: "Raw `tx.Begin`, `tx.Rollback`, and `tx.Commit` boilerplate often leaks uncommitted transactions on early error returns or panics.\n" +
						"- Write a reusable `WithTx(ctx, db, fn)` helper that starts `BeginTx`, defers `tx.Rollback()` (safe no-op if `Commit()` already ran), recovers panics before re-panicking, and commits only on `nil` error.\n" +
						"- Distinguish `sql.ErrNoRows` with `errors.Is(err, sql.ErrNoRows)` cleanly so expected 404 lookups don't masquerade as 500 outages.",
					CodeSnippet: `func WithTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()
	return fn(tx)
}`,
					Language:    "go",
					KeyTakeaway: "Centralize `BeginTx` / `Rollback` / `Commit` in one helper so no error path or panic leaves locks dangling in MySQL.",
				},
				{
					Heading: "4. Handling Nullable Columns & Timestamp Parsing (`parseTime=true`)",
					Body: "Scanning a SQL `NULL` into a Go `string` or `int64` fails at runtime with `converting NULL to string is unsupported`.\n" +
						"- For Go's MySQL driver (`go-sql-driver/mysql`), always include `parseTime=true&loc=UTC&charset=utf8mb4` in your DSN so `DATETIME`/`TIMESTAMP` columns map directly to `time.Time`.\n" +
						"- Use `sql.NullString` / `sql.NullTime` / pointer fields or SQL `COALESCE(col, '')` cleanly.",
					CodeSnippet: `// Preferred DSN options for MySQL 8 / MariaDB
dsn := "user:pass@tcp(127.0.0.1:3306)/app_db?parseTime=true&loc=UTC&charset=utf8mb4&timeout=5s&readTimeout=10s"

var notes sql.NullString
var shippedAt sql.NullTime
err := db.QueryRowContext(ctx, "SELECT notes, shipped_at FROM orders WHERE id = ?", orderID).Scan(&notes, &shippedAt)
if errors.Is(err, sql.ErrNoRows) {
	return nil, ErrNotFound
}`,
					Language:    "go",
					KeyTakeaway: "Always set `parseTime=true&charset=utf8mb4` plus dial/read/write timeouts in your MySQL DSN.",
				},
				{
					Heading: "5. Eliminating N+1 Queries & Safe Batch Inserts",
					Body: "Looping over 100 orders and firing 100 `SELECT * FROM order_items WHERE order_id = ?` queries kills API p99 latency.\n" +
						"- Fetch parent rows first, collect IDs, and fetch children in **one `WHERE order_id IN (?, ?, ...)` query** (building placeholders dynamically, never string-concatenating values!).\n" +
						"- Group child items into a `map[int64][]OrderItem` in Go in microseconds.",
					CodeSnippet: `func buildPlaceholders(n int) string {
	return strings.TrimRight(strings.Repeat("?,", n), ",")
}

// Fetch child rows in 1 round-trip instead of N:
// query := "SELECT order_id, sku, qty FROM order_items WHERE order_id IN (" + buildPlaceholders(len(ids)) + ")"
// rows, err := db.QueryContext(ctx, query, args...)`,
					Language:    "go",
					KeyTakeaway: "Parameterize dynamically generated `IN (?,?,?)` placeholders instead of issuing N+1 per-row DB queries.",
				},
			},
			Cheatsheet: []string{
				"Set MaxOpenConns, MaxIdleConns, ConnMaxLifetime, and ConnMaxIdleTime on every sql.DB.",
				"Never pass user strings into fmt.Sprintf SQL statements—always use ? placeholders.",
				"Always pair db.QueryContext() with defer rows.Close() and check rows.Err() after looping.",
				"Check errors.Is(err, sql.ErrNoRows) on QueryRowContext lookups to separate 404 from 500.",
				"Include parseTime=true&charset=utf8mb4&timeout=5s&readTimeout=10s in MySQL DSN strings.",
				"Use READ COMMITTED + deterministic lock order for high-throughput OLTP MySQL transactions.",
				"Replace N+1 query loops with a single batched WHERE id IN (...) lookup.",
			},
		},
		{
			Slug:              "go-testing-benchmarks-and-services",
			Title:             "Go Production Services: Table Tests, Benchmarks, slog & Graceful Shutdown",
			Stack:             "go",
			Level:             "core",
			ReadMinutes:       12,
			Summary:           "Write clean table-driven tests and HTTP handler tests, run memory benchmarks, adopt structured logging with log/slog, and drain live traffic cleanly on shutdown.",
			InterviewCategory: "coding_challenge",
			RelatedToolID:     "diff",
			RelatedComparison: "mutex-vs-channels-go",
			Tags:              []string{"Go", "Testing", "Benchmarks", "slog", "Graceful Shutdown"},
			Sections: []models.StudySection{
				{
					Heading: "1. Table-Driven Tests, t.Helper() & Parallel Subtests",
					Body: "Idiomatic Go tests put input cases into a slice of anonymous structs and run each case with `t.Run(tc.name, ...)` so failures report exact test-case names.\n" +
						"- Call `t.Helper()` inside custom assertion helpers so Go prints the **caller's line number** rather than the helper line.\n" +
						"- When using `t.Parallel()` inside a `for _, tc := range tests` loop (especially before Go 1.22 loop-var changes), shadow `tc := tc` before `t.Run`.",
					CodeSnippet: `func TestSlugify(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"spaces", "Go Concurrency", "go-concurrency"},
		{"symbols", "MySQL 8+ Tuning!", "mysql-8-tuning"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Slugify(tc.in); got != tc.want {
				t.Fatalf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}`,
					Language:    "go",
					KeyTakeaway: "Use `t.Run` table tests + `t.Helper()` + `go test -race ./...` as your daily test baseline.",
				},
				{
					Heading: "2. Testing HTTP Handlers Fast with net/http/httptest",
					Body: "You don't need to bind a real TCP port in unit tests to verify middleware, status codes, CORS headers, or JSON responses.\n" +
						"- Construct requests with `httptest.NewRequest(method, target, body)` and capture responses with `httptest.NewRecorder()`.\n" +
						"- Pass your full `buildHandler(...)` router so routing, rate limits, and validation run end-to-end in microseconds.",
					CodeSnippet: `req := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(` + "`" + `{"name":"A"}` + "`" + `))
rec := httptest.NewRecorder()
handler.ServeHTTP(rec, req)

if rec.Code != http.StatusBadRequest {
	t.Fatalf("status = %d, want 400", rec.Code)
}`,
					Language:    "go",
					KeyTakeaway: "Test your full `http.Handler` chain with `httptest.NewRecorder()`—fast, deterministic, and port-free.",
				},
				{
					Heading: "3. Writing Reliable Benchmarks with testing.B",
					Body: "Go's built-in profiler and benchmark runner eliminate guesswork.\n" +
						"- Always assign the benchmarked return value to a package-level sink variable so the Go compiler doesn't optimize away dead code.\n" +
						"- Add `b.ReportAllocs()` or run `go test -bench=. -benchmem` to inspect `B/op` and `allocs/op` alongside nanoseconds.",
					CodeSnippet: `var sink string

func BenchmarkFormatJSON(b *testing.B) {
	b.ReportAllocs()
	payload := []byte(` + "`" + `{"a":1,"b":"hello"}` + "`" + `)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = formatCompact(payload)
	}
}`,
					Language:    "go",
					KeyTakeaway: "Track `allocs/op` via `-benchmem`—reducing allocations often cuts p99 latency more than micro-tweaking CPU ops.",
				},
				{
					Heading: "4. Structured Logging with log/slog & Request Correlation",
					Body: "Unstructured `fmt.Println` logs are nearly impossible to filter under load.\n" +
						"- Go 1.21+'s standard library `log/slog` emits structured JSON or key-value logs with zero external dependencies.\n" +
						"- Attach `request_id`, HTTP method, route path, status code, and latency duration once in middleware—never log secrets, passwords, or raw JWTs.",
					CodeSnippet: `logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))

logger.Info("http_request",
	slog.String("method", r.Method),
	slog.String("path", r.URL.Path),
	slog.Int("status", status),
	slog.Duration("duration", time.Since(start)),
)`,
					Language:    "go",
					KeyTakeaway: "Use `log/slog` structured attributes for grep/CloudWatch/Loki querying without logging PII or secrets.",
				},
				{
					Heading: "5. Graceful Shutdown with signal.NotifyContext",
					Body: "Killing a server mid-request drops in-flight DB transactions and returns `502 Bad Gateway` to users during deployments.\n" +
						"- Listen for `os.Interrupt` and `syscall.SIGTERM` via `signal.NotifyContext`.\n" +
						"- Stop accepting new sockets and wait up to a bounded grace window via `srv.Shutdown(shutdownCtx)` before closing `db.Close()`.",
					CodeSnippet: `sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

<-sigCtx.Done()
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := srv.Shutdown(shutdownCtx); err != nil {
	log.Printf("forced shutdown: %v", err)
}`,
					Language:    "go",
					KeyTakeaway: "Drain live HTTP requests cleanly with `srv.Shutdown(ctx)` before calling `db.Close()`.",
				},
			},
			Cheatsheet: []string{
				"Always execute go test -race ./... in CI before deploying Go concurrent services.",
				"Call t.Helper() inside test assertion utilities for accurate line failure traces.",
				"Use httptest.NewRequest + NewRecorder to test middleware, CORS, status codes, and JSON together.",
				"Store benchmark outputs in a package-level sink variable so dead-code elimination can't skew results.",
				"Use log/slog JSON output in production and omit secrets/Authorization headers from logs.",
				"Use signal.NotifyContext + srv.Shutdown(timeoutCtx) for zero-downtime restarts.",
			},
		},
	}
}

func additionalMySQLStudyGuides() []models.StudyGuide {
	return []models.StudyGuide{
		{
			Slug:              "mysql-innodb-mvcc-locking-deadlocks",
			Title:             "MySQL InnoDB Deep Dive: Clustered Indexes, MVCC, Locks & Deadlocks",
			Stack:             "sql",
			Level:             "advanced",
			ReadMinutes:       15,
			Summary:           "Master how InnoDB physically stores rows in clustered B+Trees, serves non-blocking reads via MVCC undo logs, enforces Next-Key locks, and prevents deadlocks.",
			InterviewCategory: "sql",
			RelatedToolID:     "uuid-password",
			RelatedComparison: "mysql-vs-postgresql",
			Tags:              []string{"MySQL", "InnoDB", "MVCC", "Deadlocks", "Locks", "Primary Key"},
			Sections: []models.StudySection{
				{
					Heading: "1. Clustered Index Design & Why Random UUID v4 Hurts Writes",
					Body: "Unlike heap-stored tables, every InnoDB table is **physically stored inside its Primary Key B+Tree** (the clustered index).\n" +
						"- **Every secondary index leaf stores the Primary Key value**—if your `PRIMARY KEY` is 36-byte `CHAR(36)` `UUID`, every secondary index inflates dramatically.\n" +
						"- Inserting random `UUID v4` keys splits random B+Tree pages on disk and thrashes the InnoDB Buffer Pool; prefer **`BIGINT AUTO_INCREMENT`** or time-ordered **`BINARY(16)` UUID v7** for distributed monotonic writes.",
					CodeSnippet: `-- Good: compact monotonic clustered PK + lookup secondary index
CREATE TABLE orders (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  public_uuid BINARY(16) NOT NULL,
  customer_id BIGINT UNSIGNED NOT NULL,
  status VARCHAR(24) NOT NULL,
  UNIQUE KEY uq_orders_public_uuid (public_uuid),
  KEY idx_orders_cust_status (customer_id, status)
) ENGINE=InnoDB;`,
					Language:    "sql",
					KeyTakeaway: "Keep InnoDB `PRIMARY KEY` narrow and sequential/time-ordered; expose external UUIDs via a `UNIQUE KEY`.",
				},
				{
					Heading: "2. MVCC & Consistent Non-Blocking Reads",
					Body: "In InnoDB, plain `SELECT` queries normally acquire **zero row locks** (reads don't block writes, writes don't block reads).\n" +
						"- Every row tracks hidden metadata (`DB_TRX_ID`, `DB_ROLL_PTR`) pointing into undo logs.\n" +
						"- Under `REPEATABLE READ` (MySQL default), a transaction's first `SELECT` takes a `ReadView` snapshot, so repeated plain `SELECT`s see identical data even while other sessions commit.\n" +
						"- Under `READ COMMITTED`, each statement refreshes its snapshot and reduces gap-lock contention.",
					CodeSnippet: `-- Plain SELECT: snapshot read (no locks!)
SELECT balance FROM accounts WHERE id = 101;

-- Locking read inside a transaction when modifying balance:
START TRANSACTION;
SELECT balance FROM accounts WHERE id = 101 FOR UPDATE;
UPDATE accounts SET balance = balance - 500 WHERE id = 101 AND balance >= 500;
COMMIT;`,
					Language:    "sql",
					KeyTakeaway: "Plain `SELECT` reads MVCC snapshots lock-free; use `SELECT ... FOR UPDATE` only inside explicit transactions that will mutate that row.",
				},
				{
					Heading: "3. Record Locks, Gap Locks & Next-Key Locks",
					Body: "Under `REPEATABLE READ`, InnoDB prevents phantom rows during locking reads (`FOR UPDATE`, `UPDATE`, `DELETE`) using three lock scopes:\n" +
						"- **Record Lock**: Locks an existing index entry.\n" +
						"- **Gap Lock**: Locks the open interval *between* index entries (or before first / after last) so no other transaction can `INSERT` into that gap.\n" +
						"- **Next-Key Lock**: Record Lock + Gap Lock combined.\n" +
						"- **Critical pitfall**: Running `UPDATE` or `DELETE` without a usable index scans the entire clustered index and **locks every row in the table**!",
					CodeSnippet: `-- DANGEROUS if customer_id has NO index -> locks entire table!
-- DELETE FROM session_logs WHERE customer_id = 42;

-- SAFE: indexed equality lookup locks only matching index records
DELETE FROM session_logs WHERE id = 91823;`,
					Language:    "sql",
					KeyTakeaway: "Every `UPDATE`/`DELETE`/`SELECT ... FOR UPDATE` query MUST use an index—unindexed predicates lock the whole table.",
				},
				{
					Heading: "4. Preventing Deadlocks & Job Queues with SKIP LOCKED",
					Body: "Deadlocks happen when Tx A holds Row 1 waiting for Row 2, while Tx B holds Row 2 waiting for Row 1.\n" +
						"- **Rule 1**: Always acquire locks in a **deterministic sorted order** (e.g., `ORDER BY id ASC`) when updating multiple rows.\n" +
						"- **Rule 2**: Keep transactions tiny—never make outbound HTTP or SMTP calls while holding row locks.\n" +
						"- **Rule 3 (MySQL 8+)**: Use `FOR UPDATE SKIP LOCKED` for worker queues so parallel workers never block each other on the same pending job.",
					CodeSnippet: `-- Worker queue in MySQL 8+: skip rows locked by other workers
START TRANSACTION;
SELECT id, payload
FROM background_jobs
WHERE status = 'pending'
ORDER BY id ASC
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- Process job or mark 'processing' and COMMIT fast!
UPDATE background_jobs SET status = 'processing' WHERE id = 504;
COMMIT;`,
					Language:    "sql",
					KeyTakeaway: "Lock rows in ascending ID order, move network I/O outside transactions, and use `SKIP LOCKED` for worker queues.",
				},
				{
					Heading: "5. Safe Online Schema Changes & Zero-Downtime Migrations",
					Body: "Running naive `ALTER TABLE big_orders MODIFY COLUMN ...` can acquire metadata locks that stall all production reads and writes.\n" +
						"- MySQL 8+ supports `ALGORITHM=INSTANT` for adding trailing nullable columns or columns with constant defaults.\n" +
						"- Use explicit `ALGORITHM=INPLACE, LOCK=NONE` when adding secondary indexes so concurrent queries keep flowing—or external tools (`gh-ost` / `pt-online-schema-change`) for massive column rewrites.",
					CodeSnippet: `-- Instant metadata-only trailing column add in MySQL 8.0.12+
ALTER TABLE orders
  ADD COLUMN courier_ref VARCHAR(64) NULL,
  ALGORITHM=INSTANT;

-- Online concurrent secondary index build
ALTER TABLE orders
  ADD INDEX idx_orders_courier (courier_ref),
  ALGORITHM=INPLACE,
  LOCK=NONE;`,
					Language:    "sql",
					KeyTakeaway: "Test DDL changes with `ALGORITHM=INSTANT` or `ALGORITHM=INPLACE, LOCK=NONE` so migrations don't stall live traffic.",
				},
			},
			Cheatsheet: []string{
				"Every InnoDB table is clustered on PRIMARY KEY; keep it compact and sequential (BIGINT or BINARY(16) UUID v7).",
				"Never issue SELECT ... FOR UPDATE or multi-row updates without an indexed WHERE clause.",
				"Lock multi-row batches in consistent ascending ID order to eliminate AB-BA deadlocks.",
				"Never hold a MySQL transaction open across external HTTP API calls, file uploads, or emails.",
				"Use FOR UPDATE SKIP LOCKED (MySQL 8+) for concurrent transactional job queues.",
				"Inspect the latest deadlock trace anytime with SHOW ENGINE INNODB STATUS\\G.",
				"Use ALGORITHM=INSTANT / LOCK=NONE for zero-downtime DDL additions on busy tables.",
			},
		},
		{
			Slug:              "mysql-ctes-window-frames-json-upserts",
			Title:             "Advanced MySQL 8+ SQL: Recursive CTEs, Window Frames, JSON & Safe Upserts",
			Stack:             "sql",
			Level:             "intermediate",
			ReadMinutes:       13,
			Summary:           "Write clean analytical SQL in MySQL 8+: hierarchical WITH RECURSIVE queries, moving-average window frames, single-pass pivot reports, indexed JSON columns, and idempotent upserts.",
			InterviewCategory: "sql",
			RelatedToolID:     "sql",
			RelatedComparison: "sql-innodb-vs-nosql-mongodb",
			Tags:              []string{"MySQL 8", "CTE", "Recursive SQL", "Window Functions", "JSON", "Upsert"},
			Sections: []models.StudySection{
				{
					Heading: "1. Recursive CTEs (`WITH RECURSIVE`) for Hierarchies & Date Series",
					Body: "In MySQL 8+, `WITH RECURSIVE` replaces ugly application loops or stored procedures when walking tree structures (categories, org charts, referral trees) or generating continuous calendars for zero-filled analytics charts.\n" +
						"- Every recursive CTE combines an **anchor query**, `UNION ALL`, and a **recursive step** referencing the CTE itself with a termination filter.",
					CodeSnippet: `-- Walk category hierarchy from root down to all subcategories
WITH RECURSIVE cat_tree AS (
	SELECT id, name, parent_id, 0 AS depth, CAST(name AS CHAR(255)) AS path
	FROM categories
	WHERE parent_id IS NULL
	UNION ALL
	SELECT c.id, c.name, c.parent_id, ct.depth + 1, CONCAT(ct.path, ' > ', c.name)
	FROM categories c
	JOIN cat_tree ct ON c.parent_id = ct.id
	WHERE ct.depth < 10
)
SELECT id, depth, path FROM cat_tree ORDER BY path;`,
					Language:    "sql",
					KeyTakeaway: "Always include a bounded `depth < N` guard inside recursive CTEs to protect against cyclic parent data.",
				},
				{
					Heading: "2. Window Frames: Moving Averages & LAG/LEAD Session Deltas",
					Body: "An `ORDER BY` inside `OVER (...)` defaults to `RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW`—meaning ties share values in running totals!\n" +
						"- For strict row counts (like a 7-day rolling revenue average), specify **`ROWS BETWEEN 6 PRECEDING AND CURRENT ROW`** explicitly.\n" +
						"- Use `LAG(col, 1)` and `LEAD(col, 1)` to compare each row with its previous/next event without self-joining.",
					CodeSnippet: `SELECT
	sale_date,
	revenue,
	ROUND(AVG(revenue) OVER (
		ORDER BY sale_date
		ROWS BETWEEN 6 PRECEDING AND CURRENT ROW
	), 2) AS rolling_7d_avg,
	revenue - LAG(revenue, 1, 0) OVER (ORDER BY sale_date) AS day_over_day_delta
FROM daily_sales
ORDER BY sale_date DESC;`,
					Language:    "sql",
					KeyTakeaway: "Explicitly specify `ROWS BETWEEN ...` for moving windows and `LAG()`/`LEAD()` for period-over-period comparisons.",
				},
				{
					Heading: "3. Single-Pass Pivot Reports with Conditional Aggregation",
					Body: "Instead of running 4 separate `COUNT(*)` queries for status breakdowns (as seen in admin dashboards), scan the table **once** using `SUM(CASE WHEN ... THEN 1 ELSE 0 END)`.",
					CodeSnippet: `SELECT
	service,
	COUNT(*) AS total_inquiries,
	SUM(CASE WHEN status = 'new' THEN 1 ELSE 0 END) AS new_count,
	SUM(CASE WHEN status = 'contacted' THEN 1 ELSE 0 END) AS contacted_count,
	SUM(CASE WHEN created_at >= NOW() - INTERVAL 7 DAY THEN 1 ELSE 0 END) AS last_7_days
FROM contact_inquiries
GROUP BY service
ORDER BY total_inquiries DESC;`,
					Language:    "sql",
					KeyTakeaway: "Conditional aggregation (`SUM(CASE WHEN ...)`) collapses multiple count queries into one fast single-pass scan.",
				},
				{
					Heading: "4. Indexing Semi-Structured MySQL JSON with Generated Columns",
					Body: "MySQL validates `JSON` columns natively and extracts fields via `JSON_UNQUOTE(JSON_EXTRACT(meta, '$.plan'))` (`meta->>'$.plan'`).\n" +
						"- Directly filtering on `WHERE meta->>'$.plan' = 'pro'` triggers full table scans.\n" +
						"- Fix: Define a **VIRTUAL generated column** extracting that JSON key and add a normal B-Tree index on the generated column!",
					CodeSnippet: `ALTER TABLE events
  ADD COLUMN plan_tier VARCHAR(32)
    GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(payload, '$.plan'))) VIRTUAL,
  ADD INDEX idx_events_plan_tier (plan_tier);

-- Now fast index ref lookup:
SELECT id, created_at FROM events WHERE plan_tier = 'enterprise';`,
					Language:    "sql",
					KeyTakeaway: "Never query raw unindexed JSON keys in hot filters—index a `GENERATED ALWAYS ... VIRTUAL` column instead.",
				},
				{
					Heading: "5. Idempotent Upserts & Chunked Bulk Deletes",
					Body: "Need to insert-or-update safely under concurrent requests, or purge 2 million stale rows without freezing replication?\n" +
						"- Use `INSERT INTO ... ON DUPLICATE KEY UPDATE ...` (and notice in MySQL 8.0.19+ prefer row aliases `AS new` over deprecated `VALUES(col)`).\n" +
						"- Never run unbounded `DELETE FROM logs WHERE created_at < ...`; delete in small chunks (`LIMIT 5000`) inside a loop until 0 rows are affected.",
					CodeSnippet: `-- Clean MySQL 8+ alias syntax for upserts
INSERT INTO daily_metrics (metric_date, path, views)
VALUES ('2026-12-12', '/tools/json-formatter-validator', 1)
AS incoming
ON DUPLICATE KEY UPDATE
  views = daily_metrics.views + incoming.views;

-- Safe bounded cleanup chunk (run iteratively until row_count() = 0):
DELETE FROM raw_events
WHERE created_at < NOW() - INTERVAL 90 DAY
ORDER BY id ASC
LIMIT 5000;`,
					Language:    "sql",
					KeyTakeaway: "Pair `ON DUPLICATE KEY UPDATE` with unique constraints for idempotent writes, and always chunk huge `DELETE`s with `LIMIT`.",
				},
			},
			Cheatsheet: []string{
				"Include a depth limit guard inside WITH RECURSIVE CTEs to prevent infinite cycles.",
				"Prefer ROWS BETWEEN N PRECEDING AND CURRENT ROW for sliding window calculations.",
				"Use SUM(CASE WHEN ...) to compute multi-status counts in a single table scan.",
				"Index JSON properties cleanly using VIRTUAL generated columns + secondary indexes.",
				"Never run unbounded UPDATE/DELETE over millions of rows—batch by PK with LIMIT 1000–5000.",
				"Use COALESCE(expr, fallback) safely when aggregating or formatting nullable columns.",
				"Use MySQL 8's AS new row alias in ON DUPLICATE KEY UPDATE statements.",
			},
		},
		{
			Slug:              "mysql-explain-pagination-tuning-replicas",
			Title:             "MySQL Query Profiling & Scaling: EXPLAIN ANALYZE, Keyset Pagination & Tuning",
			Stack:             "sql",
			Level:             "advanced",
			ReadMinutes:       14,
			Summary:           "Diagnose slow MySQL queries using EXPLAIN and EXPLAIN ANALYZE, fix deep OFFSET pagination lag, size the InnoDB Buffer Pool, and handle read-replica replication lag.",
			InterviewCategory: "practical_exercise",
			RelatedToolID:     "sql",
			RelatedComparison: "mysql-vs-postgresql",
			Tags:              []string{"MySQL", "EXPLAIN", "Pagination", "Performance", "Buffer Pool", "Replicas"},
			Sections: []models.StudySection{
				{
					Heading: "1. Decoding EXPLAIN & EXPLAIN ANALYZE (8.0.18+)",
					Body: "`EXPLAIN` estimates how the optimizer plans to execute a query; `EXPLAIN ANALYZE` actually **runs** the query and prints real loop counts, actual rows, and exact milliseconds per step.\n" +
						"- **Best `type` order**: `system` / `const` (PK/Unique match) → `eq_ref` (FK PK join) → `ref` (non-unique index) → `range` → `index` (full index scan) → `ALL` (full table scan—danger!).\n" +
						"- **Watch `Extra`**: `Using index` is **great** (covering index avoids reading data pages!). `Using filesort` or `Using temporary` on large datasets signals missing sort/group indexes.",
					CodeSnippet: `EXPLAIN ANALYZE
SELECT id, title, created_at
FROM interview_questions
WHERE category = 'go' AND difficulty = 'medium'
ORDER BY id DESC
LIMIT 20;`,
					Language:    "sql",
					KeyTakeaway: "Aim for `ref`/`range` access + `Using index` (covering index), and fix `type = ALL` or giant `rows` estimates immediately.",
				},
				{
					Heading: "2. Why `OFFSET 100000` Crawls — Keyset Pagination & Deferred Joins",
					Body: "`SELECT * FROM orders ORDER BY id DESC LIMIT 20 OFFSET 100000` forces MySQL to read and discard 100,020 full rows!\n" +
						"- **Best solution — Keyset / Cursor Pagination**: Pass the last seen `(created_at, id)` (`WHERE id < ? ORDER BY id DESC LIMIT 20`), staying O(log N) on page 1 AND page 50,000.\n" +
						"- **Fallback when arbitrary page numbers are required — Deferred Join**: Find only the 20 matching `id`s inside a narrow covering index subquery, then join back for columns.",
					CodeSnippet: `-- O(log N) Cursor Pagination (fast on page 10,000!)
SELECT id, customer_name, total_amount, created_at
FROM orders
WHERE id < 950000
ORDER BY id DESC
LIMIT 20;

-- Deferred Join for legacy page-number UIs:
SELECT o.*
FROM orders o
JOIN (
	SELECT id FROM orders WHERE status = 'paid' ORDER BY id DESC LIMIT 20 OFFSET 100000
) p ON p.id = o.id;`,
					Language:    "sql",
					KeyTakeaway: "Never scan and discard 100k rows with raw `OFFSET`; switch APIs to keyset cursors or Deferred Joins.",
				},
				{
					Heading: "3. Core InnoDB Engine Tuning & Slow Query Observability",
					Body: "Before scaling hardware or adding caches, check 3 foundational InnoDB knobs and observability tools:\n" +
						"- **`innodb_buffer_pool_size`**: Set to **60–75% of RAM** on dedicated DB servers so hot indexes and pages stay cached in memory instead of hitting disk.\n" +
						"- **`innodb_flush_log_at_trx_commit = 1`**: Full ACID durability on commit (set `2` only if strict OS-crash 1s data loss tradeoff is explicitly accepted).\n" +
						"- **Slow Query Log + `long_query_time = 0.2` + `log_queries_not_using_indexes`**: Exposes creeping slow queries before users complain.",
					CodeSnippet: `-- Check current Buffer Pool sizing and hit ratio
SHOW VARIABLES LIKE 'innodb_buffer_pool_size';
SHOW GLOBAL STATUS LIKE 'Innodb_buffer_pool_read%';

-- Inspect active slow/blocked queries immediately
SHOW FULL PROCESSLIST;`,
					Language:    "sql",
					KeyTakeaway: "A properly sized `innodb_buffer_pool_size` keeping your working set in RAM delivers orders-of-magnitude gains.",
				},
				{
					Heading: "4. Covering Indexes & Cardinality Selectivity",
					Body: "Even when MySQL uses a secondary index `(status)`, jumping back to the clustered PK for 50,000 rows to fetch `amount` and `user_id` triggers 50,000 random I/O lookups.\n" +
						"- Adding trailing columns `(status, created_at, amount)` turns it into a **Covering Index** (`Extra: Using index`), answering the query directly from the index leaves.\n" +
						"- Skip indexing low-cardinality booleans (`is_active`) alone—put selective/equality columns first!",
					CodeSnippet: `-- Query needs only status, created_at, and amount:
CREATE INDEX idx_orders_cov_report ON orders (status, created_at, amount);

SELECT SUM(amount)
FROM orders
WHERE status = 'paid' AND created_at >= '2026-12-01';`,
					Language:    "sql",
					KeyTakeaway: "Include frequently projected columns at the tail of analytical composite indexes to unlock `Using index` coverage.",
				},
				{
					Heading: "5. Read Replicas & Avoiding Stale-Read Bugs",
					Body: "Routing reporting queries to MySQL read replicas scales read throughput cleanly, **but asynchronous replication always has lag (milliseconds to seconds)**.\n" +
						"- **Classic bug**: User updates profile or places an order on Primary, redirects immediately to `/orders/123` reading from Replica, and sees *\"Order not found\"*!\n" +
						"- **Fix — Read-Your-Own-Writes**: Always send writes, auth/token checks, and short post-write reads (`within 5s` sticky flag or critical flows) to **Primary**, reserving replicas for dashboards, exports, search, and analytics.",
					CodeSnippet: `// Go routing pattern for Primary vs Replica *sql.DB pools:
// - Write tx, checkout, auth validation -> primaryDB
// - Heavy analytics / report exports / sitemap scans -> replicaDB
// - Fallback to primaryDB if replica health/lag exceeds threshold`,
					Language:    "sql",
					KeyTakeaway: "Never read critical post-write state (checkout status, auth, balances) from async read replicas.",
				},
			},
			Cheatsheet: []string{
				"Use EXPLAIN ANALYZE on real data volumes—never rely solely on tiny 10-row dev databases.",
				"Fix type = ALL scans and eliminate huge OFFSET queries via keyset pagination (WHERE id < cursor).",
				"Size innodb_buffer_pool_size to hold active indexes + hot working-set data in memory.",
				"Build covering composite indexes (Equality -> Range -> Projected columns) for Extra: Using index.",
				"Monitor SHOW FULL PROCESSLIST and slow_query_log regularly to catch lock waits early.",
				"Route writes and read-your-own-writes lookups to Primary; reserve Replicas for heavy reads/analytics.",
				"Prefer GROUP BY/window analytics and summary rollup tables when raw event logs grow past tens of millions of rows.",
			},
		},
	}
}
