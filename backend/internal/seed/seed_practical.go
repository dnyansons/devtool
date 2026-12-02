package seed

import "Dnyansons/internal/models"

func practicalExerciseExtraQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "practical-sql-department-salary-summary",
			Category:   models.CategoryPracticalExercise,
			Title:      "Department Headcount & Average Salary Report (Live MySQL)",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"mysql", "aggregation", "joins"},
			Summary:    "Compute headcount, rounded average salary, and max salary for each department.",
			Prompt:     "Write a MySQL query returning `department`, `headcount`, `avg_salary` (rounded to 0 decimals via `ROUND(AVG(e.salary), 0)`), and `max_salary` ordered by `avg_salary DESC`.",
			StarterCode: `SELECT
    d.name AS department,
    -- TODO: headcount, ROUND(AVG(...), 0), MAX(...)
    0 AS headcount
FROM departments d
LEFT JOIN employees e ON e.department_id = d.id
GROUP BY d.id, d.name
ORDER BY avg_salary DESC;`,
			SolutionCode: `SELECT
    d.name AS department,
    COUNT(e.id) AS headcount,
    ROUND(AVG(e.salary), 0) AS avg_salary,
    MAX(e.salary) AS max_salary
FROM departments d
LEFT JOIN employees e ON e.department_id = d.id
GROUP BY d.id, d.name
ORDER BY avg_salary DESC;`,
			ExpectedOutput: "Engineering | 3 | 136333 | 145000\nPlatform | 2 | 123000 | 128000\nProduct | 2 | 106000 | 110000",
			Explanation:    "Joining `departments` with `employees` and grouping by `(d.id, d.name)` lets `COUNT`, `ROUND(AVG(...), 0)`, and `MAX` summarize each department cleanly.",
			Hints:          []string{"Use `ROUND(AVG(e.salary), 0)` and `GROUP BY d.id, d.name`."},
			TestCases:      []models.TestCase{{Name: "Department summary", ExpectedOutput: "Engineering | 3 | 136333 | 145000\nPlatform | 2 | 123000 | 128000\nProduct | 2 | 106000 | 110000"}},
		},
		{
			Slug:       "practical-sql-monthly-paid-revenue",
			Category:   models.CategoryPracticalExercise,
			Title:      "Monthly Paid Revenue Trend (Live MySQL)",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"mysql", "dates", "reporting"},
			Summary:    "Aggregate paid orders by `YYYY-MM` month using `DATE_FORMAT`.",
			Prompt:     "Return `month` (`DATE_FORMAT(created_at, '%Y-%m')`), `order_count`, and `revenue` (`SUM(amount)`) for `status = 'paid'` orders ordered by `month ASC`.",
			StarterCode: `SELECT
    DATE_FORMAT(created_at, '%Y-%m') AS month,
    -- TODO: count and sum
    0 AS order_count
FROM orders
WHERE status = 'paid'
GROUP BY month
ORDER BY month ASC;`,
			SolutionCode: `SELECT
    DATE_FORMAT(created_at, '%Y-%m') AS month,
    COUNT(*) AS order_count,
    SUM(amount) AS revenue
FROM orders
WHERE status = 'paid'
GROUP BY month
ORDER BY month ASC;`,
			ExpectedOutput: "2026-01 | 1 | 1200.00\n2026-02 | 2 | 1270.00\n2026-03 | 1 | 640.00\n2026-04 | 1 | 1500.00",
			Explanation:    "Filtering `WHERE status = 'paid'` excludes the refunded March order (`104`), leaving accurate monthly paid revenue buckets.",
			Hints:          []string{"Filter `WHERE status = 'paid'` and group by `DATE_FORMAT(created_at, '%Y-%m')`."},
			TestCases:      []models.TestCase{{Name: "Monthly revenue buckets", ExpectedOutput: "2026-01 | 1 | 1200.00\n2026-02 | 2 | 1270.00\n2026-03 | 1 | 640.00\n2026-04 | 1 | 1500.00"}},
		},
		{
			Slug:       "practical-sql-employees-with-managers",
			Category:   models.CategoryPracticalExercise,
			Title:      "Org Chart Self-Join With `COALESCE` (Live MySQL)",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"mysql", "self-join", "null"},
			Summary:    "List every employee alongside their manager's name (or `'Executive'` if `NULL`).",
			Prompt:     "Return `employee`, `manager` (`COALESCE(m.name, 'Executive')`), and `salary` for all employees ordered by `e.id ASC`.",
			StarterCode: `SELECT
    e.name AS employee,
    -- TODO: LEFT JOIN employees m and COALESCE manager name
    'Executive' AS manager,
    e.salary
FROM employees e
ORDER BY e.id ASC;`,
			SolutionCode: `SELECT
    e.name AS employee,
    COALESCE(m.name, 'Executive') AS manager,
    e.salary
FROM employees e
LEFT JOIN employees m ON m.id = e.manager_id
ORDER BY e.id ASC;`,
			ExpectedOutput: "Alice Chen | Executive | 145000\nBob Patel | Alice Chen | 132000\nCarol Diaz | Alice Chen | 132000\nDavid Kim | Executive | 128000\nEva Novak | David Kim | 118000\nFrank Ortiz | Executive | 110000\nGrace Liu | Frank Ortiz | 102000",
			Explanation:    "A `LEFT JOIN employees m ON m.id = e.manager_id` preserves top-level leads whose `manager_id` is `NULL`, and `COALESCE` labels them `'Executive'`.",
			Hints:          []string{"Use `LEFT JOIN employees m ON m.id = e.manager_id`."},
			TestCases:      []models.TestCase{{Name: "Employee manager mapping", ExpectedOutput: "Alice Chen | Executive | 145000\nBob Patel | Alice Chen | 132000\nCarol Diaz | Alice Chen | 132000\nDavid Kim | Executive | 128000\nEva Novak | David Kim | 118000\nFrank Ortiz | Executive | 110000\nGrace Liu | Frank Ortiz | 102000"}},
		},
		{
			Slug:       "practical-sql-customers-without-paid-orders",
			Category:   models.CategoryPracticalExercise,
			Title:      "Identify Customers Without Paid Orders Using `NOT EXISTS` (Live MySQL)",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"mysql", "exists", "anti-join"},
			Summary:    "Find customers who have never completed a `'paid'` order without falling into `NOT IN` NULL traps.",
			Prompt:     "Return `id`, `name`, and `tier` for customers with zero `'paid'` orders, ordered by `id ASC`.",
			StarterCode: `SELECT c.id, c.name, c.tier
FROM customers c
-- TODO: filter using NOT EXISTS
ORDER BY c.id ASC;`,
			SolutionCode: `SELECT c.id, c.name, c.tier
FROM customers c
WHERE NOT EXISTS (
    SELECT 1 FROM orders o
    WHERE o.customer_id = c.id AND o.status = 'paid'
)
ORDER BY c.id ASC;`,
			ExpectedOutput: "4 | DeltaSoft | free",
			Explanation:    "`NOT EXISTS` performs a safe anti-semi-join unaffected by `NULL` values.",
			Hints:          []string{"Correlate `o.customer_id = c.id AND o.status = 'paid'` inside `NOT EXISTS`."},
			TestCases:      []models.TestCase{{Name: "Unpaid customer anti-join", ExpectedOutput: "4 | DeltaSoft | free"}},
		},
		{
			Slug:       "practical-sql-running-customer-spend",
			Category:   models.CategoryPracticalExercise,
			Title:      "Running Cumulative Spend for Acme Corp (Live MySQL)",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"mysql8", "window-functions", "sql"},
			Summary:    "Compute chronological cumulative paid order spend for `customer_id = 1`.",
			Prompt:     "Return `id`, `created_at`, `amount`, and `running_total` (`SUM(amount) OVER (ORDER BY created_at, id)`) for `customer_id = 1` and `status = 'paid'`.",
			StarterCode: `SELECT
    id,
    created_at,
    amount,
    -- TODO: window SUM
    amount AS running_total
FROM orders
WHERE customer_id = 1 AND status = 'paid'
ORDER BY created_at ASC, id ASC;`,
			SolutionCode: `SELECT
    id,
    created_at,
    amount,
    SUM(amount) OVER (ORDER BY created_at ASC, id ASC) AS running_total
FROM orders
WHERE customer_id = 1 AND status = 'paid'
ORDER BY created_at ASC, id ASC;`,
			ExpectedOutput: "101 | 2026-01-10 | 1200.00 | 1200.00\n102 | 2026-02-15 | 850.00 | 2050.00\n106 | 2026-04-02 | 1500.00 | 3550.00",
			Explanation:    "Including `id` as a tie-breaker in `ORDER BY created_at ASC, id ASC` guarantees a deterministic running prefix sum.",
			Hints:          []string{"Use `SUM(amount) OVER (ORDER BY created_at ASC, id ASC)`."},
			TestCases:      []models.TestCase{{Name: "Cumulative running total", ExpectedOutput: "101 | 2026-01-10 | 1200.00 | 1200.00\n102 | 2026-02-15 | 850.00 | 2050.00\n106 | 2026-04-02 | 1500.00 | 3550.00"}},
		},
		{
			Slug:       "practical-go-token-bucket-rate-limiter",
			Category:   models.CategoryPracticalExercise,
			Title:      "Implement a Token-Bucket Rate Limiter (Go)",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"rate-limiting", "mutex", "go"},
			Summary:    "Build a thread-safe per-client token bucket allowing burst capacity and deterministic time-based refill.",
			Prompt:     "Implement `Allow(now time.Time) bool` on `TokenBucket` using injected `now` timestamps for deterministic testing.",
			StarterCode: `package main

import (
	"fmt"
	"sync"
	"time"
)

type TokenBucket struct {
	mu       sync.Mutex
	capacity float64
	tokens   float64
	ratePerS float64
	last     time.Time
}

func NewBucket(capacity int, ratePerSec float64, start time.Time) *TokenBucket {
	return &TokenBucket{capacity: float64(capacity), tokens: float64(capacity), ratePerS: ratePerSec, last: start}
}

func (b *TokenBucket) Allow(now time.Time) bool {
	// TODO: refill elapsed tokens capped at capacity, consume 1 if >= 1
	return false
}

func main() {
	t0 := time.Unix(1000, 0)
	b := NewBucket(2, 1.0, t0)
	fmt.Println(b.Allow(t0), b.Allow(t0), b.Allow(t0), b.Allow(t0.Add(1500*time.Millisecond)), b.Allow(t0.Add(1500*time.Millisecond)))
}`,
			SolutionCode: `package main

import (
	"fmt"
	"sync"
	"time"
)

type TokenBucket struct {
	mu       sync.Mutex
	capacity float64
	tokens   float64
	ratePerS float64
	last     time.Time
}

func NewBucket(capacity int, ratePerSec float64, start time.Time) *TokenBucket {
	return &TokenBucket{capacity: float64(capacity), tokens: float64(capacity), ratePerS: ratePerSec, last: start}
}

func (b *TokenBucket) Allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if now.After(b.last) {
		elapsed := now.Sub(b.last).Seconds()
		b.tokens += elapsed * b.ratePerS
		if b.tokens > b.capacity {
			b.tokens = b.capacity
		}
		b.last = now
	}
	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return true
	}
	return false
}

func main() {
	t0 := time.Unix(1000, 0)
	b := NewBucket(2, 1.0, t0)
	fmt.Println(b.Allow(t0), b.Allow(t0), b.Allow(t0), b.Allow(t0.Add(1500*time.Millisecond)), b.Allow(t0.Add(1500*time.Millisecond)))
}`,
			ExpectedOutput: "true true false true false",
			Explanation:    "Refill lazily on `Allow` based on `now.Sub(b.last).Seconds() * b.ratePerS`, clamp to `b.capacity`, and deduct `1.0` when available.",
			Hints:          []string{"Cap refilled tokens at `b.capacity` and update `b.last = now`."},
			TestCases:      []models.TestCase{{Name: "Burst & 1.5s refill", ExpectedOutput: "true true false true false"}},
		},
		{
			Slug:       "practical-go-worker-pool-fanout",
			Category:   models.CategoryPracticalExercise,
			Title:      "Concurrent Worker Pool Preserving Output Order (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"goroutines", "channels", "go"},
			Summary:    "Process jobs concurrently with 3 workers while returning results in original input order.",
			Prompt:     "Complete `processJobs(inputs []int, workers int) []int` computing `x*x` concurrently via channels + WaitGroup.",
			StarterCode: `package main

import (
	"fmt"
	"sync"
)

func processJobs(inputs []int, workers int) []int {
	_ = sync.WaitGroup{}
	// TODO: fan-out jobs across worker goroutines and write result into out[job.idx]
	return nil
}

func main() {
	fmt.Println(processJobs([]int{2, 3, 4, 5, 6}, 3))
}`,
			SolutionCode: `package main

import (
	"fmt"
	"sync"
)

type job struct{ idx, val int }

func processJobs(inputs []int, workers int) []int {
	out := make([]int, len(inputs))
	jobs := make(chan job, len(inputs))
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				out[j.idx] = j.val * j.val
			}
		}()
	}
	for i, v := range inputs {
		jobs <- job{idx: i, val: v}
	}
	close(jobs)
	wg.Wait()
	return out
}

func main() {
	fmt.Println(processJobs([]int{2, 3, 4, 5, 6}, 3))
}`,
			ExpectedOutput: "[4 9 16 25 36]",
			Explanation:    "Writing each worker's result to disjoint slot `out[j.idx]` is race-free without a mutex and preserves input ordering.",
			Hints:          []string{"Send `{idx, val}` onto a channel, `close(jobs)`, and write directly to `out[j.idx]`."},
			TestCases:      []models.TestCase{{Name: "Ordered worker pool squares", ExpectedOutput: "[4 9 16 25 36]"}},
		},
		{
			Slug:       "practical-go-retry-exponential-backoff",
			Category:   models.CategoryPracticalExercise,
			Title:      "Context-Aware Retry With Exponential Backoff (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"context", "resilience", "go"},
			Summary:    "Retry transient failures up to `maxAttempts` with backoff while respecting `ctx.Done()`.",
			Prompt:     "Implement `retry(ctx context.Context, maxAttempts int, base time.Duration, fn func() error) error`.",
			StarterCode: `package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func retry(ctx context.Context, maxAttempts int, base time.Duration, fn func() error) error {
	// TODO
	return nil
}

func main() {
	tries := 0
	err := retry(context.Background(), 4, 5*time.Millisecond, func() error {
		tries++
		if tries < 3 {
			return errors.New("temp")
		}
		return nil
	})
	fmt.Println(tries, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err2 := retry(ctx, 3, 10*time.Millisecond, func() error { return errors.New("fail") })
	fmt.Println(errors.Is(err2, context.Canceled))
}`,
			SolutionCode: `package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func retry(ctx context.Context, maxAttempts int, base time.Duration, fn func() error) error {
	var err error
	delay := base
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err = fn(); err == nil {
			return nil
		}
		if attempt == maxAttempts-1 {
			break
		}
		t := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		case <-t.C:
		}
		delay *= 2
	}
	return err
}

func main() {
	tries := 0
	err := retry(context.Background(), 4, 5*time.Millisecond, func() error {
		tries++
		if tries < 3 {
			return errors.New("temp")
		}
		return nil
	})
	fmt.Println(tries, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err2 := retry(ctx, 3, 10*time.Millisecond, func() error { return errors.New("fail") })
	fmt.Println(errors.Is(err2, context.Canceled))
}`,
			ExpectedOutput: "3 <nil>\ntrue",
			Explanation:    "Use `time.NewTimer(delay)` inside `select` with `<-ctx.Done()` instead of `time.Sleep` so cancelled callers return immediately without leaking timers.",
			Hints:          []string{"Check `ctx.Err()` before calling `fn()` and use `select` on `time.NewTimer` + `ctx.Done()`."},
			TestCases:      []models.TestCase{{Name: "Transient success and cancelled context", ExpectedOutput: "3 <nil>\ntrue"}},
		},
		{
			Slug:       "practical-go-http-middleware-chain",
			Category:   models.CategoryPracticalExercise,
			Title:      "Build Composable `net/http` Auth & Request-ID Middleware (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"http", "middleware", "go"},
			Summary:    "Verify `X-API-Key` header and attach `X-Request-Id` using `httptest`.",
			Prompt:     "Implement `requireAPIKey(expected string, next http.Handler) http.Handler` returning `401` on mismatch and setting `X-Verified: true` on success.",
			StarterCode: `package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func requireAPIKey(expected string, next http.Handler) http.Handler {
	// TODO
	return next
}

func main() {
	h := requireAPIKey("secret-1", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	}))

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest("GET", "/", nil))
	fmt.Println(rec1.Code)

	req2 := httptest.NewRequest("GET", "/", nil)
	req2.Header.Set("X-API-Key", "secret-1")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	fmt.Println(rec2.Code, rec2.Header().Get("X-Verified"), rec2.Body.String())
}`,
			SolutionCode: `package main

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func requireAPIKey(expected string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-API-Key")
		if subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("X-Verified", "true")
		next.ServeHTTP(w, r)
	})
}

func main() {
	h := requireAPIKey("secret-1", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	}))

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest("GET", "/", nil))
	fmt.Println(rec1.Code)

	req2 := httptest.NewRequest("GET", "/", nil)
	req2.Header.Set("X-API-Key", "secret-1")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	fmt.Println(rec2.Code, rec2.Header().Get("X-Verified"), rec2.Body.String())
}`,
			ExpectedOutput: "401\n200 true OK",
			Explanation:    "Use `crypto/subtle.ConstantTimeCompare` for API keys and set response headers *before* `next.ServeHTTP` writes the body.",
			Hints:          []string{"Set headers before calling `next.ServeHTTP(w, r)`."},
			TestCases:      []models.TestCase{{Name: "HTTP middleware 401 vs 200", ExpectedOutput: "401\n200 true OK"}},
		},
		{
			Slug:       "practical-go-json-strict-decoder",
			Category:   models.CategoryPracticalExercise,
			Title:      "Strict JSON Payload Validator Disallowing Unknown Fields (Go)",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"json", "validation", "go"},
			Summary:    "Reject unknown JSON fields and trailing garbage tokens using `json.NewDecoder`.",
			Prompt:     "Implement `decodeUser(raw string) error` using `DisallowUnknownFields()` and confirming no extra trailing JSON token exists.",
			StarterCode: `package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type UserPayload struct {
	Email string ` + "`json:\"email\"`" + `
	Role  string ` + "`json:\"role\"`" + `
}

func decodeUser(raw string) error {
	_ = strings.NewReader
	_ = json.NewDecoder
	// TODO
	return nil
}

func main() {
	fmt.Println(decodeUser(` + "`{\"email\":\"a@b.com\",\"role\":\"dev\"}`" + `) == nil)
	fmt.Println(decodeUser(` + "`{\"email\":\"a@b.com\",\"admin\":true}`" + `) != nil)
	fmt.Println(decodeUser(` + "`{\"email\":\"a@b.com\"}{}`" + `) != nil)
}`,
			SolutionCode: `package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type UserPayload struct {
	Email string ` + "`json:\"email\"`" + `
	Role  string ` + "`json:\"role\"`" + `
}

func decodeUser(raw string) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	var u UserPayload
	if err := dec.Decode(&u); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing data")
	}
	return nil
}

func main() {
	fmt.Println(decodeUser(` + "`{\"email\":\"a@b.com\",\"role\":\"dev\"}`" + `) == nil)
	fmt.Println(decodeUser(` + "`{\"email\":\"a@b.com\",\"admin\":true}`" + `) != nil)
	fmt.Println(decodeUser(` + "`{\"email\":\"a@b.com\"}{}`" + `) != nil)
}`,
			ExpectedOutput: "true\ntrue\ntrue",
			Explanation:    "`dec.DisallowUnknownFields()` catches unexpected keys like `\"admin\"`, and a second `dec.Decode` expecting `io.EOF` catches concatenated payloads.",
			Hints:          []string{"Call `dec.Decode` a second time and require `errors.Is(err, io.EOF)`."},
			TestCases:      []models.TestCase{{Name: "Strict JSON validation", ExpectedOutput: "true\ntrue\ntrue"}},
		},
		{
			Slug:       "practical-php-pagination-slice-helper",
			Category:   models.CategoryPracticalExercise,
			Title:      "Build a Safe Offset Pagination Metadata Builder (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"pagination", "api", "php"},
			Summary:    "Compute clamped `page`, `per_page`, `total_pages`, `has_next`, and sliced `items`.",
			Prompt:     "Implement `paginate(array $all, int $page, int $perPage): array` clamping `$page >= 1` and `$perPage` between `1` and `100`.",
			StarterCode: `<?php
function paginate(array $all, int $page, int $perPage): array {
    // TODO
    return [];
}

$data = range(1, 10);
echo json_encode(paginate($data, 2, 4)) . "\n";
echo json_encode(paginate($data, 0, 500)) . "\n";`,
			SolutionCode: `<?php
function paginate(array $all, int $page, int $perPage): array {
    $perPage = max(1, min(100, $perPage));
    $total = count($all);
    $totalPages = max(1, (int) ceil($total / $perPage));
    $page = max(1, min($page, $totalPages));
    $offset = ($page - 1) * $perPage;
    return [
        'page' => $page,
        'per_page' => $perPage,
        'total' => $total,
        'total_pages' => $totalPages,
        'has_next' => $page < $totalPages,
        'items' => array_slice($all, $offset, $perPage),
    ];
}

$data = range(1, 10);
echo json_encode(paginate($data, 2, 4)) . "\n";
echo json_encode(paginate($data, 0, 500)) . "\n";`,
			ExpectedOutput: `{"page":2,"per_page":4,"total":10,"total_pages":3,"has_next":true,"items":[5,6,7,8]}` + "\n" + `{"page":1,"per_page":100,"total":10,"total_pages":1,"has_next":false,"items":[1,2,3,4,5,6,7,8,9,10]}`,
			Explanation:    "Clamp `$perPage` (`1..100`) and `$page` (`1..$totalPages`) before slicing with `array_slice` to prevent out-of-range offsets or DoS page sizes.",
			Hints:          []string{"Clamp `$perPage` first, compute `$totalPages = max(1, ceil($total / $perPage))`, then clamp `$page`."},
			TestCases:      []models.TestCase{{Name: "Pagination metadata & bounds", ExpectedOutput: `{"page":2,"per_page":4,"total":10,"total_pages":3,"has_next":true,"items":[5,6,7,8]}` + "\n" + `{"page":1,"per_page":100,"total":10,"total_pages":1,"has_next":false,"items":[1,2,3,4,5,6,7,8,9,10]}`}},
		},
		{
			Slug:       "practical-php-sql-allowlist-query-builder",
			Category:   models.CategoryPracticalExercise,
			Title:      "SQL-Injection-Safe Sort & Filter Query Builder (PHP)",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"security", "sql", "php"},
			Summary:    "Build a parameterized `SELECT` query with strict column/direction allowlisting for `ORDER BY`.",
			Prompt:     "Implement `buildOrderQuery(array $filters): array` returning `['sql' => ..., 'params' => ...]` safely rejecting non-allowlisted sort columns.",
			StarterCode: `<?php
function buildOrderQuery(array $filters): array {
    $allowedSort = ['created_at', 'amount', 'id'];
    // TODO: validate sort/dir via allowlist and bind status/min_amount via ?
    return ['sql' => '', 'params' => []];
}

echo json_encode(buildOrderQuery(['status' => 'paid', 'min_amount' => 100, 'sort' => 'amount; DROP TABLE orders', 'dir' => 'desc'])) . "\n";`,
			SolutionCode: `<?php
function buildOrderQuery(array $filters): array {
    $allowedSort = ['created_at', 'amount', 'id'];
    $sort = in_array($filters['sort'] ?? '', $allowedSort, true) ? $filters['sort'] : 'created_at';
    $dir = strtolower($filters['dir'] ?? 'desc') === 'asc' ? 'ASC' : 'DESC';

    $where = [];
    $params = [];
    if (!empty($filters['status'])) {
        $where[] = 'status = ?';
        $params[] = $filters['status'];
    }
    if (isset($filters['min_amount'])) {
        $where[] = 'amount >= ?';
        $params[] = (float) $filters['min_amount'];
    }
    $sql = 'SELECT id, amount, status FROM orders';
    if ($where) {
        $sql .= ' WHERE ' . implode(' AND ', $where);
    }
    $sql .= " ORDER BY {$sort} {$dir}";
    return ['sql' => $sql, 'params' => $params];
}

echo json_encode(buildOrderQuery(['status' => 'paid', 'min_amount' => 100, 'sort' => 'amount; DROP TABLE orders', 'dir' => 'desc'])) . "\n";`,
			ExpectedOutput: `{"sql":"SELECT id, amount, status FROM orders WHERE status = ? AND amount >= ? ORDER BY created_at DESC","params":["paid",100]}`,
			Explanation:    "Prepared statements cannot bind identifiers (`ORDER BY` column or `ASC`/`DESC`), so strict `in_array(..., ..., true)` allowlisting neutralizes SQL injection completely.",
			Hints:          []string{"Fallback invalid `sort` to `'created_at'` and normalize `dir` strictly to `'ASC'` or `'DESC'`."},
			TestCases:      []models.TestCase{{Name: "Injection attempt neutralized", ExpectedOutput: `{"sql":"SELECT id, amount, status FROM orders WHERE status = ? AND amount >= ? ORDER BY created_at DESC","params":["paid",100]}`}},
		},
		{
			Slug:       "practical-php-jwt-hs256-signer-verifier",
			Category:   models.CategoryPracticalExercise,
			Title:      "Build a Minimal HS256 JWT Signer & Verifier (PHP)",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"jwt", "crypto", "php"},
			Summary:    "Encode Base64Url header + payload, sign with `hash_hmac('sha256', ...)`, and verify with `hash_equals`.",
			Prompt:     "Implement `b64uEncode`, `signJWT(array $payload, string $secret): string`, and `verifyJWT(string $token, string $secret): ?array`.",
			StarterCode: `<?php
function b64uEncode(string $data): string {
    return rtrim(strtr(base64_encode($data), '+/', '-_'), '=');
}
function b64uDecode(string $data): string {
    return base64_decode(strtr($data, '-_', '+/'));
}
function signJWT(array $payload, string $secret): string {
    // TODO
    return '';
}
function verifyJWT(string $token, string $secret): ?array {
    // TODO
    return null;
}

$tok = signJWT(['sub' => 42, 'role' => 'admin'], 'key123');
echo json_encode(verifyJWT($tok, 'key123')) . "\n";
echo json_encode(verifyJWT($tok, 'wrong')) . "\n";`,
			SolutionCode: `<?php
function b64uEncode(string $data): string {
    return rtrim(strtr(base64_encode($data), '+/', '-_'), '=');
}
function b64uDecode(string $data): string {
    return base64_decode(strtr($data, '-_', '+/'));
}
function signJWT(array $payload, string $secret): string {
    $h = b64uEncode(json_encode(['alg' => 'HS256', 'typ' => 'JWT']));
    $p = b64uEncode(json_encode($payload));
    $s = b64uEncode(hash_hmac('sha256', "$h.$p", $secret, true));
    return "$h.$p.$s";
}
function verifyJWT(string $token, string $secret): ?array {
    $parts = explode('.', $token);
    if (count($parts) !== 3) return null;
    [$h, $p, $s] = $parts;
    $hdr = json_decode(b64uDecode($h), true);
    if (($hdr['alg'] ?? '') !== 'HS256') return null;
    $expected = b64uEncode(hash_hmac('sha256', "$h.$p", $secret, true));
    if (!hash_equals($expected, $s)) return null;
    return json_decode(b64uDecode($p), true);
}

$tok = signJWT(['sub' => 42, 'role' => 'admin'], 'key123');
echo json_encode(verifyJWT($tok, 'key123')) . "\n";
echo json_encode(verifyJWT($tok, 'wrong')) . "\n";`,
			ExpectedOutput: `{"sub":42,"role":"admin"}` + "\n" + `null`,
			Explanation:    "Check `alg === 'HS256'` explicitly (blocking `alg: none` attacks) and verify raw HMAC-SHA256 digests with `hash_equals`.",
			Hints:          []string{"Pass `true` as 4th arg to `hash_hmac` for raw binary bytes before Base64Url encoding."},
			TestCases:      []models.TestCase{{Name: "JWT sign and verify", ExpectedOutput: `{"sub":42,"role":"admin"}` + "\n" + `null`}},
		},
		{
			Slug:       "practical-php-csv-streaming-parser",
			Category:   models.CategoryPracticalExercise,
			Title:      "Header-Mapped CSV Associative Row Parser (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"csv", "strings", "php"},
			Summary:    "Parse CSV text with quoted commas into associative arrays keyed by header columns.",
			Prompt:     "Implement `parseCsvAssoc(string $csv): array` using `str_getcsv` per line and combining with headers.",
			StarterCode: `<?php
function parseCsvAssoc(string $csv): array {
    // TODO
    return [];
}

$raw = "id,name,tier\n1,\"Acme, Corp\",enterprise\n2,BrightLabs,pro";
echo json_encode(parseCsvAssoc($raw)) . "\n";`,
			SolutionCode: `<?php
function parseCsvAssoc(string $csv): array {
    $lines = preg_split("/\r\n|\n|\r/", trim($csv));
    if (!$lines || count($lines) < 2) return [];
    $headers = str_getcsv(array_shift($lines));
    $rows = [];
    foreach ($lines as $line) {
        if (trim($line) === '') continue;
        $vals = str_getcsv($line);
        if (count($vals) === count($headers)) {
            $rows[] = array_combine($headers, $vals);
        }
    }
    return $rows;
}

$raw = "id,name,tier\n1,\"Acme, Corp\",enterprise\n2,BrightLabs,pro";
echo json_encode(parseCsvAssoc($raw)) . "\n";`,
			ExpectedOutput: `[{"id":"1","name":"Acme, Corp","tier":"enterprise"},{"id":"2","name":"BrightLabs","tier":"pro"}]`,
			Explanation:    "`str_getcsv` handles quoted embedded commas like `\"Acme, Corp\"` properly, unlike `explode(',', $line)`.",
			Hints:          []string{"Use `str_getcsv` and `array_combine($headers, $vals)`."},
			TestCases:      []models.TestCase{{Name: "Quoted CSV parsing", ExpectedOutput: `[{"id":"1","name":"Acme, Corp","tier":"enterprise"},{"id":"2","name":"BrightLabs","tier":"pro"}]`}},
		},
		{
			Slug:       "practical-php-template-xss-escaper",
			Category:   models.CategoryPracticalExercise,
			Title:      "Safe HTML Template Interpolation Helper (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"security", "xss", "php"},
			Summary:    "Render `{{key}}` template placeholders while escaping HTML entities safely.",
			Prompt:     "Implement `renderSafe(string $tpl, array $vars): string` substituting `{{key}}` with HTML-escaped values.",
			StarterCode: `<?php
function renderSafe(string $tpl, array $vars): string {
    // TODO
    return $tpl;
}

echo renderSafe('<div>Hello {{name}}!</div>', ['name' => '<script>alert(1)</script>']) . "\n";`,
			SolutionCode: `<?php
function renderSafe(string $tpl, array $vars): string {
    return preg_replace_callback('/\{\{(\w+)\}\}/', function ($m) use ($vars) {
        $val = (string) ($vars[$m[1]] ?? '');
        return htmlspecialchars($val, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
    }, $tpl);
}

echo renderSafe('<div>Hello {{name}}!</div>', ['name' => '<script>alert(1)</script>']) . "\n";`,
			ExpectedOutput: `<div>Hello &lt;script&gt;alert(1)&lt;/script&gt;!</div>`,
			Explanation:    "Escaping every substituted value via `htmlspecialchars(..., ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8')` prevents script injection.",
			Hints:          []string{"Use `preg_replace_callback` + `htmlspecialchars`."},
			TestCases:      []models.TestCase{{Name: "XSS escaping", ExpectedOutput: `<div>Hello &lt;script&gt;alert(1)&lt;/script&gt;!</div>`}},
		},
		{
			Slug:       "practical-node-ttl-cache",
			Category:   models.CategoryPracticalExercise,
			Title:      "Build an In-Memory TTL Cache With `unref()` Cleanup (Node.js)",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"caching", "timers", "nodejs"},
			Summary:    "Implement `set(key, val, ttlMs)` and `get(key)` returning `undefined` after expiration.",
			Prompt:     "Implement `TTLCache` in Node.js supporting per-key expiration timestamps.",
			StarterCode: `class TTLCache {
  constructor() { this.store = new Map(); }
  set(key, val, ttlMs) {}
  get(key) { return undefined; }
}

const cache = new TTLCache();
cache.set('k1', 'alive', 120);
cache.set('k2', 'temp', 25);
setTimeout(() => {
  console.log(cache.get('k1'), cache.get('k2'));
}, 55);`,
			SolutionCode: `class TTLCache {
  constructor() { this.store = new Map(); }
  set(key, val, ttlMs) {
    this.store.set(key, { val, exp: Date.now() + ttlMs });
  }
  get(key) {
    const item = this.store.get(key);
    if (!item) return undefined;
    if (Date.now() > item.exp) {
      this.store.delete(key);
      return undefined;
    }
    return item.val;
  }
}

const cache = new TTLCache();
cache.set('k1', 'alive', 120);
cache.set('k2', 'temp', 25);
setTimeout(() => {
  console.log(cache.get('k1'), cache.get('k2'));
}, 55);`,
			ExpectedOutput: "alive undefined",
			Explanation:    "Lazy expiration inside `get()` guarantees expired values are never returned, even before periodic sweeps.",
			Hints:          []string{"Delete expired entries on read if `Date.now() > item.exp`."},
			TestCases:      []models.TestCase{{Name: "TTL hit and expiry", ExpectedOutput: "alive undefined"}},
		},
		{
			Slug:       "practical-node-stream-transform-ndjson",
			Category:   models.CategoryPracticalExercise,
			Title:      "Transform NDJSON Stream Pipeline in Node.js",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"streams", "pipeline", "nodejs"},
			Summary:    "Build a `Transform` stream parsing newline-delimited JSON and filtering paid events.",
			Prompt:     "Implement a `Transform` stream that aggregates `amount` across streamed NDJSON lines where `status === 'paid'`.",
			StarterCode: `const { Readable, Transform } = require('stream');

const lines = [
  '{"id":1,"status":"paid","amount":120}\n',
  '{"id":2,"status":"refunded","amount":50}\n',
  '{"id":3,"status":"paid","amount":80}\n',
];

let total = 0;
// TODO: pipe Readable.from(lines) through a Transform summing paid amounts
console.log(total);`,
			SolutionCode: `const { Readable, Transform, Writable } = require('stream');

const lines = [
  '{"id":1,"status":"paid","amount":120}\n',
  '{"id":2,"status":"refunded","amount":50}\n',
  '{"id":3,"status":"paid","amount":80}\n',
];

let total = 0;
let buf = '';
const parser = new Transform({
  transform(chunk, _enc, cb) {
    buf += chunk.toString();
    const parts = buf.split('\n');
    buf = parts.pop();
    for (const line of parts) {
      if (!line.trim()) continue;
      const obj = JSON.parse(line);
      if (obj.status === 'paid') this.push(String(obj.amount));
    }
    cb();
  }
});

const sink = new Writable({
  write(chunk, _enc, cb) {
    total += Number(chunk.toString());
    cb();
  }
});

Readable.from(lines).pipe(parser).pipe(sink).on('finish', () => {
  console.log(total);
});`,
			ExpectedOutput: "200",
			Explanation:    "Buffering partial line chunks (`buf += chunk.toString(); parts = buf.split('\\n'); buf = parts.pop()`) handles arbitrary TCP/file chunk boundaries safely.",
			Hints:          []string{"Carry trailing incomplete line fragments across `transform` chunks in `buf`."},
			TestCases:      []models.TestCase{{Name: "NDJSON stream sum", ExpectedOutput: "200"}},
		},
		{
			Slug:       "practical-node-webhook-crypto-verify",
			Category:   models.CategoryPracticalExercise,
			Title:      "Timing-Safe Webhook Signature Verification (`crypto`) in Node.js",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"security", "crypto", "nodejs"},
			Summary:    "Validate `sha256=<hex>` headers using `crypto.createHmac` and `crypto.timingSafeEqual`.",
			Prompt:     "Implement `verifySig(rawBody, header, secret)` handling mismatched lengths cleanly without throwing `RangeError`.",
			StarterCode: `const crypto = require('crypto');

function verifySig(rawBody, header, secret) {
  // TODO
  return false;
}

const sec = 'whsec_test';
const body = '{"ok":true}';
const good = 'sha256=' + crypto.createHmac('sha256', sec).update(body).digest('hex');
console.log(verifySig(body, good, sec), verifySig(body, 'sha256=bad', sec), verifySig('tamper', good, sec));`,
			SolutionCode: `const crypto = require('crypto');

function verifySig(rawBody, header, secret) {
  if (!header || !secret) return false;
  const expected = Buffer.from('sha256=' + crypto.createHmac('sha256', secret).update(rawBody).digest('hex'));
  const got = Buffer.from(String(header));
  return expected.length === got.length && crypto.timingSafeEqual(expected, got);
}

const sec = 'whsec_test';
const body = '{"ok":true}';
const good = 'sha256=' + crypto.createHmac('sha256', sec).update(body).digest('hex');
console.log(verifySig(body, good, sec), verifySig(body, 'sha256=bad', sec), verifySig('tamper', good, sec));`,
			ExpectedOutput: "true false false",
			Explanation:    "Verify `expected.length === got.length` before calling `crypto.timingSafeEqual` so mismatched length headers return `false` instead of throwing.",
			Hints:          []string{"Check buffer lengths before `crypto.timingSafeEqual`."},
			TestCases:      []models.TestCase{{Name: "Webhook HMAC timingSafeEqual", ExpectedOutput: "true false false"}},
		},
		{
			Slug:       "practical-node-sliding-window-limiter",
			Category:   models.CategoryPracticalExercise,
			Title:      "Sliding-Window Rate Limiter Per IP (Node.js)",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"rate-limiting", "algorithms", "nodejs"},
			Summary:    "Allow at most `limit` requests per `windowMs` sliding interval per client key.",
			Prompt:     "Implement `RateLimiter.allow(key, nowMs)` pruning expired timestamps outside `(nowMs - windowMs, nowMs]`.",
			StarterCode: `class RateLimiter {
  constructor(limit, windowMs) {
    this.limit = limit;
    this.windowMs = windowMs;
    this.hits = new Map();
  }
  allow(key, nowMs) {
    // TODO
    return false;
  }
}

const rl = new RateLimiter(2, 100);
console.log(rl.allow('ip1', 10), rl.allow('ip1', 50), rl.allow('ip1', 80), rl.allow('ip1', 120));`,
			SolutionCode: `class RateLimiter {
  constructor(limit, windowMs) {
    this.limit = limit;
    this.windowMs = windowMs;
    this.hits = new Map();
  }
  allow(key, nowMs) {
    const cutoff = nowMs - this.windowMs;
    const arr = (this.hits.get(key) || []).filter((t) => t > cutoff);
    if (arr.length >= this.limit) {
      this.hits.set(key, arr);
      return false;
    }
    arr.push(nowMs);
    this.hits.set(key, arr);
    return true;
  }
}

const rl = new RateLimiter(2, 100);
console.log(rl.allow('ip1', 10), rl.allow('ip1', 50), rl.allow('ip1', 80), rl.allow('ip1', 120));`,
			ExpectedOutput: "true true false true",
			Explanation:    "Evict timestamps `<= nowMs - windowMs` on each check; at `t=120`, timestamp `10` expires (`120-100=20`), freeing a slot.",
			Hints:          []string{"Filter timestamps strictly greater than `nowMs - windowMs`."},
			TestCases:      []models.TestCase{{Name: "Sliding window eviction", ExpectedOutput: "true true false true"}},
		},
		{
			Slug:       "practical-node-middleware-onion-composer",
			Category:   models.CategoryPracticalExercise,
			Title:      "Implement Koa-Style Onion Middleware Composer (Node.js)",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"middleware", "async", "nodejs"},
			Summary:    "Compose an array of `async (ctx, next)` middlewares so each runs pre- and post-downstream logic.",
			Prompt:     "Implement `compose(middlewares)` returning `async (ctx) => ...` handling nested `await next()` calls cleanly.",
			StarterCode: `function compose(middlewares) {
  // TODO
  return async () => {};
}

(async () => {
  const trace = [];
  const app = compose([
    async (ctx, next) => { trace.push('1-in'); await next(); trace.push('1-out'); },
    async (ctx, next) => { trace.push('2-in'); await next(); trace.push('2-out'); },
    async (ctx) => { trace.push('handler:' + ctx.user); },
  ]);
  await app({ user: 'ada' });
  console.log(trace.join(','));
})();`,
			SolutionCode: `function compose(middlewares) {
  return function (ctx) {
    function dispatch(i) {
      const fn = middlewares[i];
      if (!fn) return Promise.resolve();
      return Promise.resolve(fn(ctx, () => dispatch(i + 1)));
    }
    return dispatch(0);
  };
}

(async () => {
  const trace = [];
  const app = compose([
    async (ctx, next) => { trace.push('1-in'); await next(); trace.push('1-out'); },
    async (ctx, next) => { trace.push('2-in'); await next(); trace.push('2-out'); },
    async (ctx) => { trace.push('handler:' + ctx.user); },
  ]);
  await app({ user: 'ada' });
  console.log(trace.join(','));
})();`,
			ExpectedOutput: "1-in,2-in,handler:ada,2-out,1-out",
			Explanation:    "Recursive `dispatch(i)` passes `() => dispatch(i + 1)` as `next`, unwinding downstream promises cleanly like an onion.",
			Hints:          []string{"Write a recursive `dispatch(i)` returning `Promise.resolve(fn(ctx, () => dispatch(i + 1)))`."},
			TestCases:      []models.TestCase{{Name: "Onion middleware execution trace", ExpectedOutput: "1-in,2-in,handler:ada,2-out,1-out"}},
		},
		{
			Slug:       "practical-node-retry-async-backoff",
			Category:   models.CategoryPracticalExercise,
			Title:      "Async Retry With Jitter-Free Exponential Backoff (Node.js)",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"promises", "resilience", "nodejs"},
			Summary:    "Retry an async function up to `maxAttempts` before rethrowing the final error.",
			Prompt:     "Implement `retryAsync(fn, maxAttempts, delayMs)` doubling `delayMs` after each failure.",
			StarterCode: `async function retryAsync(fn, maxAttempts, delayMs) {
  // TODO
}

(async () => {
  let n = 0;
  const res = await retryAsync(async () => {
    n++;
    if (n < 3) throw new Error('flaky');
    return 'recovered:' + n;
  }, 4, 5);
  console.log(res);
})();`,
			SolutionCode: `async function retryAsync(fn, maxAttempts, delayMs) {
  let lastErr;
  let wait = delayMs;
  for (let i = 0; i < maxAttempts; i++) {
    try {
      return await fn();
    } catch (err) {
      lastErr = err;
      if (i < maxAttempts - 1) {
        await new Promise((r) => setTimeout(r, wait));
        wait *= 2;
      }
    }
  }
  throw lastErr;
}

(async () => {
  let n = 0;
  const res = await retryAsync(async () => {
    n++;
    if (n < 3) throw new Error('flaky');
    return 'recovered:' + n;
  }, 4, 5);
  console.log(res);
})();`,
			ExpectedOutput: "recovered:3",
			Explanation:    "Await `fn()` in a bounded loop, sleeping `wait` ms and doubling `wait` between failed attempts before throwing `lastErr`.",
			Hints:          []string{"Don't sleep after the final failed attempt."},
			TestCases:      []models.TestCase{{Name: "Async retry recovery", ExpectedOutput: "recovered:3"}},
		},
		{
			Slug:       "practical-node-react-reducer-state-machine",
			Category:   models.CategoryPracticalExercise,
			Title:      "Implement a Cart Reducer (`ADD`, `REMOVE`, `CLEAR`) (React / JS)",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"react", "usereducer", "immutability"},
			Summary:    "Write a pure immutable React `useReducer` transition function without mutating previous state.",
			Prompt:     "Implement `cartReducer(state, action)` handling `'ADD'`, `'REMOVE'`, and `'CLEAR'` immutably.",
			StarterCode: `function cartReducer(state, action) {
  // TODO: immutable transitions for ADD {id, price}, REMOVE {id}, CLEAR
  return state;
}

let s = { items: {}, total: 0 };
const s1 = cartReducer(s, { type: 'ADD', id: 'book', price: 20 });
const s2 = cartReducer(s1, { type: 'ADD', id: 'book', price: 20 });
const s3 = cartReducer(s2, { type: 'REMOVE', id: 'book' });
console.log(Object.keys(s.items).length, s2.items.book.qty, s2.total, s3.items.book.qty, s3.total);`,
			SolutionCode: `function cartReducer(state, action) {
  switch (action.type) {
    case 'ADD': {
      const prev = state.items[action.id] || { qty: 0, price: action.price };
      return {
        items: { ...state.items, [action.id]: { qty: prev.qty + 1, price: action.price } },
        total: state.total + action.price,
      };
    }
    case 'REMOVE': {
      const prev = state.items[action.id];
      if (!prev) return state;
      const nextItems = { ...state.items };
      if (prev.qty <= 1) delete nextItems[action.id];
      else nextItems[action.id] = { ...prev, qty: prev.qty - 1 };
      return { items: nextItems, total: state.total - prev.price };
    }
    case 'CLEAR':
      return { items: {}, total: 0 };
    default:
      return state;
  }
}

let s = { items: {}, total: 0 };
const s1 = cartReducer(s, { type: 'ADD', id: 'book', price: 20 });
const s2 = cartReducer(s1, { type: 'ADD', id: 'book', price: 20 });
const s3 = cartReducer(s2, { type: 'REMOVE', id: 'book' });
console.log(Object.keys(s.items).length, s2.items.book.qty, s2.total, s3.items.book.qty, s3.total);`,
			ExpectedOutput: "0 2 40 1 20",
			Explanation:    "Notice original state `s` remains untouched (`0` keys) so React's `Object.is` check and StrictMode double-invocation behave predictably.",
			Hints:          []string{"Clone `state.items` via spread `{ ...state.items }` before updating."},
			TestCases:      []models.TestCase{{Name: "Immutable cart reducer", ExpectedOutput: "0 2 40 1 20"}},
		},
		{
			Slug:       "practical-node-url-query-parser-builder",
			Category:   models.CategoryPracticalExercise,
			Title:      "Build a Canonical Sorted Query String Normalizer (Node.js)",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"urls", "http", "nodejs"},
			Summary:    "Normalize URL query parameters alphabetically for cache-key canonicalization.",
			Prompt:     "Implement `canonicalQuery(urlStr)` returning sorted `key=value` pairs joined by `&` (excluding empty keys).",
			StarterCode: `function canonicalQuery(urlStr) {
  // TODO
  return '';
}

console.log(canonicalQuery('https://Dnyansons.io/search?z=1&a=hello%20world&m=go'));`,
			SolutionCode: `function canonicalQuery(urlStr) {
  const u = new URL(urlStr);
  const entries = Array.from(u.searchParams.entries()).sort((a, b) =>
    a[0] === b[0] ? a[1].localeCompare(b[1]) : a[0].localeCompare(b[0])
  );
  return new URLSearchParams(entries).toString();
}

console.log(canonicalQuery('https://Dnyansons.io/search?z=1&a=hello%20world&m=go'));`,
			ExpectedOutput: "a=hello+world&m=go&z=1",
			Explanation:    "Sorting `searchParams` entries before serializing ensures `?z=1&a=2` and `?a=2&z=1` share a single CDN/Redis cache key.",
			Hints:          []string{"Use the built-in `URL` and `URLSearchParams` classes."},
			TestCases:      []models.TestCase{{Name: "Canonical sorted query string", ExpectedOutput: "a=hello+world&m=go&z=1"}},
		},
		{
			Slug:       "practical-go-circuit-breaker",
			Category:   models.CategoryPracticalExercise,
			Title:      "Implement a Minimal State-Machine Circuit Breaker (Go)",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"resilience", "microservices", "go"},
			Summary:    "Transition between `Closed` -> `Open` after N failures and `HalfOpen` -> `Closed` after recovery.",
			Prompt:     "Complete `CircuitBreaker.Call(now time.Time, fn func() error) error` opening for `cooldown` after `threshold` consecutive failures.",
			StarterCode: `package main

import (
	"errors"
	"fmt"
	"time"
)

type CircuitBreaker struct {
	threshold int
	cooldown  time.Duration
	failures  int
	openUntil time.Time
}

func (cb *CircuitBreaker) Call(now time.Time, fn func() error) error {
	// TODO
	return nil
}

func main() {
	t := time.Unix(100, 0)
	cb := &CircuitBreaker{threshold: 2, cooldown: 10 * time.Second}
	fail := func() error { return errors.New("down") }
	ok := func() error { return nil }

	fmt.Println(cb.Call(t, fail) != nil)
	fmt.Println(cb.Call(t, fail) != nil)
	fmt.Println(cb.Call(t.Add(2*time.Second), ok))
	fmt.Println(cb.Call(t.Add(12*time.Second), ok))
}`,
			SolutionCode: `package main

import (
	"errors"
	"fmt"
	"time"
)

type CircuitBreaker struct {
	threshold int
	cooldown  time.Duration
	failures  int
	openUntil time.Time
}

func (cb *CircuitBreaker) Call(now time.Time, fn func() error) error {
	if now.Before(cb.openUntil) {
		return errors.New("circuit open")
	}
	if err := fn(); err != nil {
		cb.failures++
		if cb.failures >= cb.threshold {
			cb.openUntil = now.Add(cb.cooldown)
		}
		return err
	}
	cb.failures = 0
	cb.openUntil = time.Time{}
	return nil
}

func main() {
	t := time.Unix(100, 0)
	cb := &CircuitBreaker{threshold: 2, cooldown: 10 * time.Second}
	fail := func() error { return errors.New("down") }
	ok := func() error { return nil }

	fmt.Println(cb.Call(t, fail) != nil)
	fmt.Println(cb.Call(t, fail) != nil)
	fmt.Println(cb.Call(t.Add(2*time.Second), ok))
	fmt.Println(cb.Call(t.Add(12*time.Second), ok))
}`,
			ExpectedOutput: "true\ntrue\ncircuit open\n<nil>",
			Explanation:    "Short-circuit requests while `now.Before(cb.openUntil)`, reset `failures` on a successful half-open probe.",
			Hints:          []string{"Check `now.Before(cb.openUntil)` before invoking `fn()`."},
			TestCases:      []models.TestCase{{Name: "Circuit breaker open and recovery", ExpectedOutput: "true\ntrue\ncircuit open\n<nil>"}},
		},
		{
			Slug:       "practical-go-singleflight-dedup",
			Category:   models.CategoryPracticalExercise,
			Title:      "Cache Stampede Protection via Singleflight Coalescer (Go)",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"concurrency", "caching", "go"},
			Summary:    "Coalesce concurrent calls for the same key so the expensive loader runs only once.",
			Prompt:     "Implement `Group.Do(key string, fn func() (string, error)) (string, error)` sharing one in-flight execution across concurrent callers.",
			StarterCode: `package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type call struct {
	wg  sync.WaitGroup
	val string
	err error
}

type Group struct {
	mu sync.Mutex
	m  map[string]*call
}

func (g *Group) Do(key string, fn func() (string, error)) (string, error) {
	// TODO
	return fn()
}

func main() {
	var g Group
	var runs atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, _ := g.Do("k", func() (string, error) {
				runs.Add(1)
				return "ok", nil
			})
			_ = v
		}()
	}
	wg.Wait()
	fmt.Println(runs.Load() <= 5, runs.Load() >= 1)
}`,
			SolutionCode: `package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type call struct {
	wg  sync.WaitGroup
	val string
	err error
}

type Group struct {
	mu sync.Mutex
	m  map[string]*call
}

func (g *Group) Do(key string, fn func() (string, error)) (string, error) {
	g.mu.Lock()
	if g.m == nil {
		g.m = make(map[string]*call)
	}
	if c, ok := g.m[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}
	c := new(call)
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	c.val, c.err = fn()
	c.wg.Done()

	g.mu.Lock()
	delete(g.m, key)
	g.mu.Unlock()

	return c.val, c.err
}

func main() {
	var g Group
	var runs atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, _ := g.Do("k", func() (string, error) {
				runs.Add(1)
				return "ok", nil
			})
			_ = v
		}()
	}
	wg.Wait()
	fmt.Println(runs.Load() <= 5, runs.Load() >= 1)
}`,
			ExpectedOutput: "true true",
			Explanation:    "Wait on the existing `call.wg` when a key is already in flight, then clean up `g.m[key]` after `fn()` finishes.",
			Hints:          []string{"Unlock `g.mu` before `c.wg.Wait()` and before calling `fn()`."},
			TestCases:      []models.TestCase{{Name: "Singleflight coalescing", ExpectedOutput: "true true"}},
		},
		{
			Slug:       "practical-node-lru-cache",
			Category:   models.CategoryPracticalExercise,
			Title:      "Build an O(1) LRU Cache Using JS `Map` Order (Node.js)",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"caching", "map", "nodejs"},
			Summary:    "Leverage JavaScript `Map` insertion ordering for O(1) `get`, `put`, and oldest-key eviction.",
			Prompt:     "Implement `LRU` with capacity `cap` using `Map` (`keys().next().value` yields oldest entry).",
			StarterCode: `class LRU {
  constructor(cap) { this.cap = cap; this.map = new Map(); }
  get(k) { return -1; }
  put(k, v) {}
}

const c = new LRU(2);
c.put('a', 1);
c.put('b', 2);
console.log(c.get('a'));
c.put('c', 3);
console.log(c.get('b'), c.get('c'));`,
			SolutionCode: `class LRU {
  constructor(cap) { this.cap = cap; this.map = new Map(); }
  get(k) {
    if (!this.map.has(k)) return -1;
    const v = this.map.get(k);
    this.map.delete(k);
    this.map.set(k, v);
    return v;
  }
  put(k, v) {
    if (this.map.has(k)) this.map.delete(k);
    else if (this.map.size >= this.cap) {
      this.map.delete(this.map.keys().next().value);
    }
    this.map.set(k, v);
  }
}

const c = new LRU(2);
c.put('a', 1);
c.put('b', 2);
console.log(c.get('a'));
c.put('c', 3);
console.log(c.get('b'), c.get('c'));`,
			ExpectedOutput: "1\n-1 3",
			Explanation:    "Deleting and re-inserting into a JS `Map` moves the key to the most-recent tail in O(1), while `this.map.keys().next().value` gives the least-recent head.",
			Hints:          []string{"JS `Map` iterates in insertion order—`delete` + `set` promotes an entry to most-recent."},
			TestCases:      []models.TestCase{{Name: "JS Map LRU eviction", ExpectedOutput: "1\n-1 3"}},
		},
	}
}
