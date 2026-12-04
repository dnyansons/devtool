package seed

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"Dnyansons/internal/models"
)

// AllQuestions returns the full curated interview bank across all 8 sections.
func AllQuestions() []models.InterviewQuestion {
	var all []models.InterviewQuestion
	all = append(all, defaultQuestions()...)
	all = append(all, goExtraQuestions()...)
	all = append(all, phpExtraQuestions()...)
	all = append(all, sqlExtraQuestions()...)
	all = append(all, reactQuestions()...)
	all = append(all, nodejsQuestions()...)
	all = append(all, codingChallengeExtraQuestions()...)
	all = append(all, outputPredictionExtraQuestions()...)
	all = append(all, practicalExerciseExtraQuestions()...)
	return all
}

// EnsureSeeded inserts or updates the curated interview question bank idempotently.
func EnsureSeeded(db *sql.DB) error {
	questions := AllQuestions()
	stmt, err := db.Prepare(`
		INSERT INTO interview_questions (
			slug, category, title, difficulty, language, tags_json, summary, prompt,
			code_snippet, options_json, correct_option, starter_code, solution_code,
			expected_output, explanation, hints_json, test_cases_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			category = VALUES(category),
			title = VALUES(title),
			difficulty = VALUES(difficulty),
			language = VALUES(language),
			tags_json = VALUES(tags_json),
			summary = VALUES(summary),
			prompt = VALUES(prompt),
			code_snippet = VALUES(code_snippet),
			options_json = VALUES(options_json),
			correct_option = VALUES(correct_option),
			starter_code = VALUES(starter_code),
			solution_code = VALUES(solution_code),
			expected_output = VALUES(expected_output),
			explanation = VALUES(explanation),
			hints_json = VALUES(hints_json),
			test_cases_json = VALUES(test_cases_json)
	`)
	if err != nil {
		return fmt.Errorf("prepare seed stmt: %w", err)
	}
	defer stmt.Close()

	for _, q := range questions {
		tagsJSON := mustJSON(nonNilStrings(q.Tags))
		optsJSON := mustJSON(nonNilOptions(q.Options))
		hintsJSON := mustJSON(nonNilStrings(q.Hints))
		testsJSON := mustJSON(nonNilTests(q.TestCases))

		if _, err := stmt.Exec(
			q.Slug, q.Category, q.Title, q.Difficulty, q.Language,
			tagsJSON, q.Summary, q.Prompt, q.CodeSnippet, optsJSON,
			q.CorrectOption, q.StarterCode, q.SolutionCode, q.ExpectedOutput,
			q.Explanation, hintsJSON, testsJSON,
		); err != nil {
			return fmt.Errorf("seed question %s: %w", q.Slug, err)
		}
	}
	if err := ensureSeededComparisons(db); err != nil {
		return err
	}
	return ensureSeededStudyGuides(db)
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nonNilOptions(o []models.MCQOption) []models.MCQOption {
	if o == nil {
		return []models.MCQOption{}
	}
	return o
}

func nonNilTests(t []models.TestCase) []models.TestCase {
	if t == nil {
		return []models.TestCase{}
	}
	return t
}

func defaultQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		// ==================== 1. GO INTERVIEW QUESTIONS ====================
		{
			Slug:       "go-buffered-vs-unbuffered-channels",
			Category:   models.CategoryGo,
			Title:      "Unbuffered vs Buffered Channels & Goroutine Leaks",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"concurrency", "channels", "goroutines"},
			Summary:    "Explain synchronization semantics of unbuffered vs buffered channels and how context cancellation prevents goroutine leaks.",
			Prompt: `Compare unbuffered (make(chan T)) and buffered (make(chan T, n)) channels in Go:
1. When does a send or receive block in each case?
2. Why can an early return from a select/timeout leak a goroutine on an unbuffered channel?
3. How do you fix a classic worker timeout leak?`,
			CodeSnippet: `func fetchWithTimeout(ctx context.Context) (string, error) {
	ch := make(chan string) // unbuffered!
	go func() {
		res := slowExternalCall()
		ch <- res // leaks goroutine if ctx times out first
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}`,
			Explanation: `**1. Synchronization Semantics:**
- **Unbuffered channel** (` + "`make(chan T)`" + `): Synchronous rendezvous. A send blocks until another goroutine executes a corresponding receive, and vice versa.
- **Buffered channel** (` + "`make(chan T, N)`" + `): Asynchronous up to capacity ` + "`N`" + `. A send only blocks when the buffer is full (` + "`len == cap`" + `); a receive only blocks when the buffer is empty (` + "`len == 0`" + `).

**2. Why the snippet leaks:**
If ` + "`ctx.Done()`" + ` fires before ` + "`slowExternalCall()`" + ` finishes, ` + "`fetchWithTimeout`" + ` returns and no receiver ever reads from ` + "`ch`" + `. The spawned goroutine blocks forever on ` + "`ch <- res`" + ` and is never garbage-collected.

**3. Fix:**
Use a **buffered channel of size 1** (` + "`make(chan string, 1)`" + `) so the worker can always send its single result without blocking even if the caller left, AND/OR pass ` + "`ctx`" + ` into ` + "`slowExternalCall(ctx)`" + ` with a ` + "`select`" + ` on ` + "`<-ctx.Done()`" + `.`,
			Hints: []string{
				"Think about what happens to a goroutine blocked on a channel send when the caller returns early.",
				"Buffer size 1 decouples a single result send from receiver readiness.",
			},
		},
		{
			Slug:       "go-typed-nil-interface-trap",
			Category:   models.CategoryGo,
			Title:      "The Typed Nil Interface Trap (err != nil)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"interfaces", "errors", "internals"},
			Summary:    "Why does returning a nil pointer of a concrete error type as an `error` interface make `err != nil` evaluate to true?",
			Prompt: `In Go, a developer writes a helper that returns ` + "`*CustomError`" + ` internally, then assigns or returns it as ` + "`error`" + `. Why does ` + "`if err != nil`" + ` succeed even when the pointer is ` + "`nil`" + `?`,
			CodeSnippet: `type CustomError struct{ Msg string }
func (e *CustomError) Error() string { return e.Msg }

func validate(ok bool) error {
	var err *CustomError // nil pointer
	if !ok {
		err = &CustomError{Msg: "invalid"}
	}
	return err // BUG: returns interface(type=*CustomError, value=nil)
}`,
			Explanation: `An interface value in Go is represented internally as a two-word pair: **` + "`(type, value)`" + `** (specifically ` + "`itab`" + `/` + "`_type`" + ` and data pointer).

- An interface is ` + "`nil`" + ` **only when both its dynamic type and dynamic value are nil**.
- When ` + "`validate(true)`" + ` returns ` + "`var err *CustomError = nil`" + ` as an ` + "`error`" + ` interface, Go boxes it into ` + "`(type: *CustomError, value: nil)`" + `.
- Because the type descriptor is non-nil, ` + "`err == nil`" + ` evaluates to **` + "`false`" + `**!

**How to prevent it:**
1. Declare the return variable as the interface type (` + "`var err error`" + `) or explicitly ` + "`return nil`" + ` on success.
2. Never return a concrete pointer variable directly when the function signature returns ` + "`error`" + `.`,
			Hints: []string{
				"Remember Go's internal interface representation: (concrete type, value pointer).",
			},
		},
		{
			Slug:       "go-context-propagation-best-practices",
			Category:   models.CategoryGo,
			Title:      "Context Propagation, Cancellation & Value Rules",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"context", "stdlib", "architecture"},
			Summary:    "Best practices for `context.Context` timeouts, cancellation propagation, and why context.Value should be scoped strictly.",
			Prompt: `Explain the core rules of using ` + "`context.Context`" + ` in production Go services:
1. Why should ` + "`cancel()`" + ` always be deferred?
2. What is the difference between ` + "`context.WithCancel`" + `, ` + "`context.WithTimeout`" + `, and ` + "`context.WithoutCancel`" + ` (Go 1.21+)?
3. Why should ` + "`context.Value`" + ` use unexported key types and avoid carrying optional function parameters?`,
			CodeSnippet: `ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
defer cancel() // always defer even if ctx expires naturally

// Go 1.21+: decouple background audit write from request cancellation
bgCtx := context.WithoutCancel(ctx)`,
			Explanation: `- **Always ` + "`defer cancel()`" + `**: Timers created by ` + "`WithTimeout`" + ` / ` + "`WithDeadline`" + ` stay attached to the parent context until either the deadline fires or ` + "`cancel()`" + ` is called. Deferring ` + "`cancel()`" + ` releases timer and child references immediately when the function returns.
- **` + "`context.WithoutCancel(parent)`" + `** (Go 1.21+): Preserves request-scoped values (like trace IDs) while detaching cancellation/deadline—useful for async audit logs triggered by an HTTP request.
- **` + "`context.Value`" + ` key safety**: Use unexported custom struct types (` + "`type ctxKey struct{}`" + `) instead of plain strings to prevent cross-package key collisions. Reserve ` + "`context.Value`" + ` for cross-cutting request-scoped metadata (trace IDs, auth claims), never required dependencies like DB handles.`,
			Hints: []string{
				"Consider resource cleanup inside parent contexts and key collisions across packages.",
			},
		},
		{
			Slug:       "go-map-internals-concurrency",
			Category:   models.CategoryGo,
			Title:      "Go Map Internals, Non-Addressability & Concurrency",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"maps", "memory", "sync"},
			Summary:    "Why map elements aren't addressable, why concurrent read+write panics fatally, and when to choose sync.RWMutex vs sync.Map.",
			Prompt: `Answer these three common senior Go interview questions about maps:
1. Why does ` + "`&m[\"key\"]`" + ` fail to compile?
2. Why does concurrent read + write on a built-in ` + "`map`" + ` cause an unrecoverable fatal crash rather than a recoverable panic?
3. When is ` + "`sync.RWMutex`" + ` faster than ` + "`sync.Map`" + `, and vice versa?`,
			CodeSnippet: `type User struct{ Name string }
m := map[string]User{"a": {Name: "Ada"}}
// m["a"].Name = "Grace" // Compile error: cannot assign to struct field in map
// Store pointers map[string]*User or reassign the whole struct.`,
			Explanation: `1. **Non-addressability**: As a Go map grows, it incrementally evacuates buckets to new memory locations during writes. Taking a pointer to a value slot (` + "`&m[k]`" + `) would dangle after rehash/evacuation.
2. **Fatal concurrent map crash**: Built-in maps maintain a ` + "`hashWriting`" + ` flag inside the runtime ` + "`hmap`" + ` header. Concurrent read+write triggers ` + "`throw(\"concurrent map read and map write\")`" + `—a runtime fatal error that cannot be caught by ` + "`recover()`" + ` because internal bucket pointers could already be corrupted.
3. **` + "`sync.RWMutex`" + ` vs ` + "`sync.Map`" + `**:
   - Use **` + "`sync.RWMutex`" + ` + regular map** for most workloads (mixed reads/writes, type safety, simpler reasoning).
   - Use **` + "`sync.Map`" + `** specifically for **disjoint-key writes** or **write-once / read-many caches** on high-core-count CPUs where ` + "`RWMutex`" + ` cache-line contention on the atomic reader count degrades scaling.`,
			Hints: []string{
				"Think about bucket evacuation during map growth and CPU cache-line bouncing on RWMutex.",
			},
		},

		// ==================== 2. PHP INTERVIEW QUESTIONS ====================
		{
			Slug:       "php-late-static-binding",
			Category:   models.CategoryPHP,
			Title:      "Late Static Binding: self:: vs static:: vs parent::",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"oop", "lsb", "inheritance"},
			Summary:    "Understand how PHP resolves `self::` at compile/definition time versus `static::` at runtime.",
			Prompt: `What is Late Static Binding (LSB) in PHP? Explain the exact difference between ` + "`self::`" + ` and ` + "`static::`" + ` in an ActiveRecord or Factory inheritance hierarchy.`,
			CodeSnippet: `class Model {
    protected static string $table = 'models';

    public static function tableSelf(): string {
        return self::$table;
    }
    public static function tableStatic(): string {
        return static::$table;
    }
}

class User extends Model {
    protected static string $table = 'users';
}

echo User::tableSelf();   // 'models'
echo User::tableStatic(); // 'users'`,
			Explanation: `- **` + "`self::`" + `** binds to the class in which the method is **lexically defined** (` + "`Model`" + `). Even when called via ` + "`User::tableSelf()`" + `, ` + "`self::$table`" + ` resolves to ` + "`Model::$table`" + `.
- **` + "`static::`" + `** uses **Late Static Binding**: PHP stores the runtime class name of the last *non-forwarding* static call (` + "`User`" + `) and resolves ` + "`static::$table`" + ` to ` + "`User::$table`" + `.
- Note: Forwarding calls (` + "`self::`" + `, ` + "`parent::`" + `, ` + "`static::`" + `) preserve the called class, whereas explicit ` + "`ClassName::method()`" + ` resets the static context.`,
			Hints: []string{
				"Distinguish definition-time class binding from runtime called-class resolution.",
			},
		},
		{
			Slug:       "php-pdo-prepared-statements",
			Category:   models.CategoryPHP,
			Title:      "PDO Prepared Statements & Emulated Prepares Pitfall",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"security", "mysql", "pdo"},
			Summary:    "Why `PDO::ATTR_EMULATE_PREPARES => false` matters in MySQL and what prepared statements cannot parameterize.",
			Prompt: `When connecting PHP PDO to MySQL, why do security engineers set ` + "`PDO::ATTR_EMULATE_PREPARES => false`" + `? Also, what parts of a SQL query CANNOT be bound as parameters?`,
			CodeSnippet: `$pdo = new PDO($dsn, $user, $pass, [
    PDO::ATTR_ERRMODE            => PDO::ERRMODE_EXCEPTION,
    PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
    PDO::ATTR_EMULATE_PREPARES   => false,
]);`,
			Explanation: `1. **Native vs Emulated Prepares**: By default, MySQL PDO sets ` + "`ATTR_EMULATE_PREPARES = true`" + `, meaning PDO interpolates and escapes values in PHP before sending a single SQL string to MySQL. Disabling emulation uses **true binary MySQL prepared statements** (` + "`PREPARE` / `EXECUTE`" + `), separating query syntax from parameter data at the protocol level and preserving native types (ints come back as PHP ints instead of strings).
2. **What CANNOT be parameterized**: Identifiers (table names, column names), ` + "`ORDER BY`" + ` direction (` + "`ASC`/`DESC`" + `), and SQL keywords cannot use ` + "`?`" + ` placeholders. Those must be validated against an explicit **allowlist** (` + "`in_array($col, ['created_at', 'price'], true)`" + `).`,
			Hints: []string{
				"Consider protocol-level separation of query plan and parameters, plus dynamic ORDER BY columns.",
			},
		},
		{
			Slug:       "php-closures-vs-arrow-functions",
			Category:   models.CategoryPHP,
			Title:      "PHP Closures (`use`) vs Arrow Functions (`fn`)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"php8", "closures", "functional"},
			Summary:    "Compare variable capture semantics between traditional anonymous functions and PHP 7.4+/8.x arrow functions.",
			Prompt: `How does variable scoping differ between ` + "`function () use ($x)`" + ` and ` + "`fn() => ...`" + ` in PHP? Can an arrow function mutate an outer variable?`,
			CodeSnippet: `$tax = 0.1;
$fnArrow = fn($price) => $price * (1 + $tax); // auto-captures by value

$count = 0;
$inc = function () use (&$count) {
    $count++;
};`,
			Explanation: `- **Traditional closures (` + "`function ()`" + `)** do NOT inherit outer variables automatically. You must list them explicitly in ` + "`use ($a, &$b)`" + `. Adding ` + "`&`" + ` captures by reference, allowing mutation of the outer variable.
- **Arrow functions (` + "`fn($x) => expr`" + `)** automatically capture any outer variables used in their body **by value** (copy-on-write). They are single-expression only and **cannot capture by reference** to mutate outer scalar variables directly.`,
			Hints: []string{
				"Think about by-value automatic binding vs explicit by-reference `use (&$var)`.",
			},
		},
		{
			Slug:       "php-8-modern-features-fibers-enums",
			Category:   models.CategoryPHP,
			Title:      "PHP 8.1/8.2+ Enums, Readonly Classes & Fibers",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"php8", "enums", "fibers"},
			Summary:    "How Backed Enums, `readonly` properties/classes, and Fibers modernize PHP APIs and async runtimes.",
			Prompt: `Explain three major modern PHP 8.1/8.2 features:
1. Backed Enums vs Pure Enums (and ` + "`tryFrom`" + `).
2. ` + "`readonly`" + ` classes and constructor property promotion for DTOs.
3. What Fibers are (and why they aren't OS threads).`,
			CodeSnippet: `enum OrderStatus: string {
    case Pending = 'pending';
    case Paid = 'paid';
}

readonly class Money {
    public function __construct(
        public int $cents,
        public string $currency,
    ) {}
}`,
			Explanation: `- **Backed Enums** (` + "`enum Foo: string`" + ` or ` + "`int`" + `) map each case to a scalar value and automatically expose ` + "`::from($val)`" + ` (throws ` + "`ValueError`" + `) and ` + "`::tryFrom($val)`" + ` (returns ` + "`null`" + `). Enums can also implement interfaces and define methods.
- **` + "`readonly`" + ` classes** (PHP 8.2) mark every promoted/declared property as write-once after initialization and forbid dynamic properties—ideal for immutable Value Objects and DTOs.
- **Fibers** (PHP 8.1) are full-stack **cooperative coroutines** (lightweight green-thread execution contexts) that can suspend and resume anywhere in the call stack (` + "`Fiber::suspend()`" + `). Event loops like Revolt/ReactPHP/Amp use Fibers to make async I/O look synchronous without callbacks—though execution within a single PHP worker remains single-threaded.`,
			Hints: []string{
				"Focus on type safety for DTOs/Enums and cooperative multitasking for Fibers.",
			},
		},

		// ==================== 3. SQL INTERVIEW QUESTIONS ====================
		{
			Slug:       "sql-window-functions-rank-comparison",
			Category:   models.CategorySQL,
			Title:      "Window Functions: ROW_NUMBER vs RANK vs DENSE_RANK",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"window-functions", "analytics", "mysql8"},
			Summary:    "Exact tie-breaking differences between `ROW_NUMBER()`, `RANK()`, and `DENSE_RANK()` and when to use each.",
			Prompt: "Given salaries `[145000, 132000, 132000, 118000]` in descending order, what values do `ROW_NUMBER()`, `RANK()`, and `DENSE_RANK()` produce? When should you choose `DENSE_RANK()` over `ROW_NUMBER()`?",
			CodeSnippet: `SELECT
    name,
    salary,
    ROW_NUMBER() OVER (ORDER BY salary DESC) AS rn,
    RANK()       OVER (ORDER BY salary DESC) AS rnk,
    DENSE_RANK() OVER (ORDER BY salary DESC) AS drnk
FROM employees;`,
			Explanation: `For salaries ` + "`[145000, 132000, 132000, 118000]`" + `:
- **` + "`ROW_NUMBER()`" + `**: ` + "`1, 2, 3, 4`" + ` — always assigns unique sequential integers; ties get arbitrary order unless you add a deterministic tie-breaker (like ` + "`ORDER BY salary DESC, id ASC`" + `).
- **` + "`RANK()`" + `**: ` + "`1, 2, 2, 4`" + ` — ties receive the same rank, leaving **gaps** (` + "`3`" + ` is skipped).
- **` + "`DENSE_RANK()`" + `**: ` + "`1, 2, 2, 3`" + ` — ties receive the same rank with **no gaps**.

**Rule of thumb:** Use ` + "`DENSE_RANK()`" + ` for "top-N distinct salary tiers" (e.g., 2nd highest salary including all tied earners), and ` + "`ROW_NUMBER()`" + ` for deduplication or keyset pagination.`,
			Hints: []string{
				"Trace what happens to the rank number immediately after a tie.",
			},
		},
		{
			Slug:       "sql-composite-index-leftmost-prefix",
			Category:   models.CategorySQL,
			Title:      "Composite B-Tree Index & Leftmost Prefix Rule",
			Difficulty: "hard",
			Language:   "sql",
			Tags:       []string{"indexes", "performance", "btree"},
			Summary:    "How multi-column B-Tree indexes order keys, why column order matters, and how range conditions stop index usage for trailing columns.",
			Prompt: `Suppose you create ` + "`INDEX idx_orders_cust_status_date (customer_id, status, created_at)`" + ` on ` + "`orders`" + `. Which of these queries can use the index effectively, and why?
1. ` + "`WHERE customer_id = 1 AND status = 'paid' AND created_at >= '2026-01-01'`" + `
2. ` + "`WHERE status = 'paid' AND created_at >= '2026-01-01'`" + `
3. ` + "`WHERE customer_id = 1 AND created_at >= '2026-01-01'`" + `
4. ` + "`WHERE customer_id > 1 AND status = 'paid'`" + ``,
			CodeSnippet: `CREATE INDEX idx_orders_cust_status_date
ON orders (customer_id, status, created_at);`,
			Explanation: "A composite B-Tree sorts rows lexicographically by `(customer_id, status, created_at)`:\n" +
				"1. **Query 1**: Uses **all 3 columns** (`customer_id` equality + `status` equality + `created_at` range). Optimal!\n" +
				"2. **Query 2**: **Cannot use the B-Tree lookup** (missing leading `customer_id`, violates leftmost prefix; MySQL may fall back to full table/index scan).\n" +
				"3. **Query 3**: Uses **`customer_id` only** for range narrowing (`status` is skipped, so `created_at` values aren't contiguous across statuses).\n" +
				"4. **Query 4**: Uses **`customer_id` only**—once a **range** (`>`, `<`, `BETWEEN`) appears on column 1, subsequent columns (`status`) are no longer globally sorted in the B-Tree slice.\n\n" +
				"**Design heuristic:** Put **equality (`=`)** columns first (highest selectivity first), and **range (`>`, `BETWEEN`)** or **`ORDER BY`** columns last.",
			Hints: []string{
				"Visualize a phone book sorted by (LastName, FirstName, City) and test what happens if you skip LastName or do a range on it.",
			},
		},
		{
			Slug:       "sql-null-three-valued-logic-not-in",
			Category:   models.CategorySQL,
			Title:      "Three-Valued Logic & The `NOT IN (SELECT ...)` NULL Trap",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"null", "subqueries", "correctness"},
			Summary:    "Why `NOT IN` silently returns zero rows if the subquery contains even one `NULL`, and how `NOT EXISTS` avoids it.",
			Prompt: `Why does ` + "`SELECT * FROM employees WHERE id NOT IN (SELECT manager_id FROM employees);`" + ` return **0 rows** when ` + "`manager_id`" + ` has a ` + "`NULL`" + ` value? How do you rewrite it safely?`,
			CodeSnippet: `-- Trap: returns 0 rows if any manager_id IS NULL!
SELECT name FROM employees
WHERE id NOT IN (SELECT manager_id FROM employees);

-- Safe alternative:
SELECT e.name FROM employees e
WHERE NOT EXISTS (
    SELECT 1 FROM employees m WHERE m.manager_id = e.id
);`,
			Explanation: `SQL uses **three-valued logic**: ` + "`TRUE`" + `, ` + "`FALSE`" + `, and ` + "`UNKNOWN`" + `.
` + "`id NOT IN (1, 4, NULL)`" + ` expands to:
` + "`id <> 1 AND id <> 4 AND id <> NULL`" + `

Because ` + "`id <> NULL`" + ` evaluates to **` + "`UNKNOWN`" + `**, and ` + "`TRUE AND UNKNOWN`" + ` is **` + "`UNKNOWN`" + `**, the ` + "`WHERE`" + ` filter rejects every single row!

**Safe fixes:**
1. Prefer **` + "`NOT EXISTS`" + `** (semi-anti-join semantics ignore ` + "`NULL`" + ` mismatches cleanly and often optimize better).
2. Or filter ` + "`WHERE manager_id IS NOT NULL`" + ` inside the subquery.`,
			Hints: []string{
				"Expand `x NOT IN (a, NULL)` into boolean `AND` comparisons.",
			},
		},
		{
			Slug:       "sql-acid-isolation-levels",
			Category:   models.CategorySQL,
			Title:      "ACID Isolation Levels, Dirty/Non-Repeatable/Phantom Reads",
			Difficulty: "hard",
			Language:   "sql",
			Tags:       []string{"transactions", "innodb", "mvcc"},
			Summary:    "How MySQL InnoDB implements Repeatable Read with MVCC + Next-Key Locks to prevent phantom reads.",
			Prompt: `Contrast the 4 SQL isolation levels (` + "`READ UNCOMMITTED`" + `, ` + "`READ COMMITTED`" + `, ` + "`REPEATABLE READ`" + `, ` + "`SERIALIZABLE`" + `), and explain how MySQL InnoDB's default (` + "`REPEATABLE READ`" + `) handles consistent reads vs locking reads (` + "`SELECT ... FOR UPDATE`" + `).`,
			CodeSnippet: `START TRANSACTION;
-- Snapshot read (MVCC read-view created at first SELECT):
SELECT balance FROM accounts WHERE id = 42;
-- Locking read (acquires gap + record next-key locks):
SELECT balance FROM accounts WHERE id = 42 FOR UPDATE;
COMMIT;`,
			Explanation: `- **Dirty Read**: Reading uncommitted changes from another transaction (prevented at ` + "`READ COMMITTED`" + `+).
- **Non-Repeatable Read**: Same row returns different values within one transaction (prevented at ` + "`REPEATABLE READ`" + `+ via MVCC transaction read-view in InnoDB).
- **Phantom Read**: Re-running a range query returns newly inserted rows (standard SQL requires ` + "`SERIALIZABLE`" + `, but **InnoDB prevents phantoms at ` + "`REPEATABLE READ`" + `** using MVCC for plain ` + "`SELECT`" + `s and **Next-Key Locks** (record + gap locks) for locking reads like ` + "`FOR UPDATE`" + `).

**Important pitfall:** Never read a balance with a plain ` + "`SELECT`" + ` and then ` + "`UPDATE`" + ` based on that stale snapshot without ` + "`FOR UPDATE`" + ` or an atomic conditional ` + "`UPDATE ... WHERE balance >= amount`" + `!`,
			Hints: []string{
				"Think about MVCC snapshots vs Next-Key (record + gap) locks in InnoDB.",
			},
		},

		// ==================== 4. CODING CHALLENGES ====================
		{
			Slug:       "challenge-two-sum-indices",
			Category:   models.CategoryCodingChallenge,
			Title:      "Two Sum Indices (O(n) Hash Map)",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"arrays", "hash-map", "go"},
			Summary:    "Find the two distinct indices whose elements sum to target in O(n) time.",
			Prompt: `Implement ` + "`twoSum(nums []int, target int) [2]int`" + ` so that it returns the two 0-based indices ` + "`[i, j]`" + ` (` + "`i < j`" + `) where ` + "`nums[i] + nums[j] == target`" + `.

The test harness reads test inputs and checks your output across multiple cases.`,
			StarterCode: `package main

import (
	"fmt"
)

func twoSum(nums []int, target int) [2]int {
	// TODO: return indices [i, j] with i < j in O(n) time
	return [2]int{-1, -1}
}

func main() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
	fmt.Println(twoSum([]int{3, 2, 4}, 6))
	fmt.Println(twoSum([]int{3, 3}, 6))
}`,
			SolutionCode: `package main

import (
	"fmt"
)

func twoSum(nums []int, target int) [2]int {
	seen := make(map[int]int, len(nums))
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			return [2]int{j, i}
		}
		seen[n] = i
	}
	return [2]int{-1, -1}
}

func main() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
	fmt.Println(twoSum([]int{3, 2, 4}, 6))
	fmt.Println(twoSum([]int{3, 3}, 6))
}`,
			ExpectedOutput: "[0 1]\n[1 2]\n[0 1]",
			Explanation: `Store each visited value's index in ` + "`seen[val] = index`" + `. Before inserting ` + "`n`" + `, check whether ` + "`target - n`" + ` already exists in ` + "`seen`" + `. This guarantees ` + "`j < i`" + `, handles duplicates like ` + "`[3, 3]`" + `, and runs in **O(n)** time and **O(n)** space.`,
			Hints: []string{
				"Check `seen[target - n]` BEFORE storing `seen[n] = i` so an element isn't paired with itself.",
			},
			TestCases: []models.TestCase{
				{
					Name:           "Three standard cases",
					ExpectedOutput: "[0 1]\n[1 2]\n[0 1]",
					Description:    "Verifies [2,7,11,15]/9, [3,2,4]/6, and duplicate [3,3]/6.",
				},
			},
		},
		{
			Slug:       "challenge-valid-balanced-brackets",
			Category:   models.CategoryCodingChallenge,
			Title:      "Valid Balanced Parentheses & Brackets",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"stack", "strings", "go"},
			Summary:    "Determine whether a bracket string containing (), [], {} is properly nested and closed.",
			Prompt: `Implement ` + "`isValid(s string) bool`" + ` using a stack to validate strings made of ` + "`( ) [ ] { }`" + `. Every opening bracket must be closed by the matching type in LIFO order.`,
			StarterCode: `package main

import "fmt"

func isValid(s string) bool {
	// TODO: implement stack-based validation
	return false
}

func main() {
	cases := []string{"()", "()[]{}", "(]", "([)]", "{[]}", ""}
	for _, c := range cases {
		fmt.Printf("%q:%v\n", c, isValid(c))
	}
}`,
			SolutionCode: `package main

import "fmt"

func isValid(s string) bool {
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	stack := make([]rune, 0, len(s))
	for _, ch := range s {
		if open, isClose := pairs[ch]; isClose {
			if len(stack) == 0 || stack[len(stack)-1] != open {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, ch)
		}
	}
	return len(stack) == 0
}

func main() {
	cases := []string{"()", "()[]{}", "(]", "([)]", "{[]}", ""}
	for _, c := range cases {
		fmt.Printf("%q:%v\n", c, isValid(c))
	}
}`,
			ExpectedOutput: `"()":true
"()[]{}":true
"(]":false
"([)]":false
"{[]}":true
"":true`,
			Explanation: `Push opening brackets onto a slice stack. On any closing bracket, verify the stack is non-empty and its top matches the expected opener, then pop. Finally return ` + "`len(stack) == 0`" + ` to catch unclosed openers.`,
			Hints: []string{
				"Map each closing bracket to its opening bracket for clean lookup.",
			},
			TestCases: []models.TestCase{
				{
					Name: "Balanced & unbalanced test suite",
					ExpectedOutput: `"()":true
"()[]{}":true
"(]":false
"([)]":false
"{[]}":true
"":true`,
				},
			},
		},
		{
			Slug:       "challenge-merge-intervals",
			Category:   models.CategoryCodingChallenge,
			Title:      "Merge Overlapping Intervals",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"sorting", "intervals", "go"},
			Summary:    "Sort intervals by start time and merge all overlapping ranges.",
			Prompt: `Implement ` + "`mergeIntervals(intervals [][2]int) [][2]int`" + ` to merge all overlapping intervals and return the sorted disjoint intervals.`,
			StarterCode: `package main

import (
	"fmt"
	"sort"
)

func mergeIntervals(intervals [][2]int) [][2]int {
	_ = sort.Slice
	// TODO: sort by start and merge overlapping [start, end]
	return nil
}

func main() {
	fmt.Println(mergeIntervals([][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}))
	fmt.Println(mergeIntervals([][2]int{{1, 4}, {4, 5}}))
	fmt.Println(mergeIntervals([][2]int{{5, 7}, {1, 3}, {2, 6}}))
}`,
			SolutionCode: `package main

import (
	"fmt"
	"sort"
)

func mergeIntervals(intervals [][2]int) [][2]int {
	if len(intervals) == 0 {
		return nil
	}
	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] == intervals[j][0] {
			return intervals[i][1] < intervals[j][1]
		}
		return intervals[i][0] < intervals[j][0]
	})
	merged := [][2]int{intervals[0]}
	for _, cur := range intervals[1:] {
		last := &merged[len(merged)-1]
		if cur[0] <= last[1] {
			if cur[1] > last[1] {
				last[1] = cur[1]
			}
		} else {
			merged = append(merged, cur)
		}
	}
	return merged
}

func main() {
	fmt.Println(mergeIntervals([][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}))
	fmt.Println(mergeIntervals([][2]int{{1, 4}, {4, 5}}))
	fmt.Println(mergeIntervals([][2]int{{5, 7}, {1, 3}, {2, 6}}))
}`,
			ExpectedOutput: "[[1 6] [8 10] [15 18]]\n[[1 5]]\n[[1 7]]",
			Explanation: `Sorting by ` + "`start`" + ` ensures any interval that overlaps the last merged interval must satisfy ` + "`cur[0] <= last[1]`" + `. When it overlaps, extend ` + "`last[1] = max(last[1], cur[1])`" + `. Complexity: **O(n log n)** time.`,
			Hints: []string{
				"Don't forget unsorted input like `[[5,7], [1,3], [2,6]]` and touching boundaries `[1,4], [4,5]`.",
			},
			TestCases: []models.TestCase{
				{
					Name:           "Overlapping, touching, and unsorted intervals",
					ExpectedOutput: "[[1 6] [8 10] [15 18]]\n[[1 5]]\n[[1 7]]",
				},
			},
		},
		{
			Slug:       "challenge-php-group-anagrams",
			Category:   models.CategoryCodingChallenge,
			Title:      "Group Anagrams in PHP",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"arrays", "hashing", "php"},
			Summary:    "Group words that are anagrams of each other while preserving deterministic order.",
			Prompt: `Implement ` + "`groupAnagrams(array $words): array`" + ` in PHP so each group of anagrams is sorted alphabetically and groups are ordered by their first appearance.`,
			StarterCode: `<?php
function groupAnagrams(array $words): array {
    // TODO: group words by canonical sorted character key
    return [];
}

$res = groupAnagrams(['eat', 'tea', 'tan', 'ate', 'nat', 'bat']);
echo json_encode($res) . "\n";`,
			SolutionCode: `<?php
function groupAnagrams(array $words): array {
    $groups = [];
    foreach ($words as $word) {
        $chars = str_split($word);
        sort($chars);
        $key = implode('', $chars);
        $groups[$key][] = $word;
    }
    $result = array_values($groups);
    foreach ($result as &$group) {
        sort($group);
    }
    return $result;
}

$res = groupAnagrams(['eat', 'tea', 'tan', 'ate', 'nat', 'bat']);
echo json_encode($res) . "\n";`,
			ExpectedOutput: `[["ate","eat","tea"],["nat","tan"],["bat"]]`,
			Explanation: `Splitting each word into characters (` + "`str_split`" + `), sorting, and joining gives a canonical key (` + "`'eat' -> 'aet'`" + `). Bucket words in an associative array, then sort each bucket and return ` + "`array_values($groups)`" + `.`,
			Hints: []string{
				"Use `str_split`, `sort`, and `implode` to create a canonical anagram key.",
			},
			TestCases: []models.TestCase{
				{
					Name:           "Standard anagram grouping",
					ExpectedOutput: `[["ate","eat","tea"],["nat","tan"],["bat"]]`,
				},
			},
		},

		// ==================== 5. OUTPUT PREDICTION QUESTIONS ====================
		{
			Slug:       "output-go-slice-append-aliasing",
			Category:   models.CategoryOutputPrediction,
			Title:      "Go Slice Append & Shared Backing Array",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"slices", "memory", "go"},
			Summary:    "Predict what happens when two sub-slices share spare capacity during `append`.",
			Prompt:     `What will the following Go program print to stdout?`,
			CodeSnippet: `package main

import "fmt"

func main() {
	base := make([]int, 2, 4)
	base[0], base[1] = 10, 20

	a := append(base, 30)
	b := append(base, 99)

	fmt.Println(a, b)
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "[10 20 30] [10 20 99]"},
				{ID: "B", Label: "[10 20 99] [10 20 99]"},
				{ID: "C", Label: "[10 20 30] [10 20 30 99]"},
				{ID: "D", Label: "Runtime panic: slice bounds out of range"},
			},
			CorrectOption: "B",
			Explanation: `**Correct Answer: B (` + "`[10 20 99] [10 20 99]`" + `)**

