package seed

import (
	"database/sql"
	"fmt"

	"Dnyansons/internal/models"
)

func ensureSeededStudyGuides(db *sql.DB) error {
	guides := DefaultStudyGuides()
	stmt, err := db.Prepare(`
		INSERT INTO study_guides (
			slug, title, stack, level, read_minutes, summary,
			sections_json, cheatsheet_json, tags_json,
			interview_category, related_tool_id, related_comparison
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			stack = VALUES(stack),
			level = VALUES(level),
			read_minutes = VALUES(read_minutes),
			summary = VALUES(summary),
			sections_json = VALUES(sections_json),
			cheatsheet_json = VALUES(cheatsheet_json),
			tags_json = VALUES(tags_json),
			interview_category = VALUES(interview_category),
			related_tool_id = VALUES(related_tool_id),
			related_comparison = VALUES(related_comparison)
	`)
	if err != nil {
		return fmt.Errorf("prepare study guide seed: %w", err)
	}
	defer stmt.Close()

	for _, g := range guides {
		if _, err := stmt.Exec(
			g.Slug, g.Title, g.Stack, g.Level, g.ReadMinutes, g.Summary,
			mustJSON(g.Sections), mustJSON(nonNilStrings(g.Cheatsheet)), mustJSON(nonNilStrings(g.Tags)),
			g.InterviewCategory, g.RelatedToolID, g.RelatedComparison,
		); err != nil {
			return fmt.Errorf("seed study guide %s: %w", g.Slug, err)
		}
	}
	return nil
}

