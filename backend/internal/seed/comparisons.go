package seed

import (
	"database/sql"
	"fmt"

	"Dnyansons/internal/models"
)

func ensureSeededComparisons(db *sql.DB) error {
	items := defaultComparisons()
	stmt, err := db.Prepare(`
		INSERT INTO tech_comparisons (
			slug, title, category, left_name, right_name, summary, verdict,
			left_code, right_code, code_language, rows_json, choose_left_json,
			choose_right_json, tags_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			category = VALUES(category),
			left_name = VALUES(left_name),
			right_name = VALUES(right_name),
			summary = VALUES(summary),
			verdict = VALUES(verdict),
			left_code = VALUES(left_code),
			right_code = VALUES(right_code),
			code_language = VALUES(code_language),
			rows_json = VALUES(rows_json),
			choose_left_json = VALUES(choose_left_json),
			choose_right_json = VALUES(choose_right_json),
			tags_json = VALUES(tags_json)
	`)
	if err != nil {
		return fmt.Errorf("prepare comparison seed: %w", err)
	}
	defer stmt.Close()

	for _, c := range items {
		if _, err := stmt.Exec(
			c.Slug, c.Title, c.Category, c.LeftName, c.RightName, c.Summary, c.Verdict,
			c.LeftCode, c.RightCode, c.CodeLanguage,
			mustJSON(c.Rows), mustJSON(c.ChooseLeft), mustJSON(c.ChooseRight), mustJSON(c.Tags),
		); err != nil {
			return fmt.Errorf("seed comparison %s: %w", c.Slug, err)
		}
	}
	return nil
}