` + "`base`" + ` has ` + "`len=2, cap=4`" + `.
1. ` + "`a := append(base, 30)`" + ` fits inside the existing backing array (` + "`cap=4`" + `), so it writes ` + "`30`" + ` into index ` + "`2`" + ` and returns ` + "`a`" + ` (` + "`len=3`" + `) pointing to the **same backing array**.
2. ` + "`b := append(base, 99)`" + ` ALSO starts from ` + "`base`" + ` (` + "`len=2`" + `), so it writes ` + "`99`" + ` into index ` + "`2`" + `, overwriting ` + "`30`" + `!

**Fix:** Use a **full slice expression** ` + "`base[:2:2]`" + ` to cap capacity at ` + "`2`" + ` before appending.`,
			Hints: []string{
				"Check `cap(base)` before each `append` call.",
			},
		},
		{
			Slug:       "output-go-defer-named-return",
			Category:   models.CategoryOutputPrediction,
			Title:      "Go `defer` Order & Named Return Mutation",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"defer", "functions", "go"},
			Summary:    "Trace LIFO `defer` execution and how deferred closures interact with named return values.",
			Prompt:     `What is the exact output of this Go program?`,
			CodeSnippet: `package main

import "fmt"

func calc() (res int) {
	defer func() { res *= 2 }()
	defer func(x int) { fmt.Print(x, ":") }(res)
	res = 5
	return res + 1
}