// DefaultStudyGuides returns the curated engineering study guides and cheatsheets.
func DefaultStudyGuides() []models.StudyGuide {
	guides := []models.StudyGuide{
		{
			Slug:              "go-concurrency-and-backend-patterns",
			Title:             "Go Engineering: Concurrency, Context & Production APIs",
			Stack:             "go",
			Level:             "intermediate",
			ReadMinutes:       10,
			Summary:           "Master goroutine lifecycle safety, channel vs mutex selection, context cancellation propagation, and clean Go HTTP server design.",
			InterviewCategory: "go",
			RelatedToolID:     "json",
			RelatedComparison: "mutex-vs-channels-go",
			Tags:              []string{"Go", "Concurrency", "Context", "HTTP", "Backend"},
			Sections: []models.StudySection{
				{
					Heading: "1. Bound Every Goroutine with Context & WaitGroups",
					Body: "An unguarded goroutine that blocks on a channel or network call leaks memory for the lifetime of the process.\n" +
						"- Always pass `context.Context` as the first argument to blocking functions.\n" +
						"- Select on `ctx.Done()` when reading or writing channels inside worker loops.\n" +
						"- Use `sync.WaitGroup` (or `errgroup`) so callers know exactly when workers exit.",
					CodeSnippet: `func processJobs(ctx context.Context, jobs <-chan string) error {
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					_ = handle(ctx, job)
				}
			}
		}()
	}
	wg.Wait()
	return ctx.Err()
}`,
					Language:    "go",
					KeyTakeaway: "Never start a goroutine without knowing how and when it will terminate.",
				},
				{
					Heading: "2. Channels vs sync.Mutex in Production",
					Body: "Go's proverb \"share memory by communicating\" applies to ownership transfer and pipelines, while `sync.Mutex` or `sync.RWMutex` is often simpler and faster for guarding an in-memory struct or cache.\n" +
						"- Use **channels** for worker pools, fan-out/fan-in pipelines, and cancellation signals.\n" +
						"- Use **Mutex / RWMutex** for shared counters, state machines, and read-heavy lookup maps.",
					CodeSnippet: `type SafeCounter struct {
	mu sync.RWMutex
	m  map[string]int
}

func (s *SafeCounter) Inc(k string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k]++
}

func (s *SafeCounter) Get(k string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.m[k]
}`,
					Language:    "go",
					KeyTakeaway: "Always run `go test -race ./...` in CI to catch concurrent map writes and data races early.",
				},
				{
					Heading: "3. HTTP Server Timeouts & Error Wrapping",
					Body: "The default `http.ListenAndServe` uses `&http.Server{}` with zero timeouts, leaving slowloris connections open indefinitely.\n" +
						"- Configure `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout`.\n" +
						"- Wrap internal errors with `%w` (`fmt.Errorf(\"load user: %w\", err)`) so callers can inspect root causes with `errors.Is` and `errors.As`.",
					CodeSnippet: `srv := &http.Server{
	Addr:              ":8080",
	Handler:           mux,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       15 * time.Second,
	WriteTimeout:      30 * time.Second,
	IdleTimeout:       60 * time.Second,
}`,
					Language:    "go",
					KeyTakeaway: "Explicit `http.Server` timeouts and `errors.Is`/`errors.As` prevent cascading resource exhaustion.",
				},
			},
			Cheatsheet: []string{
				"Only the sender should close a channel; closing a closed channel or sending on a closed channel panics.",
				"An interface value is only == nil when both its dynamic type and dynamic value are nil (watch out for typed-nil errors).",
				"Maps are not safe for concurrent writes; protect with sync.RWMutex or sync.Map.",
				"Use context.WithTimeout for outbound DB/HTTP calls and always defer cancel().",
				"Use sql.DB as a long-lived singleton pool—never open/close per HTTP request.",
			},
		},
		{
			Slug:              "react-hooks-state-and-performance",
			Title:             "React JS Study Guide: Hooks, State Flow & Rendering",
			Stack:             "react",
			Level:             "core",
			ReadMinutes:       9,
			Summary:           "Understand React reconciliation, avoiding stale closures in Hooks, debounced data fetching with cleanup, and pragmatic performance optimization.",
			InterviewCategory: "react",
			RelatedToolID:     "regex",
			RelatedComparison: "rest-vs-graphql",
			Tags:              []string{"React", "Hooks", "State", "Performance", "Frontend"},
			Sections: []models.StudySection{
				{
					Heading: "1. Stale Closures & Functional State Updates",
					Body: "Each render creates a new closure over that render's props and state. Inside async timers or event listeners, reading state directly can capture an outdated snapshot.\n" +
						"- Pass a callback `setCount(c => c + 1)` whenever the next state depends on the previous state.\n" +
						"- Include all reactive values read inside `useEffect` in its dependency array.",
					CodeSnippet: `useEffect(() => {
	const id = setInterval(() => {
		// Safe: functional updater always reads latest state
		setSeconds((prev) => prev + 1);
	}, 1000);
	return () => clearInterval(id);
}, []);`,
					Language:    "javascript",
					KeyTakeaway: "Use functional state updates (`prev => ...`) inside intervals, promises, and event callbacks.",
				},
				{
					Heading: "2. Race-Free Data Fetching with Cleanup",
					Body: "When users type quickly into a search box, older network responses can arrive *after* newer ones and overwrite UI state.\n" +
						"- Track an `AbortController` (or `cancelled` boolean) inside `useEffect` and clean it up before the next effect runs.\n" +
						"- Debounce rapid filter inputs before issuing API calls.",
					CodeSnippet: `useEffect(() => {
	const controller = new AbortController();
	const timer = setTimeout(async () => {
		try {
			const res = await fetch('/api/questions?search=' + encodeURIComponent(query), {
				signal: controller.signal,
			});
			const data = await res.json();
			setItems(data.questions || []);
		} catch (err) {
			if (err.name !== 'AbortError') setError(err.message);
		}
	}, 150);

	return () => {
		clearTimeout(timer);
		controller.abort();
	};
}, [query]);`,
					Language:    "javascript",
					KeyTakeaway: "Always cancel or ignore stale async requests in `useEffect` cleanup functions.",
				},
				{
					Heading: "3. Stable Keys & Pragmatic Memoization",
					Body: "Using array indexes as `key` breaks component state and DOM reuse when lists are sorted, filtered, or prepended.\n" +
						"- Always use a stable unique ID (like `item.id` or `item.slug`).\n" +
						"- Reach for `useMemo` and `React.memo` after measuring expensive computations or large subtrees—not prematurely on trivial values.",
					CodeSnippet: `const filtered = useMemo(() => {
	const q = search.trim().toLowerCase();
	if (!q) return items;
	return items.filter((item) => item.title.toLowerCase().includes(q));
}, [items, search]);`,
					Language:    "javascript",
					KeyTakeaway: "Derive values during render instead of syncing redundant state with `useEffect`.",
				},
			},
			Cheatsheet: []string{
				"Never call Hooks conditionally or inside loops—React relies on consistent call order across renders.",
				"If a value can be computed from existing props/state during render, don't duplicate it into useState.",
				"React 18 batches multiple state updates automatically, even inside async callbacks and promises.",
				"Use stable unique keys on list items; avoid array index keys for dynamic or reorderable lists.",
				"Lift state only as high as the closest common ancestor that actually needs it.",
			},
		},
		{
			Slug:              "mysql-indexing-and-query-tuning",
			Title:             "MySQL & SQL Study Guide: Indexing, Window Functions & ACID",
			Stack:             "sql",
			Level:             "intermediate",
			ReadMinutes:       11,
			Summary:           "Design high-speed B-Tree composite indexes, write clean analytical window queries, inspect EXPLAIN plans, and avoid InnoDB locking pitfalls.",
			InterviewCategory: "sql",
			RelatedToolID:     "sql",
			RelatedComparison: "mysql-vs-postgresql",
			Tags:              []string{"MySQL", "SQL", "Indexes", "Window Functions", "InnoDB"},
			Sections: []models.StudySection{
				{
					Heading: "1. Composite B-Tree Indexes & Leftmost Prefix Rule",
					Body: "An InnoDB index `(tenant_id, status, created_at)` is sorted first by `tenant_id`, then `status`, then `created_at`.\n" +
						"- Put **equality** columns (`=`, `IN`) before **range** columns (`>`, `<`, `BETWEEN`).\n" +
						"- Once a query hits a range predicate, MySQL cannot use trailing index columns efficiently for filtering.",
					CodeSnippet: `-- Optimal index for this query: INDEX idx_orders_lookup (customer_id, status, created_at)
SELECT id, amount, created_at
FROM orders
WHERE customer_id = 1
  AND status = 'paid'
  AND created_at >= '2026-01-01'
ORDER BY created_at DESC;`,
					Language:    "sql",
					KeyTakeaway: "Order composite index columns as Equality -> Sort/Range -> Covering columns.",
				},
				{
					Heading: "2. Window Functions Without Losing Row Detail",
					Body: "`GROUP BY` collapses rows into one row per group. Window functions (`OVER (PARTITION BY ... ORDER BY ...)`) compute rankings, running totals, and deltas while preserving every row.\n" +
						"- Use `DENSE_RANK()` when ties should share a rank without skipping numbers.\n" +
						"- Filter on window results cleanly using a CTE (`WITH ranked AS (...)`).",
					CodeSnippet: `WITH ranked_salaries AS (
	SELECT
		e.name,
		d.name AS department,
		e.salary,
		DENSE_RANK() OVER (PARTITION BY e.department_id ORDER BY e.salary DESC) AS rnk
	FROM employees e
	JOIN departments d ON d.id = e.department_id
)
SELECT department, name, salary
FROM ranked_salaries
WHERE rnk <= 2;`,
					Language:    "sql",
					KeyTakeaway: "Prefer CTEs + window functions over correlated subqueries for top-N-per-group problems.",
				},
				{
					Heading: "3. Three-Valued NULL Logic & Sargable Predicates",
					Body: "In SQL, `NULL = NULL` evaluates to `UNKNOWN`, not `TRUE`.\n" +
						"- Always check `IS NULL` / `IS NOT NULL` (or `COALESCE`).\n" +
						"- Wrapping an indexed column in a function (`WHERE YEAR(created_at) = 2026`) prevents index range scans; rewrite as an explicit range.",
					CodeSnippet: `-- Non-sargable (full scan):
-- SELECT * FROM orders WHERE YEAR(created_at) = 2026;

-- Sargable (uses index on created_at):
SELECT id, amount
FROM orders
WHERE created_at >= '2026-01-01' AND created_at < '2027-01-01';`,
					Language:    "sql",
					KeyTakeaway: "Keep indexed columns bare on one side of comparisons (`col >= ...`) so indexes stay active.",
				},
			},
			Cheatsheet: []string{
				"Always check EXPLAIN (or EXPLAIN ANALYZE in MySQL 8+) to spot type=ALL full table scans.",
				"Prefer cursor/keyset pagination (WHERE id > last_id LIMIT 20) over large OFFSET N queries.",
				"Use utf8mb4_unicode_ci (or utf8mb4_0900_ai_ci) so emojis and international text store safely.",
				"Keep transactions short and acquire row locks in a deterministic order to minimize deadlocks.",
				"Use NOT EXISTS instead of NOT IN when the subquery column can contain NULL.",
			},
		},
		{
			Slug:              "php-8-modern-architecture-and-security",
			Title:             "PHP 8.2+ Study Guide: Modern Types, PDO Security & Clean Services",
			Stack:             "php",
			Level:             "core",
			ReadMinutes:       8,
			Summary:           "Write strict, maintainable PHP 8.2+ backend code with typed properties, backed enums, PDO prepared statements, and hardened authentication.",
			InterviewCategory: "php",
			RelatedToolID:     "base64",
			RelatedComparison: "go-vs-php",
			Tags:              []string{"PHP 8", "PDO", "Security", "OOP", "Backend"},
			Sections: []models.StudySection{
				{
					Heading: "1. Strict Types, Constructor Promotion & Enums",
					Body: "Modern PHP eliminates boilerplate DTOs and magic strings.\n" +
						"- Enable `declare(strict_types=1);` at the top of files to catch subtle coercion bugs.\n" +
						"- Use `readonly` constructor property promotion for immutable value objects and backed `enum` types for domain states.",
					CodeSnippet: `<?php
declare(strict_types=1);

enum OrderStatus: string {
	case Pending = 'pending';
	case Paid = 'paid';
	case Refunded = 'refunded';
}

final readonly class InvoiceDTO {
	public function __construct(
		public int $id,
		public int $amountCents,
		public OrderStatus $status,
	) {}
}`,
					Language:    "php",
					KeyTakeaway: "Backed enums + readonly DTOs replace brittle string constants across services and controllers.",
				},
				{
					Heading: "2. Hardened PDO Queries (Zero SQL Injection)",
					Body: "String concatenation in SQL is the #1 PHP security pitfall.\n" +
						"- Always disable emulated prepares (`PDO::ATTR_EMULATE_PREPARES => false`) and enable exception error mode.\n" +
						"- Bind parameters strictly with `?` or `:named` placeholders, and whitelist dynamic `ORDER BY` column names against an allowlist.",
					CodeSnippet: `$pdo = new PDO($dsn, $user, $pass, [
	PDO::ATTR_ERRMODE            => PDO::ERRMODE_EXCEPTION,
	PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
	PDO::ATTR_EMULATE_PREPARES   => false,
]);

$stmt = $pdo->prepare('SELECT id, email FROM users WHERE status = :status LIMIT :limit');
$stmt->bindValue(':status', 'active', PDO::PARAM_STR);
$stmt->bindValue(':limit', 25, PDO::PARAM_INT);
$stmt->execute();`,
					Language:    "php",
					KeyTakeaway: "Disable emulated prepares and use explicit allowlists for identifiers like table/column names.",
				},
				{
					Heading: "3. Password Hashing & Timing-Safe Verification",
					Body: "Never roll custom MD5/SHA hashing for passwords.\n" +
						"- Store passwords with `password_hash($plain, PASSWORD_DEFAULT)` (bcrypt/Argon2).\n" +
						"- Verify with `password_verify()` and compare API tokens/HMACs using `hash_equals()` to avoid timing side-channels.",
					CodeSnippet: `$hash = password_hash($password, PASSWORD_DEFAULT);
if (!password_verify($submitted, $hash)) {
	http_response_code(401);
	exit;
}
if (password_needs_rehash($hash, PASSWORD_DEFAULT)) {
	// Re-hash and update stored hash transparently on login
}`,
					Language:    "php",
					KeyTakeaway: "Use `password_hash`, `password_verify`, and `hash_equals`—never raw `===` on secret tokens.",
				},
			},
			Cheatsheet: []string{
				"Use === instead of == to avoid PHP type-juggling surprises.",
				"Know Late Static Binding: static:: resolves to the runtime called class, self:: resolves to the defining class.",
				"Turn on OPcache in production so PHP bytecode stays compiled in shared memory.",
				"Escape HTML output with htmlspecialchars($val, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8').",
				"Use Composer autoloading (PSR-4) and separate HTTP controllers from domain/repository classes.",
			},
		},
		{
			Slug:              "nodejs-event-loop-and-streams",
			Title:             "Node.js Study Guide: Event Loop, Streams & Async Reliability",
			Stack:             "nodejs",
			Level:             "intermediate",
			ReadMinutes:       9,
			Summary:           "Master the libuv event loop, microtask ordering, stream backpressure with pipeline(), and avoiding event-loop blocking in production APIs.",
			InterviewCategory: "nodejs",
			RelatedToolID:     "cron",
			RelatedComparison: "rest-vs-graphql",
			Tags:              []string{"Node.js", "Event Loop", "Streams", "Async", "Backend"},
			Sections: []models.StudySection{
				{
					Heading: "1. Event Loop Phases & Microtask Priority",
					Body: "Node.js runs JavaScript on a single main thread coordinated by libuv.\n" +
						"- After each phase callback, Node drains the **nextTick queue** and then the **Promise microtask queue** before moving to the next phase (`timers`, `poll`, `check`).\n" +
						"- Recursive `process.nextTick` calls can starve I/O; prefer `setImmediate` when yielding between chunks.",
					CodeSnippet: `console.log('1: sync');
setTimeout(() => console.log('4: timer'), 0);
Promise.resolve().then(() => console.log('3: promise microtask'));
process.nextTick(() => console.log('2: nextTick'));
// Output: 1 -> 2 -> 3 -> 4`,
					Language:    "javascript",
					KeyTakeaway: "`process.nextTick` runs before Promise microtasks, and both run before macrotask timers.",
				},
				{
					Heading: "2. Memory-Safe File & HTTP Processing with Streams",
					Body: "Reading a 500 MB export into a `Buffer` via `fs.readFile` spikes memory and risks OOM crashes.\n" +
						"- Use `stream.pipeline` (from `node:stream/promises`) to automatically handle **backpressure** and close streams cleanly on error.",
					CodeSnippet: `import { pipeline } from 'node:stream/promises';
import { createReadStream, createWriteStream } from 'node:fs';
import { createGzip } from 'node:zlib';

await pipeline(
	createReadStream('events.ndjson'),
	createGzip(),
	createWriteStream('events.ndjson.gz')
);`,
					Language:    "javascript",
					KeyTakeaway: "Prefer `stream/promises` `pipeline()` over `.pipe()` so errors never leak file descriptors.",
				},
				{
					Heading: "3. Keep CPU-Heavy Work Off the Main Thread",
					Body: "Because one JS thread serves all concurrent requests, heavy synchronous JSON parsing, image resizing, or cryptographic loops stall every client.\n" +
						"- Offload CPU-bound work to `worker_threads` or a dedicated background queue.",
					CodeSnippet: `import { Worker } from 'node:worker_threads';

function runWorker(payload) {
	return new Promise((resolve, reject) => {
		const w = new Worker(new URL('./cpu-worker.js', import.meta.url), { workerData: payload });
		w.once('message', resolve);
		w.once('error', reject);
	});
}`,
					Language:    "javascript",
					KeyTakeaway: "Async I/O is non-blocking, but synchronous CPU loops block the entire Node.js event loop.",
				},
			},
			Cheatsheet: []string{
				"Handle unhandledRejection and uncaughtException gracefully, log, and restart cleanly.",
				"Bound concurrent promises with a pool/semaphore instead of unbounded Promise.all over 10k items.",
				"Prefer async fs/promises or streams in request handlers—never fs.readFileSync.",
				"Always set request timeouts and payload size limits on HTTP servers.",
				"Use cluster mode or multiple container replicas behind a load balancer to utilize all CPU cores.",
			},
		},
		{
			Slug:              "web-application-security-and-auth",
			Title:             "Web App Architecture & Security: Auth, JWTs, CORS & API Hardening",
			Stack:             "architecture",
			Level:             "core",
			ReadMinutes:       10,
			Summary:           "Architect secure web applications: choosing between JWTs and HttpOnly session cookies, configuring CORS correctly, and preventing OWASP Top 10 flaws.",
			InterviewCategory: "practical_exercise",
			RelatedToolID:     "jwt",
			RelatedComparison: "jwt-vs-session-cookies",
			Tags:              []string{"Security", "JWT", "CORS", "Auth", "Architecture"},
			Sections: []models.StudySection{
				{
					Heading: "1. JWT Claims, Signatures & Storage Tradeoffs",
					Body: "A JWT payload is Base64URL-encoded—**not encrypted**—so anyone holding the token can read its claims.\n" +
						"- Never store sensitive secrets inside JWT claims.\n" +
						"- Always enforce the expected signing algorithm (`HS256` / `RS256`) on the server—reject `alg: none`.\n" +
						"- Keep access tokens short-lived (5–15 min) and store refresh tokens in `HttpOnly; Secure; SameSite=Lax` cookies.",
					CodeSnippet: `// Inspecting JWT structure: header.payload.signature
// 1. Verify signature against server secret/public key
// 2. Verify 'exp' (expiration), 'iss' (issuer), and 'aud' (audience)
// 3. Reject tokens missing expected 'alg' in header`,
					Language:    "text",
					KeyTakeaway: "JWTs prove integrity via signature, not confidentiality—never put passwords or PII secrets in claims.",
				},
				{
					Heading: "2. CORS, CSRF & Security Headers",
					Body: "Browsers enforce Same-Origin Policy to protect authenticated users.\n" +
						"- Never combine `Access-Control-Allow-Origin: *` with `Access-Control-Allow-Credentials: true` (browsers reject it, and reflecting arbitrary `Origin` headers is dangerous).\n" +
						"- Set baseline headers: `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, `Referrer-Policy`, and `Strict-Transport-Security` over HTTPS.",
					CodeSnippet: `w.Header().Set("X-Content-Type-Options", "nosniff")
w.Header().Set("X-Frame-Options", "SAMEORIGIN")
w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")`,
					Language:    "go",
					KeyTakeaway: "CORS is a browser relaxation mechanism—always enforce real authentication & authorization on the server.",
				},
				{
					Heading: "3. Input Validation, Body Limits & Rate Limiting",
					Body: "Every public endpoint (`POST /api/contact`, login, search) needs defensive boundaries.\n" +
						"- Enforce request body size limits (`http.MaxBytesReader` in Go, `express.json({ limit })` in Node).\n" +
						"- Validate field lengths, types, and formats server-side even when the React UI already validates.",
					CodeSnippet: `dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)) // 1 MB cap
if err := dec.Decode(&req); err != nil {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
	return
}`,
					Language:    "go",
					KeyTakeaway: "Client-side validation improves UX; server-side validation enforces security.",
				},
			},
			Cheatsheet: []string{
				"Use HttpOnly + Secure + SameSite cookies when defending browser sessions against XSS token theft.",
				"Parameterize every SQL query; never interpolate user input into SQL or shell commands.",
				"Never leak stack traces or internal DB errors in production 500 JSON responses.",
				"Enforce body size caps, timeouts, and rate limits on public write endpoints.",
				"Validate redirect URLs and uploaded file extensions/MIME types against strict allowlists.",
			},
		},
	}
	guides = append(guides, additionalGoStudyGuides()...)
	guides = append(guides, additionalMySQLStudyGuides()...)
	return guides
}
