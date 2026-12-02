package seed

import "Dnyansons/internal/models"

func sqlExtraQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "sql-where-vs-having",
			Category:   models.CategorySQL,
			Title:      "`WHERE` vs `HAVING` & Logical Query Execution Order",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"basics", "aggregation", "execution-order"},
			Summary:    "Logical evaluation order of SQL clauses and why filtering before `GROUP BY` outperforms `HAVING`.",
			Prompt:     "What is the logical execution order of `SELECT`, `FROM`, `JOIN`, `WHERE`, `GROUP BY`, `HAVING`, `ORDER BY`, and `LIMIT`? When must you use `HAVING` instead of `WHERE`?",
			CodeSnippet: `SELECT customer_id, SUM(amount) AS total
FROM orders
WHERE status = 'paid'          -- filters raw rows BEFORE grouping
GROUP BY customer_id
HAVING SUM(amount) >= 1000;    -- filters aggregated groups AFTER grouping`,
			Explanation: "**Logical Execution Order:** `FROM / JOIN` -> `WHERE` -> `GROUP BY` -> `HAVING` -> `SELECT` (window functions) -> `DISTINCT` -> `ORDER BY` -> `LIMIT / OFFSET`.\n\n" +
				"- Put non-aggregate filters (e.g., `status = 'paid'`) in **`WHERE`** so MySQL uses indexes and discards non-matching rows *before* grouping.\n" +
				"- Use **`HAVING`** only for predicates on **aggregated values** (`SUM(amount) >= 1000`, `COUNT(*) > 1`).",
			Hints: []string{"Notice why `WHERE` cannot reference `SELECT` aliases or `SUM(...)`."},
		},
		{
			Slug:       "sql-covering-index-index-only-scan",
			Category:   models.CategorySQL,
			Title:      "Covering Indexes (`Using index`) & Avoiding Double B-Tree Lookups",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"indexes", "innodb", "performance"},
			Summary:    "How a covering secondary index satisfies queries directly without touching the clustered table.",
			Prompt:     "In MySQL InnoDB, why does `SELECT status, created_at FROM orders WHERE customer_id = 1` run dramatically faster with `INDEX (customer_id, status, created_at)` than `INDEX (customer_id)`?",
			CodeSnippet: `EXPLAIN SELECT customer_id, status, created_at
FROM orders WHERE customer_id = 1;
-- Extra: Using index  (no clustered PK table lookup needed!)`,
			Explanation: "In InnoDB, secondary indexes store `(indexed_columns..., primary_key)`.\n" +
				"- With `INDEX(customer_id)`, MySQL finds matching PKs in the secondary tree and then performs **random PK lookups** into the clustered table to read `status` and `created_at`.\n" +
				"- With a **covering index** `(customer_id, status, created_at)`, all requested columns reside inside the secondary index leaf pages (`Extra: Using index` in `EXPLAIN`), eliminating table lookups completely.",
			Hints: []string{"Look for `Extra: Using index` in MySQL `EXPLAIN`."},
		},
		{
			Slug:       "sql-keyset-vs-offset-pagination",
			Category:   models.CategorySQL,
			Title:      "Keyset (Cursor) Pagination vs Deep `OFFSET` Performance",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"pagination", "performance", "indexes"},
			Summary:    "Why `LIMIT 20 OFFSET 100000` degrades linearly and how keyset pagination stays O(log n).",
			Prompt:     "Why does `SELECT * FROM orders ORDER BY id DESC LIMIT 20 OFFSET 200000` get progressively slower on deep pages, and how do you rewrite it using keyset pagination?",
			CodeSnippet: `-- Slow deep offset (reads and discards 200,020 rows):
SELECT id, amount FROM orders ORDER BY id DESC LIMIT 20 OFFSET 200000;

-- Fast O(log n) keyset pagination:
SELECT id, amount FROM orders WHERE id < 450120 ORDER BY id DESC LIMIT 20;`,
			Explanation: "- **`OFFSET 200000`** forces the database to scan, sort/count, and **discard** 200,000 rows before returning 20—O(N) latency, plus duplicate/skipped rows if new rows are inserted.\n" +
				"- **Keyset (cursor) pagination** (`WHERE (created_at, id) < (?, ?)`) seeks directly to the cursor position via the B-Tree index in **O(log n)** time regardless of page depth and prevents row-shift drift.",
			Hints: []string{"Think about discarding 200,000 rows vs seeking directly to `id < last_id`."},
		},
		{
			Slug:       "sql-clustered-vs-secondary-index-innodb",
			Category:   models.CategorySQL,
			Title:      "InnoDB Clustered Index vs Secondary Index & UUID Pitfall",
			Difficulty: "hard",
			Language:   "sql",
			Tags:       []string{"innodb", "uuid", "indexes"},
			Summary:    "Why random UUIDv4 primary keys fragment InnoDB clustered B-Trees while UUIDv7 / AUTO_INCREMENT stays sequential.",
			Prompt:     "How does InnoDB store table rows inside the clustered index, and why do random UUIDv4 primary keys hurt write throughput and secondary index size?",
			CodeSnippet: `-- Random UUIDv4 PK causes random B-Tree page splits & bloats every secondary index!
-- Prefer BIGINT AUTO_INCREMENT or time-ordered BINARY(16) UUIDv7.`,
			Explanation: "- In InnoDB, table data rows live directly inside the **Primary Key's B-Tree leaf pages** (the **clustered index**), and **every secondary index stores a copy of the PK** as its row pointer.\n" +
				"- **UUIDv4 drawbacks:** (1) Random inserts cause frequent B-Tree page splits and low buffer-pool locality, (2) a 36-byte `CHAR(36)` PK bloats *every* secondary index.\n" +
				"- **Mitigations:** Use `BIGINT UNSIGNED AUTO_INCREMENT` (with an indexed UUID public ID) or **UUIDv7** stored as `BINARY(16)` for monotonic inserts.",
			Hints: []string{"Remember InnoDB stores the PK in every secondary index leaf."},
		},
		{
			Slug:       "sql-cte-vs-subquery-vs-temp-table",
			Category:   models.CategorySQL,
			Title:      "CTEs (`WITH`), Recursive CTEs, Subqueries & Derived Tables",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"cte", "recursive", "mysql8"},
			Summary:    "Write hierarchical tree queries with Recursive CTEs and understand CTE optimization in MySQL 8.",
			Prompt:     "How does a Recursive CTE traverse an `employees(id, name, manager_id)` org chart, and what protects against infinite cycles?",
			CodeSnippet: `WITH RECURSIVE org AS (
    SELECT id, name, manager_id, 0 AS depth
    FROM employees WHERE manager_id IS NULL
    UNION ALL
    SELECT e.id, e.name, e.manager_id, o.depth + 1
    FROM employees e
    JOIN org o ON e.manager_id = o.id
    WHERE o.depth < 10
)
SELECT * FROM org;`,
			Explanation: "A **Recursive CTE** has two parts joined by `UNION ALL`: (1) the non-recursive **anchor member** (root nodes) and (2) the **recursive member** referencing the CTE itself until an iteration produces zero rows.\n" +
				"- Adding `WHERE o.depth < 10` (plus `cte_max_recursion_depth` in MySQL 8) guards against accidental cyclic graphs.\n" +
				"- Non-recursive CTEs improve readability and can be merged into the outer query by MySQL 8's optimizer (`derived_merge`) or materialized when referenced multiple times.",
			Hints: []string{"Structure it as Anchor Query `UNION ALL` Recursive Step."},
		},
		{
			Slug:       "sql-left-join-filter-on-vs-where",
			Category:   models.CategorySQL,
			Title:      "`LEFT JOIN`: Filtering in `ON` vs Filtering in `WHERE`",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"joins", "null", "correctness"},
			Summary:    "Why putting a right-table filter in `WHERE` silently converts a `LEFT JOIN` into an `INNER JOIN`.",
			Prompt:     "Compare Query A (`LEFT JOIN orders o ON o.customer_id = c.id AND o.status = 'paid'`) vs Query B (`LEFT JOIN orders o ON o.customer_id = c.id WHERE o.status = 'paid'`). Which preserves customers with 0 paid orders?",
			CodeSnippet: `-- Query A keeps DeltaSoft with 0 orders:
SELECT c.name, COUNT(o.id)
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id AND o.status = 'paid'
GROUP BY c.id, c.name;`,
			Explanation: "- **`ON` condition**: Evaluated *during* the join. Unmatched `customers` rows still survive with `NULL`s in `orders` columns.\n" +
				"- **`WHERE` condition**: Evaluated *after* the join. For unmatched rows, `o.status` is `NULL`, so `o.status = 'paid'` evaluates to `UNKNOWN` and drops those customers—silently turning the `LEFT JOIN` into an `INNER JOIN`!",
			Hints: []string{"Trace what `o.status` equals for an unmatched left row."},
		},
		{
			Slug:       "sql-n-plus-one-and-joins-vs-in",
			Category:   models.CategorySQL,
			Title:      "Solving the N+1 Query Problem (`JOIN` vs Batched `IN`)",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"performance", "orm", "architecture"},
			Summary:    "Eliminate 101 database roundtrips by replacing per-row queries with `JOIN` or batched `WHERE id IN (...)`.",
			Prompt:     "What is the N+1 query problem in ORM-heavy apps, and when is a 2-query batched `IN (...)` better than a single `JOIN`?",
			CodeSnippet: `-- Instead of 1 query + N child queries:
SELECT * FROM orders WHERE customer_id IN (1, 2, 3, 4);`,
			Explanation: "- **N+1 Problem**: Fetching `N` parent records (1 query) and lazy-loading each child collection inside a loop (`N` queries) adds `N` network roundtrips.\n" +
				"- **Single `JOIN`**: Best for 1-to-1 / `belongsTo` relations or SQL aggregation.\n" +
				"- **2-Query Batched `IN (...)`**: Often better for **1-to-many** pagination (e.g., 20 customers × 50 orders), because a `JOIN` multiplies parent row data across 1,000 rows and breaks `LIMIT 20` on the parent entity!",
			Hints: []string{"Consider `LIMIT` on parent rows + duplicated parent columns in 1-to-many joins."},
		},
		{
			Slug:       "sql-deadlocks-innodb-lock-ordering",
			Category:   models.CategorySQL,
			Title:      "MySQL Deadlocks: Why They Happen & How to Prevent/Retry Them",
			Difficulty: "hard",
			Language:   "sql",
			Tags:       []string{"transactions", "deadlocks", "innodb"},
			Summary:    "Trace classic cyclic lock waits (`A->B` vs `B->A`) and prevent them with deterministic lock ordering.",
			Prompt:     "Transaction 1 updates account 10 then 20; Transaction 2 updates account 20 then 10. What happens in MySQL InnoDB, and what are the two main production defenses?",
			CodeSnippet: `-- Always lock rows in deterministic ascending ID order:
SELECT id, balance FROM accounts WHERE id IN (10, 20) ORDER BY id ASC FOR UPDATE;`,
			Explanation: "Tx1 holds an X-lock on row 10 waiting for row 20, while Tx2 holds row 20 waiting for row 10. InnoDB's deadlock detector immediately rolls back the smaller transaction with **`Error 1213 (40001): Deadlock found when trying to get lock`**.\n\n" +
				"**Defenses:**\n" +
				"1. **Consistent lock ordering**: Always acquire `FOR UPDATE` locks in ascending primary-key order.\n" +
				"2. **Keep transactions short & indexed**: Missing indexes escalate row locks to table/gap locks.\n" +
				"3. **Idempotent retry loop**: Retry transient `1213` / `1205` errors with short jittered backoff in application code.",
			Hints: []string{"Acquire locks in canonical `ORDER BY id ASC` order and retry Error 1213."},
		},
		{
			Slug:       "sql-explain-analyze-reading-plans",
			Category:   models.CategorySQL,
			Title:      "Reading MySQL `EXPLAIN` & `EXPLAIN ANALYZE` Plans",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"explain", "optimization", "mysql8"},
			Summary:    "Interpret `type` (`const`, `ref`, `range`, `index`, `ALL`), `key`, `rows`, and `Extra` (`Using filesort`, `Using temporary`).",
			Prompt:     "Rank MySQL `EXPLAIN` access types from fastest to slowest (`ALL`, `const`, `range`, `ref`, `index`), and explain what `Using filesort` and `Using temporary` indicate.",
			CodeSnippet: `EXPLAIN ANALYZE
SELECT customer_id, SUM(amount) FROM orders
WHERE status = 'paid' GROUP BY customer_id;`,
			Explanation: "**Access types (best to worst):** `system`/`const` (PK/unique lookup) -> `eq_ref` (join on PK) -> `ref` (non-unique index equality) -> `range` (index range scan) -> `index` (full index scan) -> `ALL` (full table scan).\n\n" +
				"- **`Using filesort`**: MySQL could not satisfy `ORDER BY` using the chosen index order and had to sort rows in memory/disk.\n" +
				"- **`Using temporary`**: Created an internal temp table (often for `GROUP BY` + `ORDER BY` mismatch).\n" +
				"- **`EXPLAIN ANALYZE`** (MySQL 8.0.18+) actually executes the query and reports *real* row counts and millisecond timings per operator.",
			Hints: []string{"Distinguish `index` (full index scan) from `ALL` (full table scan) and `Using index` (covering)."},
		},
		{
			Slug:       "sql-non-sargable-predicates",
			Category:   models.CategorySQL,
			Title:      "SARGable Queries: Why `YEAR(created_at) = 2026` Breaks Index Usage",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"indexes", "sargable", "optimization"},
			Summary:    "Keep indexed columns bare on one side of comparisons so MySQL can perform B-Tree range seeks.",
			Prompt:     "Why does `WHERE YEAR(created_at) = 2026` or `WHERE LOWER(email) = 'a@b.com'` prevent B-Tree index seeks, and how do you rewrite them?",
			CodeSnippet: `-- Non-SARGable (forces full scan):
WHERE YEAR(created_at) = 2026

-- SARGable (uses B-Tree range scan!):
WHERE created_at >= '2026-01-01' AND created_at < '2027-01-01'`,
			Explanation: "**SARGable** (*Search ARGument-able*) predicates allow the engine to seek directly in a B-Tree.\n" +
				"- Wrapping an indexed column in a function (`YEAR(created_at)`, `salary * 1.1 > 100000`, `LIKE '%foo'`) forces MySQL to compute the function on **every row**, disabling standard B-Tree lookup.\n" +
				"- Rewrite as an explicit range on the raw column (`>= '2026-01-01' AND < '2027-01-01'`), or add a **functional/generated column index** in MySQL 8.",
			Hints: []string{"Leave the indexed column unwrapped on the left side of the operator."},
		},
		{
			Slug:       "sql-union-vs-union-all",
			Category:   models.CategorySQL,
			Title:      "`UNION` vs `UNION ALL` Performance & Deduplication",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"sets", "performance", "sql"},
			Summary:    "Why `UNION ALL` avoids expensive sort/hash deduplication when sets are already disjoint.",
			Prompt:     "What is the performance and behavioral difference between `UNION` and `UNION ALL`?",
			CodeSnippet: `SELECT id, 'paid' AS kind FROM orders WHERE status = 'paid'
UNION ALL
SELECT id, 'refund' AS kind FROM orders WHERE status = 'refunded';`,
			Explanation: "- **`UNION`** concatenates both result sets and then performs a **global `DISTINCT` deduplication** (requiring a sort or temporary hash table across all columns).\n" +
				"- **`UNION ALL`** streams rows directly with **zero deduplication overhead**—always prefer `UNION ALL` when the subsets are guaranteed disjoint or duplicates should be preserved.",
			Hints: []string{"Think about `DISTINCT` temporary table/sort overhead."},
		},
		{
			Slug:       "sql-delete-vs-truncate-vs-drop",
			Category:   models.CategorySQL,
			Title:      "`DELETE` vs `TRUNCATE` vs `DROP` in MySQL InnoDB",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"ddl", "dml", "transactions"},
			Summary:    "Compare transactional logging, triggers, `AUTO_INCREMENT` reset, and rollback capability.",
			Prompt:     "Contrast `DELETE FROM orders`, `TRUNCATE TABLE orders`, and `DROP TABLE orders` across speed, rollback safety, triggers, and `AUTO_INCREMENT`.",
			CodeSnippet: `DELETE FROM orders WHERE created_at < '2020-01-01'; -- DML, transactional, fires triggers
TRUNCATE TABLE temp_events;                         -- DDL, deallocates pages, resets AI`,
			Explanation: "- **`DELETE`** (DML): Deletes row-by-row, writes undo/redo logs, fires `ON DELETE` triggers, respects `WHERE`, keeps `AUTO_INCREMENT` counter, and **can be rolled back** inside a transaction.\n" +
				"- **`TRUNCATE`** (DDL): Drops & recreates table pages nearly instantaneously, resets `AUTO_INCREMENT` to 1, does **not** fire delete triggers, **commits implicitly** (cannot be rolled back in MySQL), and fails if referenced by FKs.\n" +
				"- **`DROP`** (DDL): Removes both table data and schema definition.",
			Hints: []string{"Distinguish row-by-row DML vs table-deallocating DDL."},
		},
		{
			Slug:       "sql-normalization-vs-denormalization",
			Category:   models.CategorySQL,
			Title:      "Database Normalization (1NF–3NF) vs Intentional Denormalization",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"schema-design", "modeling", "architecture"},
			Summary:    "Balance update-anomaly elimination (3NF) with read-heavy performance caches (`order_total`, `comment_count`).",
			Prompt:     "Explain 1NF, 2NF, and 3NF briefly, and give a real-world example where controlled denormalization is justified in MySQL.",
			CodeSnippet: `-- 3NF: orders stores customer_id (not customer_email)
-- Intentional denormalization: snapshot unit_price on order_items at purchase time!`,
			Explanation: "- **1NF**: Atomic column values, no repeating groups/CSV lists.\n" +
				"- **2NF**: Every non-key column depends on the *entire* composite primary key.\n" +
				"- **3NF**: No transitive dependencies (`A -> B -> C`; e.g., don't store `department_name` on `employees` when `department_id` exists).\n\n" +
				"**When to denormalize:**\n" +
				"1. **Historical snapshots** (storing `unit_price` on `order_items` so later price edits don't alter past invoices!).\n" +
				"2. **Precomputed counters/totals** (`post.like_count`) on ultra-hot read paths where `COUNT(*)` is too expensive.",
			Hints: []string{"Think about historical invoice snapshots and high-traffic read counters."},
		},
		{
			Slug:       "sql-upsert-on-duplicate-key-update",
			Category:   models.CategorySQL,
			Title:      "Idempotent Upserts in MySQL (`INSERT ... ON DUPLICATE KEY UPDATE`)",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"upsert", "concurrency", "mysql8"},
			Summary:    "Perform atomic insert-or-update in one roundtrip without check-then-insert race conditions.",
			Prompt:     "Why is `SELECT` followed by `INSERT`/`UPDATE` unsafe under concurrency, and how do you write a modern MySQL 8.0.20+ upsert without the deprecated `VALUES()` syntax?",
			CodeSnippet: `INSERT INTO daily_metrics (day, hits)
VALUES ('2026-12-01', 1) AS new_row
ON DUPLICATE KEY UPDATE hits = daily_metrics.hits + new_row.hits;`,
			Explanation: "Check-then-insert (`SELECT` -> `INSERT`) has a **TOCTOU race condition** where two workers see no row and one crashes with duplicate key `Error 1062`.\n" +
				"- **`ON DUPLICATE KEY UPDATE`** executes atomically on a `PRIMARY KEY` or `UNIQUE` key collision.\n" +
				"- In MySQL 8.0.20+, alias the incoming row (`AS new_row`) instead of deprecated `VALUES(col)`. Note that InnoDB still increments `AUTO_INCREMENT` IDs even on update collisions.",
			Hints: []string{"Think about TOCTOU race conditions and MySQL 8 row aliases."},
		},
		{
			Slug:       "sql-conditional-aggregation-case-when",
			Category:   models.CategorySQL,
			Title:      "Pivot Metrics in One Scan Using Conditional Aggregation (`CASE WHEN`)",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"aggregation", "reporting", "sql"},
			Summary:    "Compute multiple filtered counts/sums across statuses in a single table pass.",
			Prompt:     "How do you compute `paid_count`, `refunded_count`, `paid_revenue`, and `refunded_amount` per customer in a **single query scan**?",
			CodeSnippet: `SELECT
    customer_id,
    SUM(CASE WHEN status = 'paid' THEN 1 ELSE 0 END) AS paid_count,
    SUM(CASE WHEN status = 'refunded' THEN 1 ELSE 0 END) AS refunded_count,
    SUM(CASE WHEN status = 'paid' THEN amount ELSE 0 END) AS paid_revenue
FROM orders
GROUP BY customer_id;`,
			Explanation: "Using `SUM(CASE WHEN ... THEN 1 ELSE 0 END)` or `COUNT(CASE WHEN ... THEN 1 END)` (since `COUNT` skips `NULL`s!) pivots multiple filtered aggregations in **one table/index scan** instead of running correlated subqueries or multiple separate queries.",
			Hints: []string{"Remember `COUNT(expr)` ignores `NULL` when `ELSE` is omitted."},
		},
		{
			Slug:       "sql-lead-lag-running-totals",
			Category:   models.CategorySQL,
			Title:      "Running Totals & Period-over-Period Deltas (`SUM() OVER`, `LAG`)",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"window-functions", "analytics", "mysql8"},
			Summary:    "Compute cumulative revenue and day-over-day growth without slow self-joins.",
			Prompt:     "How do you compute a running cumulative revenue total and compare each paid order against the customer's previous paid order using window functions?",
			CodeSnippet: `SELECT
    id, customer_id, created_at, amount,
    SUM(amount) OVER (PARTITION BY customer_id ORDER BY created_at, id) AS running_total,
    amount - LAG(amount) OVER (PARTITION BY customer_id ORDER BY created_at, id) AS delta_prev
FROM orders WHERE status = 'paid';`,
			Explanation: "- `SUM(amount) OVER (PARTITION BY customer_id ORDER BY created_at, id)` defaults to `RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW`—adding `id` breaks date ties deterministically.\n" +
				"- **`LAG(amount, 1)`** (and `LEAD`) access the previous/next row within the same partition in **O(n log n)** time without quadratic O(n^2) self-joins.",
			Hints: []string{"Always include a unique tie-breaker like `id` in `ORDER BY` for deterministic running totals."},
		},
		{
			Slug:       "sql-deduplicate-rows-row-number",
			Category:   models.CategorySQL,
			Title:      "Find & Deduplicate Duplicate Rows Using `ROW_NUMBER()`",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"deduplication", "window-functions", "cte"},
			Summary:    "Safely keep the latest row per email and delete duplicates with `ROW_NUMBER()`.",
			Prompt:     "Suppose a `users` table accidentally allowed duplicate `email` rows. Write a clean SQL query to identify duplicates and keep only the newest row (`MAX(id)`) per email.",
			CodeSnippet: `WITH ranked AS (
    SELECT id, email,
           ROW_NUMBER() OVER (PARTITION BY email ORDER BY id DESC) AS rn
    FROM users
)
DELETE u FROM users u
JOIN ranked r ON r.id = u.id
WHERE r.rn > 1;`,
			Explanation: "`ROW_NUMBER() OVER (PARTITION BY email ORDER BY id DESC)` assigns `rn = 1` to the newest row for each email and `rn = 2, 3, ...` to older duplicates.\n" +
				"- Joining the base table `users` against `ranked WHERE r.rn > 1` cleanly deletes only redundant rows in MySQL 8.",
			Hints: []string{"Partition by the duplicate key (`email`) and order by `id DESC`."},
		},
		{
			Slug:       "sql-exists-vs-in-vs-join",
			Category:   models.CategorySQL,
			Title:      "`EXISTS` vs `IN` vs `JOIN` for Semi-Join Filtering",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"subqueries", "joins", "mysql"},
			Summary:    "Avoid duplicate parent rows from `JOIN` and NULL traps from `NOT IN` by choosing `EXISTS`.",
			Prompt:     "Suppose you want all `customers` who have at least one `'paid'` order. Why can `JOIN orders` return duplicate customers, and when does `EXISTS` shine?",
			CodeSnippet: `SELECT c.id, c.name
FROM customers c
WHERE EXISTS (
    SELECT 1 FROM orders o
    WHERE o.customer_id = c.id AND o.status = 'paid'
);`,
			Explanation: "- A plain `INNER JOIN` duplicates customer rows for every matching order (requiring `DISTINCT`).\n" +
				"- **`EXISTS`** acts as a **semi-join**: it short-circuits on the **very first matching order** per customer, never duplicates parent rows, and `NOT EXISTS` is completely immune to `NULL` values.",
			Hints: []string{"Think about short-circuiting on the first match and avoiding duplicate customer rows."},
		},
		{
			Slug:       "sql-utf8mb4-collation-gotchas",
			Category:   models.CategorySQL,
			Title:      "MySQL `utf8` vs `utf8mb4` & Case-Sensitivity (`_ci` vs `_bin`)",
			Difficulty: "easy",
			Language:   "sql",
			Tags:       []string{"mysql", "charset", "correctness"},
			Summary:    "Why `utf8` (utf8mb3) truncates emojis and how collations affect `=` and `UNIQUE` constraints.",
			Prompt:     "Why must MySQL schemas use `utf8mb4` instead of legacy `utf8`, and what is the difference between `utf8mb4_unicode_ci` / `utf8mb4_0900_ai_ci` vs `utf8mb4_bin`?",
			CodeSnippet: `CREATE TABLE snippets (
    slug VARCHAR(120) COLLATE utf8mb4_bin NOT NULL UNIQUE
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;`,
			Explanation: "- MySQL's legacy `utf8` (`utf8mb3`) only supports 1–3 byte UTF-8 characters—inserting 4-byte emojis (`🚀`) or CJK extension characters errors or truncates!\n" +
				"- **`utf8mb4`** supports full 4-byte Unicode.\n" +
				"- **`_ci`** (*case-insensitive*) collations treat `'Admin' = 'admin'` as equal (useful for emails, risky for case-sensitive Base64 tokens/IDs, which should use **`_bin`**).",
			Hints: []string{"Think about 4-byte emojis and Base64/case-sensitive slug uniqueness."},
		},
		{
			Slug:       "sql-optimistic-vs-pessimistic-locking",
			Category:   models.CategorySQL,
			Title:      "Optimistic Locking (`version` Column) vs Pessimistic (`FOR UPDATE`)",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"concurrency", "locking", "transactions"},
			Summary:    "Prevent lost updates across web forms or concurrent workers using version checks or row locks.",
			Prompt:     "Compare optimistic locking (`WHERE id = ? AND version = ?`) against pessimistic locking (`SELECT ... FOR UPDATE`). When should you use each?",
			CodeSnippet: `-- Optimistic update:
UPDATE inventory
SET stock = stock - 1, version = version + 1
WHERE product_id = 42 AND version = 7 AND stock >= 1;
-- Check RowsAffected() == 1!`,
			Explanation: "- **Optimistic Locking**: Assumes low contention. No DB locks held across user think-time; the `UPDATE` verifies `version = expected_version` and checks `RowsAffected == 1` (retrying or returning HTTP `409 Conflict` on mismatch). Ideal for multi-step web editing.\n" +
				"- **Pessimistic Locking (`FOR UPDATE`)**: Locks rows inside a short DB transaction. Best for **high contention** (e.g., hot inventory decrement, ledger transfers) where retries would thrash.",
			Hints: []string{"Consider multi-step user edits vs high-contention financial/inventory updates."},
		},
		{
			Slug:       "sql-json-columns-generated-indexes",
			Category:   models.CategorySQL,
			Title:      "Querying & Indexing JSON Columns in MySQL 8",
			Difficulty: "medium",
			Language:   "sql",
			Tags:       []string{"mysql8", "json", "indexes"},
			Summary:    "You cannot index a `JSON` column directly in MySQL—use generated virtual columns + secondary indexes.",
			Prompt:     "How do you query a field inside a MySQL `JSON` column and index it efficiently so lookups don't full-scan the table?",
			CodeSnippet: `ALTER TABLE events
  ADD COLUMN plan VARCHAR(30) GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(meta, '$.plan'))) VIRTUAL,
  ADD INDEX idx_events_plan (plan);`,
			Explanation: "MySQL validates `JSON` columns in binary format on write, but does not allow indexing raw `JSON` columns directly.\n" +
				"- Extract fields using `meta->>'$.plan'` (`JSON_UNQUOTE(JSON_EXTRACT(...))`).\n" +
				"- To accelerate `WHERE` lookups, define a **`GENERATED ALWAYS AS (...) VIRTUAL`** column and create a standard B-Tree index on that generated column (plus MySQL 8 multi-valued indexes for JSON arrays).",
			Hints: []string{"Look at `GENERATED ALWAYS AS (...) VIRTUAL` + `INDEX`."},
		},
	}
}