func main() {
	fmt.Println(calc())
}`,
			Options: []models.MCQOption{
				{ID: "A", Label: "0:12"},
				{ID: "B", Label: "5:12"},
				{ID: "C", Label: "6:12"},
				{ID: "D", Label: "0:6"},
			},
			CorrectOption: "A",
			Explanation: `**Correct Answer: A (` + "`0:12`" + `)**

Step-by-step trace:
1. ` + "`res`" + ` starts at ` + "`0`" + `.
2. First ` + "`defer`" + ` (` + "`res *= 2`" + `) is pushed onto the defer stack.
3. Second ` + "`defer`" + ` (` + "`fmt.Print(x, \":\")`" + `) **evaluates its argument ` + "`res`" + ` immediately** (` + "`x = 0`" + `) when deferred, then is pushed on top of the stack.
4. ` + "`res = 5`" + `, then ` + "`return res + 1`" + ` assigns ` + "`res = 6`" + `.
5. Deferred functions run in **LIFO order**: first prints ` + "`0:`" + `, then ` + "`res *= 2`" + ` sets ` + "`res = 12`" + `.
6. ` + "`main`" + ` prints ` + "`12`" + ` -> ` + "`0:12`" + `.`,
			Hints: []string{
				"Deferred function arguments are evaluated at the `defer` statement, not at function exit.",
			},
		},
		{
			Slug:       "output-php-foreach-reference-trap",
			Category:   models.CategoryOutputPrediction,
			Title:      "PHP `foreach` By-Reference (&$v) Dangling Reference",
			Difficulty: "hard",
			Language:   "php",
			Tags:       []string{"references", "loops", "php"},
			Summary:    "Predict the infamous PHP bug when reusing `$v` after a `foreach ($arr as &$v)` loop without `unset($v)`.",
			Prompt:     `What does this PHP snippet output?`,
			CodeSnippet: `<?php
$nums = [1, 2, 3];
foreach ($nums as &$n) {
    $n *= 10;
}
foreach ($nums as $n) {
    // empty loop reusing $n
}
echo implode(',', $nums);`,
			Options: []models.MCQOption{
				{ID: "A", Label: "10,20,30"},
				{ID: "B", Label: "10,20,20"},
				{ID: "C", Label: "10,10,10"},
				{ID: "D", Label: "1,2,3"},
			},
			CorrectOption: "B",
			Explanation: `**Correct Answer: B (` + "`10,20,20`" + `)**

After the first loop, ` + "`$nums`" + ` is ` + "`[10, 20, 30]`" + ` AND **` + "`$n`" + ` is still a reference to ` + "`$nums[2]`" + `**!
During the second ` + "`foreach ($nums as $n)`" + `:
- Iteration 1: ` + "`$n = 10`" + ` writes ` + "`10`" + ` into ` + "`$nums[2]`" + ` -> ` + "`[10, 20, 10]`" + `
- Iteration 2: ` + "`$n = 20`" + ` writes ` + "`20`" + ` into ` + "`$nums[2]`" + ` -> ` + "`[10, 20, 20]`" + `
- Iteration 3: ` + "`$n = 20`" + ` (reading the newly overwritten ` + "`$nums[2]`" + `) -> ` + "`[10, 20, 20]`" + `

**Always call ` + "`unset($n);`" + ` immediately after a ` + "`foreach (... as &$n)`" + ` loop.**`,
			Hints: []string{
				"After the first loop ends, `$n` still aliases the last element `$nums[2]`.",
			},
		},
		{
			Slug:       "output-php8-loose-comparison",
			Category:   models.CategoryOutputPrediction,
			Title:      "PHP 8 String-to-Number Loose Comparison (`==`)",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"php8", "types", "comparison"},
			Summary:    "PHP 8.0 changed how `0 == \"abc\"` behaves compared to PHP 7.x. Predict the PHP 8 output.",
			Prompt:     `What does this code print in **PHP 8.2**?`,
			CodeSnippet: `<?php
var_dump(0 == 'php');
var_dump(0 == '');
var_dump(42 == '42abc');`,
			Options: []models.MCQOption{
				{ID: "A", Label: "bool(true), bool(true), bool(true)"},
				{ID: "B", Label: "bool(false), bool(false), bool(false)"},
				{ID: "C", Label: "bool(false), bool(true), bool(false)"},
				{ID: "D", Label: "bool(true), bool(false), bool(true)"},
			},
			CorrectOption: "B",
			Explanation: "**Correct Answer: B (`false, false, false`)**\n\n" +
				"In **PHP 7.x**, non-numeric strings were cast to `0`, making `0 == 'php'` and `0 == ''` evaluate to `true` and `42 == '42abc'` evaluate to `true`.\n" +
				"In **PHP 8.0+**, when comparing a number and a non-numeric string with `==`, PHP converts the **number to a string** and compares strings instead!\n" +
				"- `'0' == 'php'` -> `false`\n" +
				"- `'0' == ''` -> `false`\n" +
				"- `'42' == '42abc'` -> `false`\n" +
				"(Only strictly numeric strings like `'42'` or `' 42 '` compare numerically: `42 == '42'` is `true`).",
			Hints: []string{
				"Remember the PHP 8.0 breaking change for non-numeric string comparisons.",
			},
		},
		{
			Slug:       "output-sql-count-star-vs-column",
			Category:   models.CategoryOutputPrediction,
			Title:      "SQL `COUNT(*)` vs `COUNT(col)` vs `COUNT(DISTINCT col)`",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"aggregation", "null", "sql"},
			Summary:    "Predict aggregate counts when a column contains duplicates and NULLs.",
			Prompt:     "Given `employees.manager_id` values `[NULL, 1, 1, NULL, 4, NULL, 6]`, what does this query return?",
			CodeSnippet: `SELECT
    COUNT(*) AS total,
    COUNT(manager_id) AS with_mgr,
    COUNT(DISTINCT manager_id) AS unique_mgrs
FROM employees;`,
			Options: []models.MCQOption{
				{ID: "A", Label: "total=7, with_mgr=4, unique_mgrs=3"},
				{ID: "B", Label: "total=7, with_mgr=7, unique_mgrs=4"},
				{ID: "C", Label: "total=4, with_mgr=4, unique_mgrs=3"},
				{ID: "D", Label: "total=7, with_mgr=4, unique_mgrs=4"},
			},
			CorrectOption: "A",
			Explanation: "**Correct Answer: A (`total=7, with_mgr=4, unique_mgrs=3`)**\n\n" +
				"- `COUNT(*)` counts **all rows** regardless of NULLs -> `7`.\n" +
				"- `COUNT(manager_id)` ignores `NULL` values -> counts `[1, 1, 4, 6]` -> `4`.\n" +
				"- `COUNT(DISTINCT manager_id)` ignores `NULL` and deduplicates `[1, 4, 6]` -> `3`.",
			Hints: []string{
				"Column-specific aggregates ignore NULLs; `COUNT(*)` counts rows.",
			},
		},

		// ==================== 6. PRACTICAL PROGRAMMING EXERCISES ====================
		{
			Slug:       "practical-sql-customer-revenue-report",
			Category:   models.CategoryPracticalExercise,
			Title:      "E-Commerce Paid Revenue Report (Live MySQL Sandbox)",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"mysql", "joins", "aggregation"},
			Summary:    "Write a MySQL query against the live `customers` and `orders` tables to rank customers by total paid revenue.",
			Prompt: `Using the live sandbox tables:
- ` + "`customers(id, name, email, tier)`" + `
- ` + "`orders(id, customer_id, amount, status, created_at)`" + `

Write a ` + "`SELECT`" + ` query that returns every customer's ` + "`name`" + `, ` + "`paid_orders`" + ` count, and ` + "`total_revenue`" + ` (sum of ` + "`amount`" + ` where ` + "`status = 'paid'`" + `, or ` + "`0.00`" + ` if none), ordered by ` + "`total_revenue DESC, customers.id ASC`" + `.`,
			StarterCode: `SELECT
    c.name,
    COUNT(o.id) AS paid_orders,
    COALESCE(SUM(o.amount), 0.00) AS total_revenue
FROM customers c
-- TODO: LEFT JOIN only 'paid' orders so customers with 0 paid orders still appear!
GROUP BY c.id, c.name
ORDER BY total_revenue DESC, c.id ASC;`,
			SolutionCode: `SELECT
    c.name,
    COUNT(o.id) AS paid_orders,
    COALESCE(SUM(o.amount), 0.00) AS total_revenue
FROM customers c
LEFT JOIN orders o
    ON o.customer_id = c.id AND o.status = 'paid'
GROUP BY c.id, c.name
ORDER BY total_revenue DESC, c.id ASC;`,
			ExpectedOutput: "Acme Corp | 3 | 3550.00\nCloudNine | 1 | 640.00\nBrightLabs | 1 | 420.00\nDeltaSoft | 0 | 0.00",
			Explanation: `Putting ` + "`o.status = 'paid'`" + ` inside the **` + "`LEFT JOIN ... ON`" + `** condition (rather than in ` + "`WHERE`" + `) preserves ` + "`DeltaSoft`" + ` with ` + "`0`" + ` paid orders and ` + "`0.00`" + ` revenue. Putting it in ` + "`WHERE`" + ` would turn the ` + "`LEFT JOIN`" + ` into an ` + "`INNER JOIN`" + ` and drop ` + "`DeltaSoft`" + `.`,
			Hints: []string{
				"Filter `o.status = 'paid'` inside the `ON` clause of `LEFT JOIN`, not in `WHERE`.",
			},
			TestCases: []models.TestCase{
				{
					Name:           "Live MySQL sandbox query result",
					ExpectedOutput: "Acme Corp | 3 | 3550.00\nCloudNine | 1 | 640.00\nBrightLabs | 1 | 420.00\nDeltaSoft | 0 | 0.00",
				},
			},
		},
		{
			Slug:       "practical-sql-department-top-earners",
			Category:   models.CategoryPracticalExercise,
			Title:      "Top Earners Per Department With Ties (Live MySQL)",
			Difficulty: "hard",
			Language:   "sql",
			Tags:       []string{"mysql", "window-functions", "cte"},
			Summary:    "Use a CTE and `DENSE_RANK()` against the live `employees` and `departments` tables to find the top earner(s) in each department.",
			Prompt: `Using the live sandbox tables:
- ` + "`departments(id, name)`" + `
- ` + "`employees(id, name, department_id, salary, manager_id, hired_at)`" + `

Return ` + "`department`" + `, ` + "`employee`" + `, and ` + "`salary`" + ` for the highest-paid employee(s) in each department (including ties), ordered by ` + "`salary DESC, employee ASC`" + `.`,
			StarterCode: `WITH ranked AS (
    SELECT
        d.name AS department,
        e.name AS employee,
        e.salary,
        -- TODO: compute DENSE_RANK partitioned by department
        1 AS rnk
    FROM employees e
    JOIN departments d ON d.id = e.department_id
)
SELECT department, employee, salary
FROM ranked
WHERE rnk = 1
ORDER BY salary DESC, employee ASC;`,
			SolutionCode: `WITH ranked AS (
    SELECT
        d.name AS department,
        e.name AS employee,
        e.salary,
        DENSE_RANK() OVER (PARTITION BY e.department_id ORDER BY e.salary DESC) AS rnk
    FROM employees e
    JOIN departments d ON d.id = e.department_id
)
SELECT department, employee, salary
FROM ranked
WHERE rnk = 1
ORDER BY salary DESC, employee ASC;`,
			ExpectedOutput: "Engineering | Alice Chen | 145000\nPlatform | David Kim | 128000\nProduct | Frank Ortiz | 110000",
			Explanation: `A CTE with ` + "`DENSE_RANK() OVER (PARTITION BY e.department_id ORDER BY e.salary DESC)`" + ` ranks employees independently per department in a single scan. Filtering ` + "`WHERE rnk = 1`" + ` captures all top-tier tied earners cleanly.`,
			Hints: []string{
				"Use `PARTITION BY e.department_id ORDER BY e.salary DESC` inside `DENSE_RANK() OVER (...)`.",
			},
			TestCases: []models.TestCase{
				{
					Name:           "Live MySQL department top earners",
					ExpectedOutput: "Engineering | Alice Chen | 145000\nPlatform | David Kim | 128000\nProduct | Frank Ortiz | 110000",
				},
			},
		},
		{
			Slug:       "practical-go-ttl-cache",
			Category:   models.CategoryPracticalExercise,
			Title:      "Build a Thread-Safe In-Memory TTL Cache (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"concurrency", "mutex", "go"},
			Summary:    "Implement `Set` and `Get` on a mutex-protected cache supporting per-key expiration.",
			Prompt: `Complete the ` + "`TTLCache`" + ` methods ` + "`Set(key, val string, ttl time.Duration)`" + ` and ` + "`Get(key string) (string, bool)`" + ` using ` + "`sync.RWMutex`" + ` so expired entries are never returned.`,
			StarterCode: `package main

import (
	"fmt"
	"sync"
	"time"
)

type entry struct {
	val       string
	expiresAt time.Time
}

type TTLCache struct {
	mu    sync.RWMutex
	items map[string]entry
}

func NewTTLCache() *TTLCache {
	return &TTLCache{items: make(map[string]entry)}
}

func (c *TTLCache) Set(key, val string, ttl time.Duration) {
	// TODO: lock and store entry with time.Now().Add(ttl)
}

func (c *TTLCache) Get(key string) (string, bool) {
	// TODO: read lock, check existence and expiration
	return "", false
}

func main() {
	c := NewTTLCache()
	c.Set("token", "abc123", 120*time.Millisecond)
	c.Set("short", "temp", 30*time.Millisecond)

	v1, ok1 := c.Get("token")
	time.Sleep(60 * time.Millisecond)
	v2, ok2 := c.Get("short")
	v3, ok3 := c.Get("token")
	fmt.Printf("%s:%v|%s:%v|%s:%v\n", v1, ok1, v2, ok2, v3, ok3)
}`,
			SolutionCode: `package main

import (
	"fmt"
	"sync"
	"time"
)

type entry struct {
	val       string
	expiresAt time.Time
}

type TTLCache struct {
	mu    sync.RWMutex
	items map[string]entry
}

func NewTTLCache() *TTLCache {
	return &TTLCache{items: make(map[string]entry)}
}

func (c *TTLCache) Set(key, val string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = entry{val: val, expiresAt: time.Now().Add(ttl)}
}

func (c *TTLCache) Get(key string) (string, bool) {
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(item.expiresAt) {
		return "", false
	}
	return item.val, true
}

func main() {
	c := NewTTLCache()
	c.Set("token", "abc123", 120*time.Millisecond)
	c.Set("short", "temp", 30*time.Millisecond)

	v1, ok1 := c.Get("token")
	time.Sleep(60 * time.Millisecond)
	v2, ok2 := c.Get("short")
	v3, ok3 := c.Get("token")
	fmt.Printf("%s:%v|%s:%v|%s:%v\n", v1, ok1, v2, ok2, v3, ok3)
}`,
			ExpectedOutput: "abc123:true|:false|abc123:true",
			Explanation: `Protecting the underlying map with ` + "`sync.RWMutex`" + ` allows concurrent ` + "`Get`" + ` calls while serializing ` + "`Set`" + `. Checking ` + "`time.Now().After(item.expiresAt)`" + ` enforces strict TTL accuracy even before a background janitor sweeps expired keys.`,
			Hints: []string{
				"Use `c.mu.Lock()` in `Set` and `c.mu.RLock()` in `Get`.",
			},
			TestCases: []models.TestCase{
				{
					Name:           "TTL hit and expiration behavior",
					ExpectedOutput: "abc123:true|:false|abc123:true",
				},
			},
		},
		{
			Slug:       "practical-php-webhook-hmac-verifier",
			Category:   models.CategoryPracticalExercise,
			Title:      "Implement a Timing-Safe Webhook HMAC Verifier (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"security", "hmac", "php"},
			Summary:    "Verify GitHub/Stripe-style `sha256=<hex>` webhook signatures using constant-time comparison.",
			Prompt: `Implement ` + "`verifyWebhookSignature(string $payload, string $headerSig, string $secret): bool`" + ` in PHP:
1. Compute ` + "`'sha256=' . hash_hmac('sha256', $payload, $secret)`" + `.
2. Compare using ` + "`hash_equals`" + ` to prevent timing side-channel attacks.`,
			StarterCode: `<?php
function verifyWebhookSignature(string $payload, string $headerSig, string $secret): bool {
    // TODO: compute HMAC-SHA256 and compare using hash_equals
    return false;
}

$secret = 'whsec_Dnyansons_123';
$body = '{"event":"invoice.paid","amount":4200}';
$validSig = 'sha256=' . hash_hmac('sha256', $body, $secret);

echo (verifyWebhookSignature($body, $validSig, $secret) ? 'PASS' : 'FAIL') . "\n";
echo (verifyWebhookSignature($body, 'sha256=deadbeef', $secret) ? 'PASS' : 'FAIL') . "\n";
echo (verifyWebhookSignature('{"event":"tampered"}', $validSig, $secret) ? 'PASS' : 'FAIL') . "\n";`,
			SolutionCode: `<?php
function verifyWebhookSignature(string $payload, string $headerSig, string $secret): bool {
    if ($headerSig === '' || $secret === '') {
        return false;
    }
    $expected = 'sha256=' . hash_hmac('sha256', $payload, $secret);
    return hash_equals($expected, $headerSig);
}

$secret = 'whsec_Dnyansons_123';
$body = '{"event":"invoice.paid","amount":4200}';
$validSig = 'sha256=' . hash_hmac('sha256', $body, $secret);

echo (verifyWebhookSignature($body, $validSig, $secret) ? 'PASS' : 'FAIL') . "\n";
echo (verifyWebhookSignature($body, 'sha256=deadbeef', $secret) ? 'PASS' : 'FAIL') . "\n";
echo (verifyWebhookSignature('{"event":"tampered"}', $validSig, $secret) ? 'PASS' : 'FAIL') . "\n";`,
			ExpectedOutput: "PASS\nFAIL\nFAIL",
			Explanation: `Standard ` + "`===`" + ` string comparison short-circuits on the first mismatching byte, leaking timing information to attackers. Using **` + "`hash_equals()`" + `** performs constant-time verification over the full HMAC-SHA256 digest.`,
			Hints: []string{
				"Use `hash_hmac('sha256', $payload, $secret)` and `hash_equals($expected, $headerSig)`.",
			},
			TestCases: []models.TestCase{
				{
					Name:           "Valid, forged, and tampered payload checks",
					ExpectedOutput: "PASS\nFAIL\nFAIL",
				},
			},
		},
	}
}
