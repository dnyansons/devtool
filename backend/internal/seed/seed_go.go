package seed

import "Dnyansons/internal/models"

func goExtraQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "go-slice-header-growth",
			Category:   models.CategoryGo,
			Title:      "Slice Header Internals & Capacity Growth Strategy",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"slices", "memory", "internals"},
			Summary:    "How Go slices wrap a backing array via pointer, length, and capacity—and what happens on reallocation.",
			Prompt:     "Explain the 3-word internal layout of a Go slice (`reflect.SliceHeader`), why passing a slice to a function allows element mutation but not header resizing in the caller, and how capacity grows on `append`.",
			CodeSnippet: `func mutate(s []int) {
	s[0] = 99           // visible to caller (shared backing array)
	s = append(s, 4)    // caller's len stays unchanged!
}`,
			Explanation: "A Go slice header consists of **3 machine words**: `(Data uintptr, Len int, Cap int)`.\n\n" +
				"- Passing a slice passes those 3 words **by value**. Modifying `s[0]` writes through `Data` to the shared backing array, so the caller sees it.\n" +
				"- Reassigning `s = append(s, 4)` only updates the callee's local copy of `Len` (and `Data` if reallocated). To resize the caller's slice, return the new slice or pass `*[]int`.\n" +
				"- Since Go 1.18, `append` doubles capacity up to 256 elements, then grows smoothly by ~`1.25x + 192` instead of hard-jumping from 2x to 1.25x at 1024.",
			Hints: []string{"Think of a slice value as a small 24-byte descriptor struct passed by value."},
		},
		{
			Slug:       "go-waitgroup-vs-errgroup",
			Category:   models.CategoryGo,
			Title:      "sync.WaitGroup vs golang.org/x/sync/errgroup",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"concurrency", "sync", "error-handling"},
			Summary:    "Compare standard `sync.WaitGroup` coordination with `errgroup.WithContext` for fail-fast concurrent tasks.",
			Prompt:     "When should you use `sync.WaitGroup` vs `errgroup.Group`, and why must `wg.Add(1)` always be called before launching the goroutine?",
			CodeSnippet: `g, ctx := errgroup.WithContext(parentCtx)
for _, url := range urls {
	url := url
	g.Go(func() error { return fetch(ctx, url) })
}
if err := g.Wait(); err != nil {
	return err
}`,
			Explanation: "- **`wg.Add(1)` before `go func()`**: Calling `wg.Add(1)` inside the spawned goroutine creates a race with `wg.Wait()`, which might observe counter `0` and return immediately before the goroutine even starts.\n" +
				"- **`errgroup.WithContext`**: Automatically wraps `WaitGroup`, propagates the first non-nil `error` out of `g.Wait()`, and cancels the derived `ctx` so sibling tasks abort early (fail-fast). It also supports `g.SetLimit(n)` for bounded worker concurrency.",
			Hints: []string{"Consider race conditions with `wg.Wait()` and shared cancellation on first failure."},
		},
		{
			Slug:       "go-gmp-scheduler-model",
			Category:   models.CategoryGo,
			Title:      "Go Scheduler (G-M-P Model) & Work Stealing",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"runtime", "scheduler", "concurrency"},
			Summary:    "Explain Goroutines (G), OS Threads (M), Logical Processors (P), and how Go handles blocking syscalls.",
			Prompt:     "Describe the roles of **G**, **M**, and **P** in the Go runtime scheduler. How does the scheduler keep CPUs busy when a goroutine makes a blocking OS syscall vs a network I/O call?",
			CodeSnippet: `// GOMAXPROCS controls the number of P (logical processors)
runtime.GOMAXPROCS(runtime.NumCPU())`,
			Explanation: "- **G (Goroutine)**: Lightweight user-space execution context (~2 KB initial growable stack).\n" +
				"- **M (Machine)**: OS kernel thread executing Go code.\n" +
				"- **P (Processor)**: Scheduling context (`GOMAXPROCS` count) holding a local runqueue of runnable Gs and an `mcache`.\n\n" +
				"**Blocking Calls:**\n" +
				"- **Network I/O**: Uses the **netpoller** (`epoll`/`kqueue`/`IOCP`). G parks without blocking M; M grabs the next G from P's runqueue.\n" +
				"- **Blocking OS Syscall**: M enters the syscall with G; `sysmon` hands off **P** to another idle/new M so other goroutines keep running. If P's local queue empties, it **steals** half the Gs from another P's runqueue.",
			Hints: []string{"Distinguish async netpoller I/O from synchronous OS syscalls (handoff)."},
		},
		{
			Slug:       "go-strings-bytes-runes",
			Category:   models.CategoryGo,
			Title:      "Strings, Bytes, Runes & UTF-8 Iteration",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"strings", "utf8", "types"},
			Summary:    "Why `len(s)` counts bytes rather than characters and how `for range` decodes UTF-8 runes.",
			Prompt:     "What is the difference between indexing `s[i]` vs `for i, r := range s` on a string containing multi-byte UTF-8 characters? How do you reverse a UTF-8 string safely?",
			CodeSnippet: `s := "Go🚀"
fmt.Println(len(s))                    // 6 bytes!
fmt.Println(utf8.RuneCountInString(s)) // 3 runes`,
			Explanation: "In Go, a `string` is an immutable read-only slice of **UTF-8 bytes**:\n" +
				"- `len(s)` and `s[i]` operate on **bytes** (`byte`/`uint8`).\n" +
				"- `for i, r := range s` decodes full Unicode code points (**`rune` / `int32`**) and advances `i` by 1–4 bytes per rune.\n" +
				"- To reverse a UTF-8 string safely without corrupting multi-byte sequences, convert to `[]rune(s)`, reverse the rune slice in place, and convert back with `string(runes)`.",
			Hints: []string{"A rocket emoji takes 4 bytes in UTF-8."},
		},
		{
			Slug:       "go-select-nil-channel-idioms",
			Category:   models.CategoryGo,
			Title:      "Closed vs Nil Channels in `select` Statements",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"channels", "select", "concurrency"},
			Summary:    "How reading from a closed channel returns immediately and why setting a channel to `nil` disables a `select` branch.",
			Prompt:     "Explain the behavior of send, receive, and `close` on a **nil channel** vs a **closed channel**. How is `ch = nil` used in a `select` fan-in loop?",
			CodeSnippet: `for ch1 != nil || ch2 != nil {
	select {
	case v, ok := <-ch1:
		if !ok { ch1 = nil; continue }
		out <- v
	case v, ok := <-ch2:
		if !ok { ch2 = nil; continue }
		out <- v
	}
}`,
			Explanation: "- **Closed channel**: Receiving never blocks—it drains buffered elements, then forever yields the zero value with `ok == false`. Sending or closing again **panics**.\n" +
				"- **Nil channel**: Sending or receiving **blocks forever** (in `select`, that case is effectively **disabled**!). Closing a nil channel panics.\n" +
				"- **Fan-in idiom**: Assigning `ch1 = nil` when `ok == false` prevents busy-spinning on the closed channel while letting `select` finish draining `ch2`.",
			Hints: []string{"A closed channel always fires immediately in select; a nil channel never fires."},
		},
		{
			Slug:       "go-errors-is-as-wrapping",
			Category:   models.CategoryGo,
			Title:      "Error Wrapping (`%w`), `errors.Is`, `errors.As`, and `errors.Join`",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"errors", "stdlib", "go1.20"},
			Summary:    "Why `errors.Is` and `errors.As` replace `==` and type assertions for wrapped error chains.",
			Prompt:     "Explain why `err == sql.ErrNoRows` breaks when an error is wrapped with `fmt.Errorf(\"...: %w\", err)`, and contrast `errors.Is`, `errors.As`, and `errors.Join`.",
			CodeSnippet: `if err != nil {
	return fmt.Errorf("load user %d: %w", id, err)
}
// Caller:
if errors.Is(err, sql.ErrNoRows) { ... }`,
			Explanation: "- `fmt.Errorf(\"...: %w\", err)` wraps the inner error by implementing `Unwrap() error`. Plain `==` compares only the outermost wrapper, failing on wrapped chains.\n" +
				"- **`errors.Is(err, target)`** traverses the unwrap tree (including multi-error `Unwrap() []error` from `errors.Join`) checking equality or custom `Is(error) bool`.\n" +
				"- **`errors.As(err, &customErr)`** extracts the first matching concrete error type in the chain.",
			Hints: []string{"Think about unwrapping chains and Go 1.20's multi-error `errors.Join`."},
		},
		{
			Slug:       "go-generics-type-constraints",
			Category:   models.CategoryGo,
			Title:      "Go Generics: Type Parameters, `comparable`, and `~T` Underlying Types",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"generics", "types", "go1.18+"},
			Summary:    "Use type constraints, `comparable` map keys, and the tilde `~` approximation operator properly.",
			Prompt:     "What does `~int` mean in a Go generic interface constraint? Why does `comparable` not include interfaces unless they are strictly comparable?",
			CodeSnippet: `type Number interface {
	~int | ~int64 | ~float64
}
type UserID int
// Works with Number only because of ~int!`,
			Explanation: "- **`~int`** matches both `int` and **any defined type whose underlying type is `int`** (e.g., `type UserID int`). Without `~`, `UserID` would be rejected.\n" +
				"- **`comparable`** constrains a type parameter to types supporting `==` and `!=` (required for map keys). Note: Go 1.20 allows ordinary non-type-parameter interfaces to satisfy `comparable` at compile time, though runtime panics can occur if the dynamic value is uncomparable (like a slice).",
			Hints: []string{"Consider `type MyInt int` passed to a generic function accepting `int` vs `~int`."},
		},
		{
			Slug:       "go-escape-analysis-heap-vs-stack",
			Category:   models.CategoryGo,
			Title:      "Stack vs Heap Allocation & Compiler Escape Analysis",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"memory", "gc", "performance"},
			Summary:    "How the Go compiler decides stack vs heap allocation and common patterns that force heap escapes.",
			Prompt:     "Unlike C, returning a pointer to a local variable in Go (`return &User{}`) is safe. Why? List 3 common causes of unexpected heap escapes and how to inspect them.",
			CodeSnippet: `// Inspect escape decisions:
// go build -gcflags="-m -l" ./...
func newUser() *User {
	u := User{Name: "Ada"} // escapes to heap
	return &u
}`,
			Explanation: "Go performs compile-time **escape analysis**: if a variable's lifetime outlives its stack frame (or its size is dynamic/unknown), the compiler allocates it on the **heap** (managed by GC) instead of the goroutine stack.\n\n" +
				"**Common heap escape triggers:**\n" +
				"1. Returning a pointer to a local variable (`return &u`).\n" +
				"2. Boxing values into `any` / `interface{}` (e.g., `fmt.Println(x)`).\n" +
				"3. Sending pointers onto channels or capturing mutated variables in long-lived closures.\n" +
				"4. Slices whose length exceeds small compile-time thresholds (`make([]byte, n)` where `n` is non-constant).\n\n" +
				"Inspect with `go build -gcflags=\"-m\" ./...`.",
			Hints: []string{"Look at `-gcflags=\"-m\"` and interface boxing."},
		},
		{
			Slug:       "go-sync-pool-gc-reuse",
			Category:   models.CategoryGo,
			Title:      "Object Reuse with `sync.Pool` & Per-P Caching",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"performance", "sync", "gc"},
			Summary:    "Reduce GC allocation pressure on hot paths using `sync.Pool`, plus the slice-retention gotcha.",
			Prompt:     "How does `sync.Pool` minimize lock contention across cores? Why must you reset buffers before `Put()` and guard against oversized pooled buffers?",
			CodeSnippet: `var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}
b := bufPool.Get().(*bytes.Buffer)
b.Reset()
defer bufPool.Put(b)`,
			Explanation: "- `sync.Pool` maintains **per-P local pools** (`poolLocal`) so most `Get`/`Put` calls stay lock-free on the current P.\n" +
				"- **Caveats:**\n" +
				"  1. Always `Reset()` before returning (or after `Get`) so stale data doesn't leak across requests.\n" +
				"  2. Never put an arbitrarily huge buffer (e.g., 50 MB) back into the pool; cap max capacity before `Put`.\n" +
				"  3. GC clears `sync.Pool` victims across GC cycles—it is a temporary object cache, **not** a persistent connection pool.",
			Hints: []string{"Remember that GC drains `sync.Pool` and oversized buffers pin heap memory."},
		},
		{
			Slug:       "go-http-server-timeouts-graceful-shutdown",
			Category:   models.CategoryGo,
			Title:      "Production `net/http.Server` Timeouts & Graceful Shutdown",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"http", "production", "stdlib"},
			Summary:    "Why `http.ListenAndServe` defaults are unsafe in production and how to configure timeouts and `Shutdown(ctx)`.",
			Prompt:     "Why should production Go services avoid bare `http.ListenAndServe`? Explain `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, and `srv.Shutdown(ctx)`.",
			CodeSnippet: `srv := &http.Server{
	Addr:              ":8080",
	Handler:           mux,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       15 * time.Second,
	WriteTimeout:      30 * time.Second,
	IdleTimeout:       60 * time.Second,
}`,
			Explanation: "The default `http.Server` has **zero timeouts**, leaving servers vulnerable to Slowloris attacks and leaked sockets.\n" +
				"- **`ReadHeaderTimeout`**: Mitigates Slowloris by capping header read duration.\n" +
				"- **`IdleTimeout`**: Closes idle HTTP/1.1 keep-alive connections.\n" +
				"- **`srv.Shutdown(ctx)`**: Stops accepting new connections, closes idle connections immediately, and waits for active in-flight requests to finish until `ctx` expires (unlike `srv.Close()`, which drops active sockets immediately).",
			Hints: []string{"Think about Slowloris protection and draining in-flight requests on SIGTERM."},
		},
		{
			Slug:       "go-struct-embedding-vs-inheritance",
			Category:   models.CategoryGo,
			Title:      "Struct Embedding vs Inheritance & Method Promotion",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"structs", "composition", "oop"},
			Summary:    "How embedding promotes fields/methods without creating a subtype hierarchy.",
			Prompt:     "Does struct embedding in Go create polymorphism (`[]Base` holding `Derived`)? Explain what receiver value is passed when a promoted method executes.",
			CodeSnippet: `type Base struct{ ID int }
func (b Base) Print() { fmt.Println(b.ID) }

type User struct {
	Base
	Name string
}`,
			Explanation: "Go has **no class inheritance or subtype polymorphism** via structs.\n" +
				"- Embedding `Base` inside `User` promotes `Base`'s fields and methods (`u.Print()`, `u.ID`).\n" +
				"- However, `User` is **not** assignable to `Base`—polymorphism in Go is strictly via **interfaces**.\n" +
				"- Crucially, when `u.Print()` runs, the receiver passed to `Print` is `u.Base`, **not** `u`—so `Base` cannot invoke overridden methods on `User`.",
			Hints: []string{"Method promotion is syntactic delegation to the embedded field, not virtual dispatch."},
		},
		{
			Slug:       "go-value-vs-pointer-receivers",
			Category:   models.CategoryGo,
			Title:      "Value vs Pointer Receivers & Method Sets",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"methods", "interfaces", "pointers"},
			Summary:    "How method sets determine interface satisfaction for `T` vs `*T`.",
			Prompt:     "If `func (u *User) Save()` has a pointer receiver, why does `var s Saver = User{}` fail to compile while `u := User{}; u.Save()` succeeds?",
			CodeSnippet: `type Saver interface { Save() }
type User struct{ Name string }
func (u *User) Save() {}

// var s Saver = User{} // compile error!
var s Saver = &User{}   // OK`,
			Explanation: "- **Method Set Rules**:\n" +
				"  - Value `T` method set: only methods with **value receiver `(T)`**.\n" +
				"  - Pointer `*T` method set: methods with **both `(T)` and `(*T)`**.\n" +
				"- Calling `u.Save()` on an addressable variable `u` succeeds because Go inserts `(&u).Save()` automatically.\n" +
				"- Assigning an unaddressable `User{}` to an interface fails because the value copied into the interface is not addressable, so `*User` methods are absent from `User`'s method set.",
			Hints: []string{"Remember addressability vs interface method set rules."},
		},
		{
			Slug:       "go-race-detector-atomic-vs-mutex",
			Category:   models.CategoryGo,
			Title:      "Data Races, `sync/atomic` & `-race` Detector",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"concurrency", "testing", "atomic"},
			Summary:    "How Go's ThreadSanitizer `-race` detector finds unsynchronized memory accesses and when to use `atomic.Int64`.",
			Prompt:     "Why is `counter++` unsafe across goroutines even on an `int64`? How do `sync/atomic` (Go 1.19+ typed atomics) and `go test -race` help?",
			CodeSnippet: `var hits atomic.Int64
hits.Add(1)
fmt.Println(hits.Load())`,
			Explanation: "`counter++` is three distinct steps: **read, increment, write**—interleaving goroutines causes lost updates and undefined memory visibility under the Go Memory Model.\n" +
				"- **`sync/atomic`** (`atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]`) executes hardware-level atomic read-modify-write instructions with sequential consistency guarantees.\n" +
				"- **`go test -race ./...`** instruments memory accesses via ThreadSanitizer at runtime to catch unsynchronized concurrent read/write or write/write pairs (note: `-race` only detects races on executed code paths).",
			Hints: []string{"`counter++` is not atomic, and `-race` requires executing concurrent paths."},
		},
		{
			Slug:       "go-loop-variable-capture-go122",
			Category:   models.CategoryGo,
			Title:      "For-Loop Variable Capture Semantics (Pre-1.22 vs Go 1.22+)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"go1.22", "closures", "concurrency"},
			Summary:    "How Go 1.22 fixed the classic `for` loop closure variable capture bug.",
			Prompt:     "What did `for _, v := range items { go func() { fmt.Println(v) }() }` print prior to Go 1.22 vs in Go 1.22+? How does `go.mod` version affect it?",
			CodeSnippet: `for _, v := range []int{1, 2, 3} {
	go func() {
		fmt.Println(v)
	}()
}`,
			Explanation: "- **Before Go 1.22**: A single `v` variable was shared across all iterations, so goroutines often all printed the final value (`3, 3, 3`). The workaround was `v := v` or passing `v` as a closure parameter.\n" +
				"- **Go 1.22+**: Each iteration creates a **new per-iteration variable**, so closures safely capture `1`, `2`, `3` (in goroutine scheduling order).\n" +
				"- This behavior applies per module based on the `go 1.22` (or higher) directive in `go.mod`.",
			Hints: []string{"Think about per-loop vs per-iteration variable scoping and `go.mod` compatibility."},
		},
		{
			Slug:       "go-database-sql-pooling",
			Category:   models.CategoryGo,
			Title:      "`database/sql` Connection Pooling & `rows.Close()` Leaks",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"mysql", "database", "stdlib"},
			Summary:    "How `*sql.DB` manages a pool of connections and why forgetting `rows.Close()` exhausts MySQL.",
			Prompt:     "Is `*sql.DB` a single connection? What happens if a handler forgets `defer rows.Close()` or doesn't check `rows.Err()`? How should you tune `SetMaxOpenConns`, `SetMaxIdleConns`, and `SetConnMaxLifetime`?",
			CodeSnippet: `rows, err := db.QueryContext(ctx, "SELECT id FROM users")
if err != nil { return err }
defer rows.Close()
for rows.Next() { ... }
return rows.Err()`,
			Explanation: "`*sql.DB` is a **goroutine-safe connection pool manager**, not a single connection.\n" +
				"- An unclosed `*sql.Rows` holds its underlying MySQL connection open until exhausted (`rows.Next()` returns `false` on EOF, or `rows.Close()` is called). Early returns without `defer rows.Close()` leak connections until `MaxOpenConns` blocks the entire service!\n" +
				"- Always check `rows.Err()` after the loop because mid-stream network/context errors stop `rows.Next()` silently.\n" +
				"- Set `SetConnMaxLifetime` shorter than MySQL's `wait_timeout` so stale sockets are recycled proactively.",
			Hints: []string{"Consider what holds a pooled MySQL connection busy during `db.QueryContext`."},
		},
		{
			Slug:       "go-json-marshal-streaming-vs-unmarshal",
			Category:   models.CategoryGo,
			Title:      "`json.Unmarshal` vs `json.NewDecoder` & `omitempty` Gotchas",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"json", "http", "stdlib"},
			Summary:    "Distinguish buffered `Unmarshal` vs streaming `Decoder`, `omitempty` on zero values, and `json.Number`.",
			Prompt:     "Why does `omitempty` hide `false` and `0` even when intentionally sent, and how do you distinguish an omitted field from `null` or `0` in Go REST APIs?",
			CodeSnippet: `type PatchUser struct {
	Active *bool ` + "`json:\"active,omitempty\"`" + ` // nil = omitted, &false = explicitly false
}`,
			Explanation: "- With value types (`bool`, `int`, `string`), `omitempty` omits the field whenever it equals its **zero value** (`false`, `0`, `\"\"`).\n" +
				"- Using **pointer fields** (`*bool`, `*int`) in PATCH DTOs distinguishes \"not provided\" (`nil`) from explicitly `false` or `0`.\n" +
				"- **`json.Unmarshal`** parses an in-memory `[]byte` (supports `http.MaxBytesReader` body caps cleanly), while **`json.NewDecoder`** streams from an `io.Reader` (useful for NDJSON streams; remember `UseNumber()` to avoid `float64` precision loss on 64-bit IDs).",
			Hints: []string{"Think about zero values in PATCH requests and 53-bit float64 precision limits."},
		},
		{
			Slug:       "go-sync-once-and-oncefunc",
			Category:   models.CategoryGo,
			Title:      "Thread-Safe Lazy Initialization with `sync.Once` & `sync.OnceValue`",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"sync", "initialization", "go1.21+"},
			Summary:    "Guarantee one-time initialization across concurrent goroutines without double-checked locking bugs.",
			Prompt:     "Why is naive double-checked locking (`if x == nil { mu.Lock(); ... }`) broken under the Go Memory Model, and how do `sync.Once` and Go 1.21's `sync.OnceValue` solve it?",
			CodeSnippet: `var getConfig = sync.OnceValue(func() *Config {
	return loadConfigFromEnv()
})`,
			Explanation: "Naive double-checked locking without atomic/memory barriers allows the CPU/compiler to reorder pointer publication before struct field writes complete, exposing a partially initialized struct to another goroutine.\n" +
				"- **`sync.Once.Do(fn)`** guarantees `fn` runs **at most once** and **all concurrent callers block until `fn` finishes** (happens-before guarantee).\n" +
				"- **`sync.OnceValue` / `sync.OnceValues`** (Go 1.21+) simplify lazy memoized constructors cleanly with generics.",
			Hints: []string{"Mention instruction reordering and happens-before guarantees."},
		},
		{
			Slug:       "go-pprof-cpu-memory-profiling",
			Category:   models.CategoryGo,
			Title:      "Profiling Go Services with `pprof` (CPU, Heap, Goroutines)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"observability", "pprof", "performance"},
			Summary:    "Diagnose CPU hotspots, heap retention (`inuse_space` vs `alloc_space`), and goroutine leaks with `net/http/pprof`.",
			Prompt:     "When diagnosing high memory usage in Go with `pprof`, what is the difference between `alloc_space` and `inuse_space`? Why should `/debug/pprof` never be exposed on a public port?",
			CodeSnippet: `// Separate internal admin listener:
go http.ListenAndServe("127.0.0.1:6060", nil) // with _ "net/http/pprof"`,
			Explanation: "- **`inuse_space`**: Memory currently live on the heap (finds **memory leaks / retained objects**).\n" +
				"- **`alloc_space`**: Cumulative bytes allocated since startup (finds **high allocation churn causing heavy GC CPU** even if objects are short-lived).\n" +
				"- Always bind `net/http/pprof` to an **internal/localhost port** (`127.0.0.1:6060`), never the public router (`http.DefaultServeMux` leak risk + CPU DoS via `/debug/pprof/profile`).",
			Hints: []string{"Contrast live heap retention vs cumulative GC churn."},
		},
		{
			Slug:       "go-reflection-vs-code-gen",
			Category:   models.CategoryGo,
			Title:      "Reflection (`reflect`) Tradeoffs vs Generics & Code Generation",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"reflect", "generics", "architecture"},
			Summary:    "When `reflect` is appropriate (serialization, struct tags) vs when generics or `go generate` are superior.",
			Prompt:     "What are the runtime and type-safety costs of `reflect` in Go, and when should you pick `reflect`, generics, or `go generate`?",
			CodeSnippet: `t := reflect.TypeOf(v)
for i := 0; i < t.NumField(); i++ {
	tag := t.Field(i).Tag.Get("json")
}`,
			Explanation: "- **`reflect`** inspects runtime types and struct tags dynamically, powering `encoding/json`, ORMs, and dependency validators. Its costs are heap allocations (`reflect.Value` boxing), slower execution (~10–100x slower than static calls), and runtime panics instead of compile-time errors.\n" +
				"- Use **generics** for type-safe algorithms/containers.\n" +
				"- Use **`go generate`** (`stringer`, `sqlc`, `mockgen`) when you need zero-overhead static code derived from types or SQL queries.",
			Hints: []string{"Consider struct tags vs compile-time type safety."},
		},
		{
			Slug:       "go-testing-table-driven-benchmarks-fuzz",
			Category:   models.CategoryGo,
			Title:      "Table-Driven Tests, Subtests, Benchmarks (`b.Loop`), and Fuzzing",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"testing", "benchmarks", "fuzzing"},
			Summary:    "Idiomatic Go testing patterns: `t.Helper()`, `t.Parallel()`, `go test -bench`, and native `Fuzz*` targets.",
			Prompt:     "Explain why idiomatic Go uses table-driven tests with `t.Run`, what `t.Helper()` does, and how native fuzz testing (`testing.F`) discovers edge cases.",
			CodeSnippet: `func FuzzParse(f *testing.F) {
	f.Add("{\"ok\":true}")
	f.Fuzz(func(t *testing.T, raw string) {
		_ = Parse(raw) // must never panic!
	})
}`,
			Explanation: "- **Table-driven tests + `t.Run`**: Keep assertions DRY, isolate each case's output, and enable `-run TestName/CaseName` filtering.\n" +
				"- **`t.Helper()`**: Marks a test utility function so failure line numbers report the **caller line**, not inside the helper.\n" +
				"- **Native Fuzzing (`go test -fuzz=FuzzParse`)**: Mutates seed inputs using coverage-guided instrumentation to expose panics, OOB slices, and parser crashes automatically.",
			Hints: []string{"Think about caller line reporting and coverage-guided input mutation."},
		},
		{
			Slug:       "go-slog-structured-logging",
			Category:   models.CategoryGo,
			Title:      "Structured Logging with `log/slog` & Context Correlation",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"logging", "slog", "go1.21+"},
			Summary:    "Use Go 1.21+'s zero-alloc-friendly `log/slog` with JSON handlers and `slog.Attr`.",
			Prompt:     "Why did Go 1.21 introduce `log/slog`, and how does `slog.LogAttrs` reduce allocations on hot request paths?",
			CodeSnippet: `logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.LogAttrs(ctx, slog.LevelInfo, "request_done",
	slog.String("method", r.Method),
	slog.Int("status", 200),
)`,
			Explanation: "- **`log/slog`** standardizes leveled (`Debug`, `Info`, `Warn`, `Error`), structured key-value logging (text or JSON) in the standard library.\n" +
				"- **`slog.LogAttrs`** with typed constructors (`slog.String`, `slog.Int`) avoids boxing arguments into `[]any` (`interface{}`), keeping hot-path logging near zero-allocation.\n" +
				"- Attach request trace IDs once via `logger = logger.With(slog.String(\"trace_id\", id))`.",
			Hints: []string{"Notice `slog.LogAttrs` avoids `any` variadic slice boxing."},
		},
	}
}
