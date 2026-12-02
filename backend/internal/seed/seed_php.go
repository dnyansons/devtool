package seed

import "Dnyansons/internal/models"

func phpExtraQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "php-opcache-and-jit",
			Category:   models.CategoryPHP,
			Title:      "How PHP OPcache & JIT Work Under PHP-FPM",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"opcache", "jit", "performance"},
			Summary:    "How OPcache eliminates per-request parsing/compilation and when PHP 8 JIT actually helps.",
			Prompt:     "Explain what OPcache stores in shared memory, why `opcache.validate_timestamps=0` is used in immutable containers, and why JIT helps CPU-heavy math more than typical CRUD web apps.",
			CodeSnippet: `; php.ini production recommendation
opcache.enable=1
opcache.memory_consumption=256
opcache.validate_timestamps=0
opcache.jit=tracing`,
			Explanation: "- **OPcache** compiles PHP scripts into Zend opcodes **once** and caches them in shared memory across PHP-FPM workers, removing disk reads and AST/opcode compilation per HTTP request.\n" +
				"- **`validate_timestamps=0`** skips `stat()` file mtime syscalls on every request (reload PHP-FPM on deploy).\n" +
				"- **JIT (PHP 8.0+)**: Compiles hot opcode traces to native x86_64/ARM64 machine code. Typical CRUD/Laravel apps are I/O-bound (MySQL/Redis/network), so OPcache preloading gives big wins while JIT helps CPU-bound parsing, rendering, or math loops.",
			Hints: []string{"Distinguish opcode caching from native machine-code JIT compilation."},
		},
		{
			Slug:       "php-traits-conflict-resolution",
			Category:   models.CategoryPHP,
			Title:      "PHP Traits: Precedence, `insteadof`, and `as` Aliasing",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"oop", "traits", "php"},
			Summary:    "Resolve method collisions between two Traits and understand inheritance precedence.",
			Prompt:     "If Class `B` extends `A`, uses `TraitX`, and defines method `foo()`, what is the precedence order? How do you resolve a collision when two traits define the same method?",
			CodeSnippet: `class Report {
    use CsvExporter, JsonExporter {
        JsonExporter::export insteadof CsvExporter;
        CsvExporter::export as exportCsv;
    }
}`,
			Explanation: "**Precedence order (highest to lowest):**\n" +
				"1. Method defined in the **current class** (`B::foo`) overrides Trait methods.\n" +
				"2. Method from a **Trait** overrides inherited parent methods (`A::foo`).\n" +
				"3. Inherited **parent class** methods.\n\n" +
				"**Collision resolution:** Two traits defining the same method cause a fatal compile error unless explicitly resolved using **`insteadof`** (pick winner) and optionally **`as`** (alias the other method or adjust its visibility).",
			Hints: []string{"Remember current class > trait > parent class, and `insteadof` / `as`."},
		},
		{
			Slug:       "php-generators-yield-memory",
			Category:   models.CategoryPHP,
			Title:      "PHP Generators (`yield`) for Constant-Memory Streaming",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"generators", "memory", "iterators"},
			Summary:    "Stream multi-million-row CSV/DB exports using O(1) memory instead of building giant arrays.",
			Prompt:     "How does `yield` avoid exceeding `memory_limit` when exporting 500,000 MySQL rows? Can a Generator be rewound after iteration starts?",
			CodeSnippet: `function streamRows(PDOStatement $stmt): Generator {
    while ($row = $stmt->fetch(PDO::FETCH_ASSOC)) {
        yield $row;
    }
}`,
			Explanation: "- A **`Generator`** implements `Iterator` and suspends execution state at each `yield`, producing one item on demand without allocating an in-memory array of all 500k rows (**O(1) memory**).\n" +
				"- Combine with `PDO::MYSQL_ATTR_USE_BUFFERED_QUERY => false` (unbuffered cursor) when streaming massive MySQL result sets.\n" +
				"- **Caveat**: A Generator is **forward-only**—calling `rewind()` after iteration begins throws an `Exception`.",
			Hints: []string{"Think about PDO unbuffered queries + forward-only iterator state."},
		},
		{
			Slug:       "php-dependency-injection-psr11",
			Category:   models.CategoryPHP,
			Title:      "Dependency Injection Containers, Autowiring & PSR-11",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"architecture", "di", "psr"},
			Summary:    "Why constructor injection beats static facades/singletons for testability and decoupling.",
			Prompt:     "Explain constructor injection, how PHP DI containers autowire dependencies using `ReflectionClass`, and what `Psr\\Container\\ContainerInterface` defines.",
			CodeSnippet: `class BillingService {
    public function __construct(
        private PaymentGatewayInterface $gateway,
        private LoggerInterface $logger,
    ) {}
}`,
			Explanation: "- **Constructor Injection** declares required dependencies explicitly and lets you swap real implementations for mocks/fakes in unit tests without global state.\n" +
				"- **Autowiring** inspects constructor parameter type hints via `ReflectionClass` / `ReflectionParameter` and resolves concrete classes recursively (and maps interfaces via container bindings).\n" +
				"- **PSR-11** standardizes container interoperability with just two methods: `get(string $id): mixed` and `has(string $id): bool`.",
			Hints: []string{"Consider Reflection type inspection and interface-to-concrete bindings."},
		},
		{
			Slug:       "php-match-vs-switch",
			Category:   models.CategoryPHP,
			Title:      "PHP 8 `match` Expression vs `switch` Statement",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"php8", "syntax", "comparison"},
			Summary:    "Strict `===` matching, return values, no fall-through, and `UnhandledMatchError` in `match`.",
			Prompt:     "List 4 key differences between PHP 8's `match` expression and traditional `switch`.",
			CodeSnippet: `$label = match ($statusCode) {
    200, 201 => 'ok',
    404      => 'not_found',
    default  => 'error',
};`,
			Explanation: "1. **Strict comparison (`===`)**: `match` never performs loose type juggling (`switch` uses `==`).\n" +
				"2. **Expression**: `match` evaluates to a value you can assign or `return` directly.\n" +
				"3. **No fall-through**: No `break;` needed; multiple conditions are comma-separated.\n" +
				"4. **Exhaustiveness**: If no arm matches and `default` is omitted, `match` throws an **`UnhandledMatchError`** instead of silently doing nothing.",
			Hints: []string{"Compare `==` vs `===`, `break`, return values, and unhandled cases."},
		},
		{
			Slug:       "php-password-hashing-timing-safe",
			Category:   models.CategoryPHP,
			Title:      "Secure Password Hashing (`password_hash`) & Constant-Time Checks",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"security", "crypto", "auth"},
			Summary:    "Why `password_hash`/`password_verify` and `hash_equals` are mandatory over `md5`/`sha256` and `===`.",
			Prompt:     "Why should passwords use `password_hash(..., PASSWORD_DEFAULT)` (or `PASSWORD_ARGON2ID`) instead of salted SHA-256? When do you need `password_needs_rehash`?",
			CodeSnippet: `$hash = password_hash($pwd, PASSWORD_DEFAULT);
if (password_verify($input, $hash)) {
    if (password_needs_rehash($hash, PASSWORD_DEFAULT)) {
        // upgrade hash seamlessly on login!
    }
}`,
			Explanation: "- SHA-256 is designed to be **fast** (billions of hashes/sec on GPUs). `password_hash` uses slow, memory-hard / key-stretched algorithms (**bcrypt / Argon2id**) with automatic CSPRNG per-user salts.\n" +
				"- `password_verify` performs timing-safe comparison internally.\n" +
				"- **`password_needs_rehash`** lets you transparently upgrade stored hashes when PHP's default algorithm or cost factor increases.",
			Hints: []string{"Think about GPU brute-force speed and seamless cost upgrades on login."},
		},
		{
			Slug:       "php-spl-data-structures-and-interfaces",
			Category:   models.CategoryPHP,
			Title:      "PHP Arrays (HashTable) vs SPL (`SplFixedArray`, `SplQueue`, `WeakMap`)",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"internals", "memory", "spl"},
			Summary:    "How PHP's unified ordered HashTable arrays work and how PHP 8 `WeakMap` prevents cache memory leaks.",
			Prompt:     "Why does a PHP array consume significantly more RAM than a C/Go slice? How does PHP 8's `WeakMap` solve object-keyed caching leaks?",
			CodeSnippet: `$cache = new WeakMap();
$cache[$entity] = computeExpensiveMeta($entity);
// When $entity is garbage-collected, its WeakMap entry is automatically freed!`,
			Explanation: "- Every PHP `array` is an **ordered HashTable** of `zval` buckets (~32+ bytes per element + bucket metadata), so 1M integers can take ~50–80 MB.\n" +
				"- **`WeakMap`** (PHP 8.0+) holds **weak references** to object keys: once the object has no external references left, GC frees both the object and its `WeakMap` metadata automatically—preventing memory leaks in long-running Swoole/RoadRunner/ReactPHP workers.",
			Hints: []string{"Consider long-running PHP worker processes and object lifecycle."},
		},
		{
			Slug:       "php-garbage-collection-cycles",
			Category:   models.CategoryPHP,
			Title:      "PHP Reference Counting (Zval) & Cycle Collector",
			Difficulty: "hard",
			Language:   "php",
			Tags:       []string{"internals", "gc", "memory"},
			Summary:    "How `refcount` + copy-on-write work and why cyclic object references require PHP's root-buffer GC.",
			Prompt:     "How does PHP manage memory for variables using zval reference counting, and what happens when `$a->child = $b; $b->parent = $a;` goes out of scope?",
			CodeSnippet: `$a = new stdClass();
$b = new stdClass();
$a->ref = $b;
$b->ref = $a; // circular reference: refcount stays 1 after unset($a, $b)!`,
			Explanation: "- PHP values live in **`zval`** containers tracked by `refcount`. Scalar/array mutations use **Copy-on-Write (COW)** when `refcount > 1`.\n" +
				"- When `unset($a, $b)` runs in a cycle, both objects' `refcount` drops from `2` to `1`—never hitting `0`.\n" +
				"- PHP puts suspected objects into a **root buffer** (10,000 roots threshold) and runs a **synchronous mark-sweep cycle collector** (`gc_collect_cycles()`) to detect and free unreachable cycles.",
			Hints: []string{"Notice why refcount alone fails on `$a <-> $b` cycles."},
		},
		{
			Slug:       "php-sessions-locking-concurrency",
			Category:   models.CategoryPHP,
			Title:      "PHP Session Locking Bottleneck & Concurrent AJAX Requests",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"sessions", "concurrency", "performance"},
			Summary:    "Why default file-based `session_start()` serializes parallel requests from the same browser.",
			Prompt:     "A React frontend fires 5 parallel `fetch()` requests to a PHP backend, and they complete sequentially one after another! Why does that happen, and how do you fix it?",
			CodeSnippet: `session_start(['read_and_close' => true]); // if read-only!
// Or after updating $_SESSION:
session_write_close();`,
			Explanation: "PHP's default `files` session handler acquires an **exclusive `flock()`** on the session file during `session_start()` and holds it until the script ends.\n" +
				"- All parallel requests sharing the same `PHPSESSID` cookie block waiting for that lock!\n\n" +
				"**Fixes:**\n" +
				"1. Call **`session_write_close()`** immediately after writing to `$_SESSION`.\n" +
				"2. Use **`session_start(['read_and_close' => true])`** on read-only endpoints.\n" +
				"3. Better yet, use stateless API tokens or non-blocking Redis/DB session storage for SPA APIs.",
			Hints: []string{"Think about `flock()` on `sess_<id>` during `session_start()`."},
		},
		{
			Slug:       "php-composer-psr4-autoloading",
			Category:   models.CategoryPHP,
			Title:      "Composer PSR-4 Autoloading & Classmap Optimization",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"composer", "psr4", "deployment"},
			Summary:    "How PSR-4 maps namespaces to paths and why `--optimize-autoloader` matters in production.",
			Prompt:     "How does PSR-4 differ from PSR-0, and what does `composer install --no-dev --optimize-autoloader` (`-o`) do for production latency?",
			CodeSnippet: `"autoload": {
  "psr-4": { "App\\": "src/" }
}`,
			Explanation: "- **PSR-4** maps a namespace prefix (`App\\`) directly to a base directory (`src/`), avoiding redundant nested directories required by legacy PSR-0 and disallowing underscore-to-slash legacy hacks.\n" +
				"- **`composer install -o` (`--optimize-autoloader`)** scans PSR-4 directories once at build time and generates a static **classmap array** (`vendor/composer/autoload_classmap.php`), turning class loading into an O(1) array lookup without repeated `file_exists()` syscalls.",
			Hints: []string{"Think about avoiding `file_exists()` syscalls per class load in production."},
		},
		{
			Slug:       "php-magic-methods-and-serialization-risks",
			Category:   models.CategoryPHP,
			Title:      "Magic Methods (`__get`, `__call`) & `unserialize()` Security",
			Difficulty: "hard",
			Language:   "php",
			Tags:       []string{"security", "magic-methods", "php"},
			Summary:    "Why `unserialize()` on untrusted input causes RCE (POP chains) and why `json_decode` is safer.",
			Prompt:     "Why is calling `unserialize($_COOKIE['data'])` a critical vulnerability even if your class has no obvious dangerous methods? What magic methods get triggered?",
			CodeSnippet: `// NEVER unserialize untrusted input!
// Use JSON + HMAC or at minimum allowed_classes => false:
$data = json_decode($raw, true, 512, JSON_THROW_ON_ERROR);`,
			Explanation: "Untrusted `unserialize()` allows attackers to instantiate **any autoloadable class** (including vendor libraries in `vendor/`) with attacker-controlled property values, triggering magic methods like **`__wakeup()`**, **`__destruct()`**, **`__toString()`**, and **`__call()`**.\n" +
				"- Chaining these together (**POP chains**) leads directly to arbitrary file writes or Remote Code Execution.\n" +
				"- Always use **`json_decode`** (with `JSON_THROW_ON_ERROR`) for serialized transport data.",
			Hints: []string{"Mention Property-Oriented Programming (POP) chains via `__destruct` / `__wakeup`."},
		},
		{
			Slug:       "php-attributes-vs-docblocks",
			Category:   models.CategoryPHP,
			Title:      "PHP 8 Native Attributes (`#[Route]`) vs Legacy DocBlock Annotations",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"php8", "attributes", "reflection"},
			Summary:    "Compile-time validated structured metadata inspected via `ReflectionAttribute`.",
			Prompt:     "How do PHP 8 Attributes improve over Doctrine DocBlock annotations, and how do frameworks read them at runtime?",
			CodeSnippet: `#[Attribute(Attribute::TARGET_METHOD)]
class Route {
    public function __construct(public string $path, public string $method = 'GET') {}
}`,
			Explanation: "- DocBlock annotations (`@Route(...)`) were plain comments parsed via regex/string tokenizers, prone to typos and stripped if OPcache dropped comments.\n" +
				"- **PHP 8 Attributes** (`#[Route('/users')]`) are **first-class syntax** validated by the PHP compiler, instantiable directly with `ReflectionMethod::getAttributes(Route::class)[0]->newInstance()`, and preserved regardless of comment stripping.",
			Hints: []string{"Think about `ReflectionAttribute::newInstance()` vs regex comment parsing."},
		},
		{
			Slug:       "php-nullsafe-and-null-coalescing",
			Category:   models.CategoryPHP,
			Title:      "Nullsafe Operator (`?->`) vs Null Coalescing (`??` & `??=`)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"php8", "syntax", "null-safety"},
			Summary:    "Short-circuiting method chains with `?->` and avoiding undefined-key warnings with `??`.",
			Prompt:     "Explain short-circuiting with `?->` and why `$user?->getAddress()?->city ?? 'Unknown'` does not emit warnings even if `$user` is `null`.",
			CodeSnippet: `$city = $order?->getCustomer()?->getAddress()?->city ?? 'Unknown';
$opts['timeout'] ??= 30;`,
			Explanation: "- **`?->` (PHP 8.0+)**: If the left side evaluates to `null`, the entire method/property chain **short-circuits to `null`** without evaluating subsequent arguments or throwing a null-pointer Error (note: `?->` is read-only and cannot be used on the left side of an assignment).\n" +
				"- **`??`** returns its right operand only when the left operand is **`null` or unset** (unlike `?:`, which also triggers on `0`, `''`, and `false`).\n" +
				"- **`??=`** assigns the fallback only if the variable/key is currently `null` or unset.",
			Hints: []string{"Compare `??` (null/unset) vs `?:` (falsy)."},
		},
		{
			Slug:       "php-named-arguments-variadics",
			Category:   models.CategoryPHP,
			Title:      "Named Arguments, Argument Unpacking (`...`) & Backwards Compatibility",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"php8", "functions", "syntax"},
			Summary:    "How PHP 8 named arguments work and the API stability caveat for library authors.",
			Prompt:     "How do named arguments (`htmlspecialchars($s, double_encode: false)`) work in PHP 8, and what caveat do library maintainers face if they rename function parameter names?",
			CodeSnippet: `setcookie(
    name: 'theme',
    value: 'dark',
    httponly: true,
    samesite: 'Lax',
);`,
			Explanation: "- Named arguments let callers skip optional defaults and make boolean flags self-documenting, and can combine with associative array unpacking (`fn(...$assocArray)` in PHP 8+).\n" +
				"- **Caveat**: Parameter names become part of the **public API contract**—renaming `$haystack` to `$str` becomes a breaking change for callers using named arguments!",
			Hints: []string{"Think about parameter names becoming part of semantic versioning contracts."},
		},
		{
			Slug:       "php-interfaces-vs-abstract-classes",
			Category:   models.CategoryPHP,
			Title:      "Interfaces vs Abstract Classes in Modern PHP 8",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"oop", "design", "php8"},
			Summary:    "Choose between multiple behavioral contracts (`interface`) and shared base state (`abstract class`).",
			Prompt:     "When should you pick an `interface` vs an `abstract class` in PHP? Can a PHP interface declare constants or properties?",
			CodeSnippet: `interface Cacheable { public function cacheKey(): string; }
abstract class BaseJob {
    public function __construct(protected int $maxRetries = 3) {}
    abstract public function handle(): void;
}`,
			Explanation: "- **Interface**: Defines a capability/contract (`implements A, B`—multiple allowed). Cannot hold instance properties (only constants, and PHP 8.4 property hooks), ideal for Dependency Inversion (`LoggerInterface`, `PaymentGateway`).\n" +
				"- **Abstract Class**: Shares common state (instance properties, constructor logic) and partial implementation across a single-inheritance hierarchy (`extends`).",
			Hints: []string{"Consider single inheritance + shared state vs multiple contracts."},
		},
		{
			Slug:       "php-transactions-pdo-rollback",
			Category:   models.CategoryPHP,
			Title:      "MySQL Transactions in PHP PDO & `Throwable` Rollback Pattern",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"mysql", "pdo", "transactions"},
			Summary:    "Handle exceptions, `Throwable`, and nested transaction safety properly with PDO.",
			Prompt:     "Why should a PDO transaction catch `\\Throwable` instead of only `\\Exception`, and why does `CREATE TABLE` inside a MySQL transaction silently break rollback?",
			CodeSnippet: `$pdo->beginTransaction();
try {
    // INSERT / UPDATE queries
    $pdo->commit();
} catch (\Throwable $e) {
    if ($pdo->inTransaction()) {
        $pdo->rollBack();
    }
    throw $e;
}`,
			Explanation: "- Catching **`\\Throwable`** ensures both `Exception` and PHP 7/8 `Error` (e.g., `TypeError`) trigger `$pdo->rollBack()`.\n" +
				"- Always check **`$pdo->inTransaction()`** before calling `rollBack()`: in MySQL, DDL statements (`CREATE`, `ALTER`, `DROP`, `TRUNCATE`) cause an **implicit commit**, which ends the transaction early and would otherwise make `rollBack()` throw a second `PDOException(\"There is no active transaction\")`!",
			Hints: []string{"Consider MySQL implicit commits on DDL and PHP `Error` vs `Exception`."},
		},
		{
			Slug:       "php-csrf-xss-prevention",
			Category:   models.CategoryPHP,
			Title:      "XSS (`htmlspecialchars`) & CSRF Defense in PHP Web Apps",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"security", "xss", "csrf"},
			Summary:    "Context-aware output escaping and SameSite + synchronizer token protection.",
			Prompt:     "Why does `strip_tags()` NOT fully prevent XSS, and how should you escape dynamic output and protect POST forms against CSRF in PHP?",
			CodeSnippet: `echo htmlspecialchars($userInput, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
// CSRF check:
hash_equals($_SESSION['csrf'], $_POST['csrf'] ?? '');`,
			Explanation: "- **`strip_tags()`** leaves attributes intact if tags are allowed (e.g., `<img src=x onerror=alert(1)>`) and fails inside JS/attribute contexts.\n" +
				"- **XSS defense**: Escape on **output** using `htmlspecialchars($s, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8')` (or Twig/Blade auto-escaping) and set a strict `Content-Security-Policy`.\n" +
				"- **CSRF defense**: Combine `SameSite=Lax/Strict` session cookies with per-session unpredictable tokens verified via `hash_equals()`.",
			Hints: []string{"Think about `ENT_QUOTES` and `hash_equals()`."},
		},
		{
			Slug:       "php-first-class-callable-syntax",
			Category:   models.CategoryPHP,
			Title:      "PHP 8.1 First-Class Callable Syntax (`$fn(...)`)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"php8", "closures", "functional"},
			Summary:    "Replace stringly-typed `[$obj, 'method']` callables with IDE-safe `Closure` objects.",
			Prompt:     "What does `$this->transform(...)` return in PHP 8.1+, and why is it safer than `[$this, 'transform']` or `'strlen'`?",
			CodeSnippet: `$lengths = array_map(strlen(...), ['go', 'php', 'sql']);
$handler = $service->process(...); // returns Closure bound to $service`,
			Explanation: "- `fn(...)` creates a genuine **`Closure`** object without invoking the function.\n" +
				"- Unlike string/array callables (`'strlen'` or `[$this, 'privateMethod']`), first-class callables: (1) preserve private/protected method scope when created inside the class, (2) are checked by IDEs and PHPStan/Psalm during refactoring, and (3) work seamlessly anywhere `Closure` is type-hinted.",
			Hints: []string{"Notice it returns a `Closure` and preserves method visibility scope."},
		},
		{
			Slug:       "php-psr7-psr15-middleware",
			Category:   models.CategoryPHP,
			Title:      "PSR-7 Immutable HTTP Messages & PSR-15 Middleware Pipeline",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"psr", "http", "middleware"},
			Summary:    "Why PSR-7 messages use `withHeader()` immutability and how PSR-15 onion middleware wraps handlers.",
			Prompt:     "In PSR-7 (`ServerRequestInterface` / `ResponseInterface`), why must you write `$req = $req->withAttribute('user', $u);` instead of `$req->withAttribute(...)` alone?",
			CodeSnippet: `public function process(ServerRequestInterface $req, RequestHandlerInterface $next): ResponseInterface {
    $req = $req->withAttribute('request_id', bin2hex(random_bytes(8)));
    $res = $next->handle($req);
    return $res->withHeader('X-Request-Id', $req->getAttribute('request_id'));
}`,
			Explanation: "PSR-7 HTTP request and response objects are **immutable value objects**. Every `with*()` method clones the object and returns a **new instance**—forgetting to reassign `$req = $req->with...` silently discards the modification!\n" +
				"- **PSR-15** standardizes onion-style middleware via `process(ServerRequestInterface, RequestHandlerInterface): ResponseInterface`.",
			Hints: []string{"Think about value-object immutability and forgetting reassignment."},
		},
		{
			Slug:       "php-swoole-roadrunner-vs-fpm",
			Category:   models.CategoryPHP,
			Title:      "Traditional PHP-FPM vs Long-Lived Runtimes (FrankenPHP / RoadRunner / Swoole)",
			Difficulty: "hard",
			Language:   "php",
			Tags:       []string{"runtime", "architecture", "performance"},
			Summary:    "Shared-nothing per-request teardown in PHP-FPM vs worker-mode state persistence risks.",
			Prompt:     "What bugs appear when migrating an existing PHP-FPM codebase to a long-lived worker runtime (FrankenPHP worker mode, RoadRunner, or Swoole)?",
			CodeSnippet: `// In worker mode, static variables & singletons survive across requests!
// Must reset request-scoped state & avoid leaking user A's auth into user B!`,
			Explanation: "- **PHP-FPM** executes in a **shared-nothing** model: memory, static globals, and DB state are wiped after every HTTP request.\n" +
				"- **Worker runtimes** boot the framework **once** and serve thousands of requests in the same process—eliminating bootstrap overhead (huge latency gain), **but**:\n" +
				"  1. Static properties, singletons, and `WeakMap`-less caches **persist across users** (cross-request data leak risk).\n" +
				"  2. Calling `die()`/`exit()` kills the worker.\n" +
				"  3. Memory leaks accumulate instead of resetting after 1 request.",
			Hints: []string{"Focus on shared-nothing teardown vs persistent memory and static state leaks."},
		},
		{
			Slug:       "php-strict-types-and-union-types",
			Category:   models.CategoryPHP,
			Title:      "`declare(strict_types=1)`, Union/Intersection Types & DNF Types",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"php8", "types", "correctness"},
			Summary:    "Caller-controlled `strict_types=1` semantics and PHP 8.0–8.2 Union, Intersection (`&`), and DNF types.",
			Prompt:     "Does `declare(strict_types=1);` apply to the file **defining** a function or the file **calling** it? Also give an example of PHP 8.1 Intersection (`A&B`) and 8.2 DNF types.",
			CodeSnippet: `declare(strict_types=1);
function persist((Countable&Iterator)|null $items): void {}`,
			Explanation: "- **`strict_types=1`** is **caller-scoped** (applies to function calls made *inside* the file containing the declaration, plus return types returned *from* that file—so a caller without `strict_types=1` still coerces `'42'` to `int` when calling a strict library!).\n" +
				"- **Union (`A|B`)** (PHP 8.0), **Intersection (`A&B`)** (PHP 8.1: must implement both interfaces), and **DNF (`(A&B)|null`)** (PHP 8.2) allow expressive compile/runtime type contracts.",
			Hints: []string{"Remember `strict_types` governs calls inside the declaring file, not external callers."},
		},
	}
}