func defaultComparisons() []models.TechComparison {
	return []models.TechComparison{
		{
			Slug:         "go-vs-php",
			Title:        "Go vs PHP 8: Backend Performance, Concurrency & Ecosystem",
			Category:     "Languages",
			LeftName:     "Go (Golang)",
			RightName:    "PHP 8.2+",
			Summary:      "Compare compiled static concurrency in Go against modern PHP 8's rapid web development ecosystem (Laravel, Symfony, OPcache/JIT).",
			Verdict:      "Choose Go for high-concurrency microservices, low-latency APIs, and single-binary infrastructure tools. Choose PHP 8 for rapid SaaS/CMS/e-commerce delivery with Laravel or Symfony.",
			CodeLanguage: "go / php",
			LeftCode: `// Go: lightweight concurrent worker fan-out
func fetchAll(ctx context.Context, urls []string) {
	var wg sync.WaitGroup
	for _, u := range urls {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			httpGet(ctx, target)
		}(u)
	}
	wg.Wait()
}`,
			RightCode: `<?php
// PHP 8.2+: clean readonly DTO + Fiber / Laravel ergonomics
readonly class UserDTO {
    public function __construct(
        public int $id,
        public string $email,
    ) {}
}
$dto = new UserDTO(id: 42, email: 'dev@acme.io');`,
			Rows: []models.ComparisonRow{
				{Criterion: "Execution Model", Left: "Statically compiled native binary", Right: "Zend VM + OPcache + JIT (PHP-FPM / Swoole / FrankenPHP)", Winner: "left"},
				{Criterion: "Concurrency", Left: "M:N Goroutines & channels built-in", Right: "Request-isolated workers (or Fibers via Swoole/ReactPHP)", Winner: "left"},
				{Criterion: "Type System", Left: "Static, compile-time checked + generics", Right: "Gradual runtime + static analysis (PHPStan/Psalm)", Winner: "left"},
				{Criterion: "Web Framework Speed", Left: "Minimal stdlib + lightweight routers (net/http, Chi)", Right: "Batteries-included Laravel & Symfony ecosystems", Winner: "right"},
				{Criterion: "Deployment Footprint", Left: "Single ~10-20 MB static binary", Right: "PHP runtime + extensions + Composer vendor", Winner: "left"},
			},
			ChooseLeft: []string{
				"Long-lived streaming servers, WebSockets, queues, and proxies",
				"CPU-bound or high-fanout microservices requiring low p99 latency",
				"CLI tools, DevOps agents, and small scratch Docker images",
			},
			ChooseRight: []string{
				"Rapid full-stack SaaS apps leveraging Laravel/Eloquent/Queues",
				"CMS, WordPress/WooCommerce, or existing PHP monolith modernization",
				"Teams prioritizing expressive business-domain modeling speed",
			},
			Tags: []string{"go", "php", "backend", "architecture"},
		},
		{
			Slug:         "mysql-vs-postgresql",
			Title:        "MySQL (InnoDB) vs PostgreSQL: Indexing, JSON & Concurrency",
			Category:     "Databases",
			LeftName:     "MySQL 8 / MariaDB",
			RightName:    "PostgreSQL 16+",
			Summary:      "Deep architectural comparison of InnoDB clustered B-Trees and replication versus PostgreSQL MVCC, JSONB, and rich indexing.",
			Verdict:      "MySQL shines on primary-key OLTP workloads, simple replication, and massive web hosting ubiquity. PostgreSQL wins for complex analytics, JSONB GIN indexing, and strict SQL standards compliance.",
			CodeLanguage: "sql",
			LeftCode: `-- MySQL 8: Clustered PK + Secondary Index + JSON_TABLE
CREATE INDEX idx_orders_cust_status ON orders (customer_id, status);
SELECT customer_id, SUM(amount)
FROM orders
WHERE status = 'paid'
GROUP BY customer_id;`,
			RightCode: `-- PostgreSQL: Partial Index + JSONB GIN + RETURNING
CREATE INDEX idx_paid_orders ON orders (customer_id)
WHERE status = 'paid';

SELECT payload->>'tier', COUNT(*)
FROM events
WHERE payload @> '{"active": true}'
GROUP BY 1;`,
			Rows: []models.ComparisonRow{
				{Criterion: "Table Storage", Left: "Clustered index by Primary Key (InnoDB)", Right: "Heap storage + separate PK B-Tree", Winner: "tie"},
				{Criterion: "MVCC Updates", Left: "In-place update + Undo log rollback segments", Right: "Append-only tuple versions (requires VACUUM)", Winner: "tie"},
				{Criterion: "Index Types", Left: "B-Tree, Full-Text, Spatial", Right: "B-Tree, GIN, GiST, BRIN, Partial & Expression indexes", Winner: "right"},
				{Criterion: "JSON Support", Left: "Binary JSON + generated virtual/stored columns", Right: "JSONB with full GIN index containment operators", Winner: "right"},
				{Criterion: "Read Replication", Left: "Mature GTID/Binlog + low-friction read replicas", Right: "WAL streaming + logical replication", Winner: "left"},
			},
			ChooseLeft: []string{
				"Primary-key-heavy OLTP apps where InnoDB clustered index shines",
				"Teams already standardized on MySQL/MariaDB/PlanetScale/Vitess",
				"High-update workloads where Postgres VACUUM bloat needs tuning",
			},
			ChooseRight: []string{
				"Complex reporting, CTEs, custom types, and PostGIS geospatial data",
				"Heavy semi-structured JSONB querying with GIN indexes",
				"Transactional DDL migrations (rollback-safe schema changes)",
			},
			Tags: []string{"mysql", "postgresql", "sql", "databases"},
		},
		{
			Slug:         "rest-vs-graphql",
			Title:        "REST APIs vs GraphQL: Caching, Payloads & Versioning",
			Category:     "APIs",
			LeftName:     "REST (JSON/HTTP)",
			RightName:    "GraphQL",
			Summary:      "Evaluate HTTP-native caching, simplicity, and OpenAPI tooling in REST against GraphQL's typed graph queries and client-driven payloads.",
			Verdict:      "Default to REST for public APIs, CDN-cacheable resources, and backend-to-backend services. Choose GraphQL when multiple UI clients need flexible nested views across many entities.",
			CodeLanguage: "http / graphql",
			LeftCode: `GET /api/customers/1?include=orders HTTP/1.1
Accept: application/json
Cache-Control: max-age=60, stale-while-revalidate=30`,
			RightCode: `query CustomerDashboard($id: ID!) {
  customer(id: $id) {
    name
    tier
    orders(status: PAID, limit: 5) {
      id
      amount
    }
  }
}`,
			Rows: []models.ComparisonRow{
				{Criterion: "HTTP Caching", Left: "Native GET + ETag + CDN edge caching", Right: "POST-centric; requires normalized client/persisted queries", Winner: "left"},
				{Criterion: "Over / Under-fetching", Left: "Fixed response shapes per endpoint", Right: "Clients request exact fields needed", Winner: "right"},
				{Criterion: "N+1 Query Risk", Left: "Explicitly controlled per endpoint handler", Right: "High without DataLoader batching", Winner: "left"},
				{Criterion: "Schema & Typing", Left: "Optional (OpenAPI / Swagger)", Right: "Mandatory strongly-typed SDL schema", Winner: "right"},
				{Criterion: "Rate Limiting", Left: "Simple per-route / per-IP counters", Right: "Requires query depth & complexity cost analysis", Winner: "left"},
			},
			ChooseLeft: []string{
				"Public developer APIs, webhooks, and CDN-cacheable endpoints",
				"Microservice-to-microservice contracts and file uploads",
				"Small teams wanting minimal runtime/gateway complexity",
			},
			ChooseRight: []string{
				"Mobile + Web + TV apps needing tailored payloads from one graph",
				"Rich frontend dashboards aggregating many microservices (BFF)",
				"Teams investing in generated TypeScript client hooks",
			},
			Tags: []string{"rest", "graphql", "api-design", "architecture"},
		},
		{
			Slug:         "jwt-vs-session-cookies",
			Title:        "Stateless JWT vs Stateful Session Cookies",
			Category:     "Security",
			LeftName:     "JWT (Bearer Token)",
			RightName:    "Session Cookie (Redis/MySQL)",
			Summary:      "Tradeoffs between cryptographic stateless verification, instant token revocation, XSS/CSRF surface area, and multi-service authentication.",
			Verdict:      "Use HttpOnly Secure Session Cookies for traditional web apps where instant logout/revocation matters. Use short-lived JWTs for API-to-API/mobile auth paired with refresh token rotation.",
			CodeLanguage: "http",
			LeftCode: `Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
// Verify HMAC/RSA signature on any service without DB lookup
// Cannot easily revoke before exp without a blocklist!`,
			RightCode: `Set-Cookie: sid=9f8a7c...; HttpOnly; Secure; SameSite=Lax; Path=/
// 32-byte opaque ID looked up in Redis/MySQL
// Instant revocation: DELETE FROM sessions WHERE id = ?`,
			Rows: []models.ComparisonRow{
				{Criterion: "Server State", Left: "Stateless (claims embedded in token)", Right: "Stateful (lookup in Redis / MySQL)", Winner: "left"},
				{Criterion: "Instant Revocation", Left: "Hard without maintaining a denylist", Right: "Trivial (delete session row/key)", Winner: "right"},
				{Criterion: "XSS Exposure", Left: "Vulnerable if stored in localStorage", Right: "Protected by HttpOnly cookie flag", Winner: "right"},
				{Criterion: "CSRF Exposure", Left: "Immune when sent in Authorization header", Right: "Needs SameSite=Lax/Strict + CSRF token", Winner: "left"},
				{Criterion: "Payload Overhead", Left: "Hundreds of bytes sent on every request", Right: "Tiny ~32-64 byte session ID", Winner: "right"},
			},
			ChooseLeft: []string{
				"Federated OAuth2 / OIDC identity tokens across separate domains",
				"Short-lived service-to-service or mobile API access tokens",
				"Edge validation where DB roundtrips must be avoided",
			},
			ChooseRight: []string{
				"First-party web applications with immediate logout/ban requirements",
				"Strict security posture avoiding token storage in browser JS",
				"Apps already using Redis or MySQL for fast session lookup",
			},
			Tags: []string{"jwt", "auth", "security", "cookies"},
		},
		{
			Slug:         "mutex-vs-channels-go",
			Title:        "sync.Mutex vs Channels in Go Concurrency",
			Category:     "Go Concurrency",
			LeftName:     "sync.Mutex / RWMutex",
			RightName:    "Channels (chan T)",
			Summary:      "When to protect shared state with mutexes versus passing ownership and coordinating pipelines with Go channels.",
			Verdict:      "Use channels to transfer data ownership, signal cancellation, and coordinate worker pipelines. Use sync.Mutex / sync.RWMutex to guard in-memory caches, counters, and struct state.",
			CodeLanguage: "go",
			LeftCode: `type SafeCounter struct {
	mu sync.RWMutex
	m  map[string]int
}
func (c *SafeCounter) Inc(k string) {
	c.mu.Lock()
	c.m[k]++
	c.mu.Unlock()
}`,
			RightCode: `jobs := make(chan Job, 64)
results := make(chan Result, 64)
// Worker pool passes ownership cleanly without shared locks
for w := 0; w < 4; w++ {
	go worker(ctx, jobs, results)
}`,
			Rows: []models.ComparisonRow{
				{Criterion: "Primary Purpose", Left: "Protect shared state invariants / caches", Right: "Communicate values, transfer ownership, orchestrate", Winner: "tie"},
				{Criterion: "Raw Lock Overhead", Left: "Very fast (~15-25 ns uncontended)", Right: "Higher (queue + lock + scheduler wakeups)", Winner: "left"},
				{Criterion: "Composition (select)", Left: "Cannot select/timeout across multiple mutexes", Right: "First-class `select` with `ctx.Done()` timeouts", Winner: "right"},
				{Criterion: "Read-Heavy Scaling", Left: "RWMutex supports concurrent readers", Right: "Single actor goroutine serializes reads", Winner: "left"},
				{Criterion: "Deadlock Pitfalls", Left: "Lock ordering & forgetting Unlock", Right: "Blocked sends on unbuffered/unclosed channels", Winner: "tie"},
			},
			ChooseLeft: []string{
				"In-memory TTL caches, configuration maps, and metrics structs",
				"Simple critical sections under 10 lines with zero I/O",
				"High read-to-write ratios suited for `sync.RWMutex`",
			},
			ChooseRight: []string{
				"Worker pools, fan-out/fan-in pipelines, and rate-limited queues",
				"Coordinating timeouts and cancellation via `select`",
				"Transferring ownership of mutable objects between goroutines",
			},
			Tags: []string{"go", "concurrency", "mutex", "channels"},
		},
		{
			Slug:         "sql-innodb-vs-nosql-mongodb",
			Title:        "Relational SQL (MySQL) vs Document NoSQL (MongoDB)",
			Category:     "Databases",
			LeftName:     "MySQL (Relational)",
			RightName:    "MongoDB (Document)",
			Summary:      "Compare normalized relational tables, foreign-key ACID integrity, and joins against flexible schema documents and horizontal sharding.",
			Verdict:      "Start with relational SQL (MySQL/Postgres) for most business domains with interconnected entities and financial integrity. Pick MongoDB for polymorphic catalogs, IoT/event logs, or massive write-sharded document stores.",
			CodeLanguage: "sql / js",
			LeftCode: `SELECT c.name, o.id, o.amount
FROM customers c
JOIN orders o ON o.customer_id = c.id
WHERE o.status = 'paid';`,
			RightCode: `db.orders.aggregate([
  { $match: { status: "paid" } },
  { $lookup: { from: "customers", localField: "customer_id", foreignField: "_id", as: "cust" } }
]);`,
			Rows: []models.ComparisonRow{
				{Criterion: "Data Modeling", Left: "Normalized tables, foreign keys, strict schema", Right: "Nested BSON documents, schema-flexible", Winner: "tie"},
				{Criterion: "Multi-Entity Joins", Left: "Optimized hash/nested-loop SQL JOINs", Right: "Denormalized embedding preferred ($lookup is slower)", Winner: "left"},
				{Criterion: "ACID Transactions", Left: "Native multi-row/multi-table InnoDB ACID", Right: "Supported since 4.0, higher cross-shard overhead", Winner: "left"},
				{Criterion: "Horizontal Sharding", Left: "Manual sharding or Vitess/ProxySQL", Right: "Built-in shard key partitioning", Winner: "right"},
				{Criterion: "Schema Evolution", Left: "Requires ALTER TABLE migrations", Right: "Zero-downtime per-document evolution", Winner: "right"},
			},
			ChooseLeft: []string{
				"Billing, orders, inventory, and multi-entity relational graphs",
				"Ad-hoc BI reporting, window functions, and strict constraints",
				"Apps requiring reliable multi-table transactions",
			},
			ChooseRight: []string{
				"Product catalogs with wildly varying attributes per category",
				"High-throughput telemetry, content feeds, or user profiles",
				"Workloads naturally scoped to a single aggregate document",
			},
			Tags: []string{"mysql", "mongodb", "nosql", "architecture"},
		},
	}
}
