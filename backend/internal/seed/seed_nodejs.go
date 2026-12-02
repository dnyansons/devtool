package seed

import "Dnyansons/internal/models"

func nodejsQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "nodejs-event-loop-phases-microtasks",
			Category:   models.CategoryNodeJS,
			Title:      "Node.js Event Loop Phases, `nextTick` & Microtask Queue",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"event-loop", "libuv", "async"},
			Summary:    "Order of execution across timers, poll, check (`setImmediate`), `Promise.then`, and `process.nextTick`.",
			Prompt:     "List the major phases of the libuv Event Loop and explain the exact priority difference between `process.nextTick()`, `Promise.resolve().then()`, `setTimeout(..., 0)`, and `setImmediate()`.",
			CodeSnippet: `setTimeout(() => console.log('timeout'), 0);
setImmediate(() => console.log('immediate'));
Promise.resolve().then(() => console.log('promise'));
process.nextTick(() => console.log('nextTick'));`,
			Explanation: "**Microtasks drain between every phase** (and after every callback in Node 11+):\n" +
				"1. **`process.nextTick` queue** runs **first** (highest priority, before Promises! Recursive `nextTick` can starve I/O).\n" +
				"2. **Promise Microtask queue** runs next.\n" +
				"3. **Event Loop Phases**: `timers` (`setTimeout`/`setInterval`) -> `pending callbacks` -> `idle/prepare` -> **`poll`** (I/O callbacks) -> **`check`** (`setImmediate`) -> `close callbacks`.\n\n" +
				"Inside an `fs.readFile` (`poll` phase) callback, **`setImmediate` always fires before `setTimeout(..., 0)`** because `check` immediately follows `poll`!",
			Hints: []string{"`nextTick` -> Promise microtasks -> timers / poll / check (`setImmediate`)."},
		},
		{
			Slug:       "nodejs-streams-and-backpressure",
			Category:   models.CategoryNodeJS,
			Title:      "Node.js Streams, Backpressure & `stream.pipeline`",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"streams", "memory", "performance"},
			Summary:    "Prevent Out-Of-Memory crashes on multi-GB files/HTTP responses using `pipeline` and backpressure.",
			Prompt:     "What is **backpressure** in Node.js Writable streams, why is `stream.pipeline()` preferred over `.pipe()`, and what happens when `writable.write(chunk)` returns `false`?",
			CodeSnippet: `const { pipeline } = require('stream/promises');
await pipeline(
  fs.createReadStream('big.csv'),
  zlib.createGzip(),
  res
);`,
			Explanation: "- When a fast Readable produces data faster than a slow Writable (disk/network socket) can drain it, `writable.write(chunk)` buffers in RAM until `highWaterMark` is exceeded and returns **`false`**—signaling the producer to pause (`readable.pause()`) until the `'drain'` event fires.\n" +
				"- **`stream.pipeline()`** handles backpressure automatically **and** properly destroys all streams and propagates errors on failure—whereas `.pipe()` does not forward errors or destroy upstream streams, leaking file descriptors!",
			Hints: []string{"Contrast `.pipe()` error/cleanup leaks with `stream.pipeline()`."},
		},
		{
			Slug:       "nodejs-libuv-thread-pool",
			Category:   models.CategoryNodeJS,
			Title:      "Libuv Thread Pool (`UV_THREADPOOL_SIZE`) vs OS Async I/O",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"libuv", "concurrency", "performance"},
			Summary:    "Which Node.js APIs use the 4-thread libuv pool (DNS lookup, `fs`, `crypto`) vs kernel non-blocking sockets.",
			Prompt:     "Node.js is often called 'single-threaded', yet uses background threads. Which APIs block the 4-thread `UV_THREADPOOL_SIZE` pool, and why does `dns.lookup` behave differently from `dns.resolve`?",
			CodeSnippet: `// Default UV_THREADPOOL_SIZE = 4 (max 1024)
// Uses thread pool: fs.*, crypto.pbkdf2/scrypt, zlib.*, dns.lookup`,
			Explanation: "- **Network sockets (TCP/HTTP)** use OS non-blocking kernel epoll/kqueue/IOCP directly with **zero libuv worker threads**.\n" +
				"- **Libuv Thread Pool (default 4 threads)** handles blocking C/OS operations that lack portable async syscalls: **`fs.*`**, **`crypto.pbkdf2` / `scrypt`**, **`zlib`**, and **`dns.lookup()`** (which calls blocking C `getaddrinfo`, unlike `dns.resolve()` which sends async UDP packets!).\n" +
				"- Heavy `fs` + `scrypt` workloads can saturate all 4 threads and stall unrelated DNS lookups unless `UV_THREADPOOL_SIZE` is increased.",
			Hints: []string{"Compare `dns.lookup` (`getaddrinfo` in threadpool) vs `dns.resolve` (async UDP)."},
		},
		{
			Slug:       "nodejs-worker-threads-vs-cluster-vs-child-process",
			Category:   models.CategoryNodeJS,
			Title:      "Worker Threads vs `cluster` vs `child_process`",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"scaling", "workers", "cpu"},
			Summary:    "Choose the right multi-core scaling primitive for CPU-bound work, HTTP scaling, or external binaries.",
			Prompt:     "How do `worker_threads`, `cluster`, and `child_process` differ in memory sharing, startup cost, and ideal use cases?",
			CodeSnippet: `const { Worker } = require('worker_threads');
// Shares memory via SharedArrayBuffer; separate V8 isolate & Event Loop per thread`,
			Explanation: "- **`worker_threads`**: Multiple JS threads in **one process** (separate V8 isolates/event loops, can share `SharedArrayBuffer` / transfer `ArrayBuffer`). Best for **CPU-intensive JS** (image resizing, crypto, JSON/CSV crunching) without blocking the main HTTP event loop.\n" +
				"- **`cluster`**: Forks multiple full OS Node processes sharing the **same listening TCP port** via round-robin IPC—best for scaling an HTTP server across all CPU cores (with process crash isolation).\n" +
				"- **`child_process` (`spawn`/`execFile`)**: Launches independent OS processes (Python/Go/FFmpeg binaries); prefer `execFile`/`spawn` with `shell: false` to prevent command injection.",
			Hints: []string{"Compare shared process threads (`worker_threads`) vs forked processes (`cluster`)."},
		},
		{
			Slug:       "nodejs-commonjs-vs-esm",
			Category:   models.CategoryNodeJS,
			Title:      "CommonJS (`require`) vs ES Modules (`import`)",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"modules", "esm", "commonjs"},
			Summary:    "Synchronous dynamic `require` copies vs static asynchronous ESM live bindings and top-level `await`.",
			Prompt:     "List 4 key differences between CommonJS (`require`/`module.exports`) and ES Modules (`import`/`export`) in Node.js.",
			CodeSnippet: `// ESM: static live bindings, top-level await, no __dirname (use import.meta.url)
import { fileURLToPath } from 'url';`,
			Explanation: "1. **Loading**: `require()` is **synchronous** and dynamic (can run inside `if`); `import` is **asynchronous** and statically parsed (enabling tree-shaking).\n" +
				"2. **Bindings**: CJS exports **value copies** (for primitives); ESM exports **live read-only bindings**.\n" +
				"3. **Globals**: ESM lacks `__dirname`, `__filename`, and `require` (use `import.meta.dirname` in Node 20.11+ or `fileURLToPath(import.meta.url)`).\n" +
				"4. **Interoperability**: ESM can `import` CJS, whereas CJS can only load async ESM via dynamic `await import(...)` (until Node 22+ `require(esm)`).",
			Hints: []string{"Compare sync value copies vs async static live bindings and `__dirname`."},
		},
		{
			Slug:       "nodejs-memory-leaks-v8-gc",
			Category:   models.CategoryNodeJS,
			Title:      "Diagnosing Node.js Memory Leaks & V8 Generational GC",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"memory", "v8", "debugging"},
			Summary:    "How V8's Scavenger (Young Gen) & Mark-Sweep-Compact (Old Gen) work and common Node leak sources.",
			Prompt:     "List 4 common causes of memory leaks in long-running Node.js services and how you capture/compare heap snapshots to locate them.",
			CodeSnippet: `// Inspect heap usage or run with --inspect for Chrome DevTools Memory profiler:
console.log(process.memoryUsage().heapUsed);`,
			Explanation: "**Common Node.js Leak Sources:**\n" +
				"1. Unbounded in-memory caches/Maps (missing LRU eviction or TTL).\n" +
				"2. Forgotten `EventEmitter` listeners (`emitter.on(...)` without `off`, triggering MaxListenersExceededWarning).\n" +
				"3. Unclosed timers (`setInterval`) or closures capturing large request buffers.\n" +
				"4. Global arrays/logs accumulating per-request metadata.\n\n" +
				"**Debugging:** Take **3 Heap Snapshots** via `--inspect` / `v8.writeHeapSnapshot()` (before, under load, after GC) and inspect **Objects allocated between Snapshot 1 & 2** in Chrome DevTools / Clinic.js.",
			Hints: []string{"Think about unbounded caches, EventEmitter listeners, and 3-snapshot diffing."},
		},
		{
			Slug:       "nodejs-buffer-vs-uint8array",
			Category:   models.CategoryNodeJS,
			Title:      "Node.js `Buffer` Internals, `Buffer.alloc` vs `allocUnsafe`",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"buffer", "security", "binary"},
			Summary:    "Why `Buffer.allocUnsafe` can leak uninitialized memory secrets and how `Buffer` extends `Uint8Array`.",
			Prompt:     "Why was `new Buffer()` deprecated, and what is the security vs speed tradeoff between `Buffer.alloc(size)` and `Buffer.allocUnsafe(size)`?",
			CodeSnippet: `const safe = Buffer.alloc(1024);       // zero-filled!
const fast = Buffer.allocUnsafe(1024); // may contain old memory bytes until overwritten`,
			Explanation: "- `Buffer` is a subclass of `Uint8Array` allocated outside V8's main JS heap (in C++ slab pools for small buffers <= 4 KB).\n" +
				"- **`Buffer.alloc(n)`** zero-fills the memory—safe against exposing stale heap secrets.\n" +
				"- **`Buffer.allocUnsafe(n)`** skips zeroing for raw speed, meaning the buffer initially contains **old sensitive bytes** (passwords/tokens from earlier allocations). Only use `allocUnsafe` if you immediately overwrite every byte before exposing it.",
			Hints: []string{"Consider zero-initialization vs leftover sensitive slab memory."},
		},
		{
			Slug:       "nodejs-eventemitter-sync-vs-async-errors",
			Category:   models.CategoryNodeJS,
			Title:      "`EventEmitter` Synchronous Dispatch & Unhandled `'error'` Crashes",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"events", "error-handling", "internals"},
			Summary:    "Why `EventEmitter.emit()` runs listeners synchronously and why emitting `'error'` without a listener crashes Node.",
			Prompt:     "Are `EventEmitter` callbacks invoked asynchronously? What happens if an `EventEmitter` emits `'error'` with zero `'error'` listeners attached?",
			CodeSnippet: `const ee = new EventEmitter();
ee.on('error', (err) => console.error('Handled:', err.message));
ee.emit('error', new Error('boom')); // crashes process if no 'error' listener exists!`,
			Explanation: "- `EventEmitter.emit()` invokes all registered listeners **synchronously in registration order** (not via the event loop!).\n" +
				"- **`'error'` event special rule**: If an `EventEmitter` (such as a Stream, HTTP client, or Socket) emits `'error'` with no `'error'` listener attached, Node **throws the error as an uncaught exception**, crashing the process!",
			Hints: []string{"Listeners execute synchronously, and `'error'` has special uncaught behavior."},
		},
		{
			Slug:       "nodejs-express-middleware-error-handling",
			Category:   models.CategoryNodeJS,
			Title:      "Express/HTTP Middleware Pipeline & Async Error Handling",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"express", "http", "middleware"},
			Summary:    "Why Express 4 ignores rejected async promises without `next(err)` and how 4-arg error middleware works.",
			Prompt:     "In Express 4, why does `app.get('/x', async (req, res) => { throw new Error('fail'); })` hang the request instead of hitting the error middleware? How do you fix it?",
			CodeSnippet: `// Express 4 wrapper (Express 5 handles async rejections natively):
const wrap = (fn) => (req, res, next) => Promise.resolve(fn(req, res, next)).catch(next);

// 4-argument error handler MUST have (err, req, res, next):
app.use((err, req, res, next) => res.status(500).json({ error: err.message }));`,
			Explanation: "- Express 4 only catches **synchronous** throws inside route handlers; an `async` handler returns a rejected `Promise` that Express 4 never `.catch()`es—leaving the HTTP response hanging!\n" +
				"- Wrap async handlers with `.catch(next)` (or upgrade to Express 5 / Fastify / Koa).\n" +
				"- Error-handling middleware is identified strictly by having **4 parameters** `(err, req, res, next)`.",
			Hints: []string{"Notice `.catch(next)` and the 4-argument `(err, req, res, next)` signature."},
		},
		{
			Slug:       "nodejs-promise-combinators",
			Category:   models.CategoryNodeJS,
			Title:      "`Promise.all` vs `allSettled` vs `race` vs `any`",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"promises", "async", "concurrency"},
			Summary:    "Short-circuit vs complete-all semantics across JavaScript's four Promise combinators.",
			Prompt:     "Compare the resolution/rejection behavior of `Promise.all`, `Promise.allSettled`, `Promise.race`, and `Promise.any`.",
			CodeSnippet: `const results = await Promise.allSettled([fetchA(), fetchB()]);
// Each item: { status: 'fulfilled', value } | { status: 'rejected', reason }`,
			Explanation: "- **`Promise.all`**: Resolves when **all** fulfill; rejects **immediately** on the first rejection (fail-fast).\n" +
				"- **`Promise.allSettled`**: Waits for **every** promise to settle (never rejects), returning `{ status, value | reason }` objects—ideal for batch webhooks/fan-out.\n" +
				"- **`Promise.race`**: Settles (fulfills OR rejects) as soon as the **first** promise settles (classic timeout pattern).\n" +
				"- **`Promise.any`**: Resolves on the **first fulfillment** (ignores earlier rejections); rejects with `AggregateError` only if *all* fail.",
			Hints: []string{"Focus on first-reject vs wait-for-all vs first-fulfill."},
		},
		{
			Slug:       "nodejs-asynclocalstorage-request-context",
			Category:   models.CategoryNodeJS,
			Title:      "Request-Scoped Context & Trace IDs via `AsyncLocalStorage`",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"async_hooks", "logging", "observability"},
			Summary:    "Propagate request/trace IDs across async callbacks and Promises cleanly without passing `req` everywhere.",
			Prompt:     "How does `AsyncLocalStorage` (from `node:async_hooks`) achieve Go-like request-scoped context propagation across `await` boundaries?",
			CodeSnippet: `const { AsyncLocalStorage } = require('async_hooks');
const als = new AsyncLocalStorage();

app.use((req, res, next) => {
  als.run({ traceId: req.headers['x-trace-id'] }, next);
});`,
			Explanation: "- Unlike PHP-FPM globals, Node shares one process across thousands of concurrent requests—storing `global.currentUser` would corrupt requests across `await` points!\n" +
				"- **`AsyncLocalStorage`** tracks asynchronous execution contexts across Promises, timers, and callbacks so `als.getStore()?.traceId` returns the exact request's store inside any nested service or logger without threading `ctx` through every function signature.",
			Hints: []string{"Contrast global variables under concurrent `await` vs async execution context tracking."},
		},
		{
			Slug:       "nodejs-graceful-shutdown-sigterm",
			Category:   models.CategoryNodeJS,
			Title:      "Graceful HTTP Shutdown (`SIGTERM`) & Keep-Alive Connections",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"production", "http", "docker"},
			Summary:    "Drain in-flight requests, close MySQL/Redis pools, and handle idle HTTP keep-alive sockets on shutdown.",
			Prompt:     "Why does `server.close()` hang for minutes during Kubernetes/Docker rolling deployments if idle HTTP keep-alive sockets are open?",
			CodeSnippet: `process.on('SIGTERM', () => {
  server.close(async () => {
    await dbPool.end();
    process.exit(0);
  });
  server.closeIdleConnections?.(); // Node 18.2+
});`,
			Explanation: "- `server.close()` stops accepting *new* TCP connections, but waits for all open connections—including **idle HTTP/1.1 keep-alive connections**—to close before invoking its callback.\n" +
				"- In Node 18.2+, call **`server.closeIdleConnections()`** (and set a forced timeout fallback before `SIGKILL` arrives), then cleanly close DB/Redis pools.",
			Hints: []string{"Think about open idle keep-alive sockets holding `server.close()` open."},
		},
		{
			Slug:       "nodejs-prototype-pollution-and-security",
			Category:   models.CategoryNodeJS,
			Title:      "Prototype Pollution, ReDoS & Command Injection Defenses",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"security", "v8", "api"},
			Summary:    "Prevent `__proto__` / `constructor.prototype` merges, catastrophic regex backtracking, and shell injection.",
			Prompt:     "How does Prototype Pollution occur during naive recursive object merging (`merge(target, req.body)`), and how do you block it?",
			CodeSnippet: `// Block __proto__, constructor, prototype keys (or use Object.create(null) / Map)
if (key === '__proto__' || key === 'constructor' || key === 'prototype') continue;`,
			Explanation: "- **Prototype Pollution**: Merging untrusted JSON containing `{\"__proto__\": {\"isAdmin\": true}}` mutates `Object.prototype`, affecting every object in the Node process! Block `__proto__`, `constructor`, `prototype`, validate schemas (Zod/Ajv), or use `Map` / `Object.create(null)`.\n" +
				"- **ReDoS**: Catastrophic backtracking in JS `RegExp` blocks the single Event Loop thread for seconds—avoid nested quantifiers `(a+)+` or use `re2`.\n" +
				"- **Command Injection**: Prefer `execFile(bin, argsArray)` over `exec(shellCmdString)`.",
			Hints: []string{"Mention `Object.prototype` mutation, `Map`, and event-loop blocking ReDoS."},
		},
		{
			Slug:       "nodejs-http-keepalive-agent-pooling",
			Category:   models.CategoryNodeJS,
			Title:      "Outbound HTTP Performance: Keep-Alive `http.Agent` & Timeouts",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"http", "networking", "performance"},
			Summary:    "Reuse TCP/TLS handshakes across microservice calls and avoid ephemeral port exhaustion.",
			Prompt:     "What happens when a Node.js backend makes thousands of outbound HTTPS calls using default `https.request` (pre-Node 19) without `keepAlive: true`?",
			CodeSnippet: `const agent = new https.Agent({ keepAlive: true, maxSockets: 64 });`,
			Explanation: "- Without `keepAlive: true` (default `false` prior to Node 19, `true` in Node 19+), every outbound HTTPS request opens a **brand new TCP + TLS handshake**, spiking latency and leaving thousands of sockets in OS **`TIME_WAIT`** state (ephemeral port exhaustion).\n" +
				"- Always enable `keepAlive: true` with bounded `maxSockets`, and set explicit request timeouts using **`AbortSignal.timeout(ms)`**.",
			Hints: []string{"Think about TCP+TLS handshake overhead and `TIME_WAIT` port exhaustion."},
		},
		{
			Slug:       "nodejs-error-first-callbacks-and-promisify",
			Category:   models.CategoryNodeJS,
			Title:      "Error-First Callbacks, `util.promisify` & Unhandled Rejections",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"async", "promises", "stdlib"},
			Summary:    "Why Node callbacks put `err` first, how `util.promisify` wraps them, and Node 15+ unhandled rejection exit behavior.",
			Prompt:     "Why did Node.js standardize `(err, result)` callbacks, and what happens in Node 15+ if an `async` Promise rejects without a `.catch()` or `try/catch`?",
			CodeSnippet: `const { promisify } = require('util');
const readFileAsync = promisify(fs.readFile);`,
			Explanation: "- **Error-first convention** (`(err, data)`) forces callers to check `if (err)` before reading `data`.\n" +
				"- **`util.promisify(fn)`** converts standard `(..., (err, val) => ...)` functions into Promise-returning functions (prefer `fs.promises` directly today).\n" +
				"- **Node 15+**: Unhandled Promise rejections throw an uncaught error and **terminate the Node process with a non-zero exit code** (instead of silently logging a deprecation warning).",
			Hints: []string{"Mention Node 15+ terminating on `unhandledRejection`."},
		},
		{
			Slug:       "nodejs-rate-limiting-and-cors",
			Category:   models.CategoryNodeJS,
			Title:      "API Rate Limiting (Token Bucket / Redis) & CORS Preflight",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"api", "security", "redis"},
			Summary:    "Why in-memory rate limiters fail across multiple Node instances and how browsers handle CORS `OPTIONS`.",
			Prompt:     "Why does an in-memory rate-limit Map break behind a load balancer with 4 Node instances, and what triggers a browser CORS preflight (`OPTIONS`) request?",
			CodeSnippet: `// Shared Redis atomic Lua/INCR+EXPIRE rate limiter across all Node replicas
// Preflight OPTIONS triggered by custom headers (Authorization, X-Session-Key) or PUT/DELETE`,
			Explanation: "- In-memory rate limiters track hits per-process—with 4 replicas, an attacker gets `4x` the limit (or inconsistent 429s). Store sliding-window or token-bucket counters in **Redis** using atomic Lua scripts.\n" +
				"- **CORS Preflight (`OPTIONS`)** triggers whenever a browser request isn't a \"simple request\" (e.g., uses `Content-Type: application/json`, `Authorization`, custom headers, or `PUT`/`DELETE`/`PATCH`).",
			Hints: []string{"Contrast per-process memory vs shared Redis and simple requests vs `OPTIONS` preflight."},
		},
		{
			Slug:       "nodejs-mysql-prepared-statements-and-pools",
			Category:   models.CategoryNodeJS,
			Title:      "MySQL Connection Pools in Node.js (`mysql2/promise`) & Pooling Leaks",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"mysql", "database", "pooling"},
			Summary:    "Use parameterized `pool.execute()` and always `conn.release()` in `finally` during manual transactions.",
			Prompt:     "In `mysql2/promise`, what is the difference between `pool.query()` and `pool.execute()`, and what happens if an error skips `connection.release()` in a transaction?",
			CodeSnippet: `const conn = await pool.getConnection();
try {
  await conn.beginTransaction();
  await conn.execute('UPDATE accounts SET balance = balance - ? WHERE id = ?', [50, 1]);
  await conn.commit();
} catch (err) {
  await conn.rollback();
  throw err;
} finally {
  conn.release(); // ALWAYS release back to pool!
}`,
			Explanation: "- **`pool.execute()`** uses true MySQL server-side **prepared statements** (`PREPARE` + `EXECUTE`, cached per connection), whereas `pool.query()` formats placeholders client-side.\n" +
				"- Forgetting `conn.release()` inside a `finally` block leaks connections until `connectionLimit` is reached and every subsequent DB call hangs forever.",
			Hints: []string{"Always wrap `conn.release()` inside `finally`."},
		},
		{
			Slug:       "nodejs-abortcontroller-timeouts",
			Category:   models.CategoryNodeJS,
			Title:      "Canceling Slow Async Operations with `AbortController` & `AbortSignal`",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"async", "timeouts", "stdlib"},
			Summary:    "Pass `AbortSignal` into `fetch`, `fs.readFile`, `timers/promises`, and `events.on` for clean timeouts.",
			Prompt:     "How do you enforce a 3-second timeout on `fetch()` or `setTimeout` from `timers/promises` in modern Node.js using `AbortSignal`?",
			CodeSnippet: `const res = await fetch('https://api.example.com/data', {
  signal: AbortSignal.timeout(3000),
});`,
			Explanation: "`AbortController` and `AbortSignal` provide unified cancellation across Node APIs (`fetch`, `fs.promises`, `http.request`, `timers/promises`, `EventEmitter`).\n" +
				"- **`AbortSignal.timeout(3000)`** creates a self-cleaning signal that aborts with a `TimeoutError` after 3s without needing manual `clearTimeout` boilerplate.\n" +
				"- **`AbortSignal.any([userSignal, timeoutSignal])`** composes client disconnect + timeout signals.",
			Hints: []string{"Think about `AbortSignal.timeout(ms)` and propagating cancellation."},
		},
		{
			Slug:       "nodejs-event-loop-blocking-detection",
			Category:   models.CategoryNodeJS,
			Title:      "Detecting & Preventing Event Loop Blocking (`JSON.parse`, Crypto, Loops)",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"performance", "event-loop", "monitoring"},
			Summary:    "Measure event loop lag via `perf_hooks.monitorEventLoopDelay` and offload CPU spikes.",
			Prompt:     "Why can `JSON.parse(huge50MBPayload)` stall health checks and WebSocket heartbeats for all connected users in Node.js, and how do you measure Event Loop Delay?",
			CodeSnippet: `const { monitorEventLoopDelay } = require('perf_hooks');
const h = monitorEventLoopDelay({ resolution: 20 });
h.enable();`,
			Explanation: "`JSON.parse` / `JSON.stringify` / large synchronous loops run **synchronously on the single V8 main thread**—while blocked, **zero** incoming HTTP requests, timers, or health checks can make progress!\n" +
				"- Monitor lag in production using `perf_hooks.monitorEventLoopDelay()` (track p99 delay; healthy < 10–20 ms).\n" +
				"- **Fixes**: Cap body limits, stream large JSON/CSV (`stream-json`), or offload heavy parsing/compression to `worker_threads`.",
			Hints: []string{"Mention `monitorEventLoopDelay` and streaming/offloading large payloads."},
		},
		{
			Slug:       "nodejs-crypto-scrypt-timing-safe",
			Category:   models.CategoryNodeJS,
			Title:      "Node.js `crypto`: `randomBytes`, `scrypt`, HMAC & `timingSafeEqual`",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"security", "crypto", "stdlib"},
			Summary:    "Use built-in CSPRNG, memory-hard password hashing, and length-checked `crypto.timingSafeEqual`.",
			Prompt:     "Why does `crypto.timingSafeEqual(a, b)` throw a `RangeError` if buffer lengths differ, and how should you safely verify webhook HMAC signatures in Node.js?",
			CodeSnippet: `const expected = Buffer.from(crypto.createHmac('sha256', secret).update(rawBody).digest('hex'));
const got = Buffer.from(sigHex);
const valid = expected.length === got.length && crypto.timingSafeEqual(expected, got);`,
			Explanation: "- `crypto.timingSafeEqual` requires **identical byte lengths** (`a.length === b.length`) or it throws `RangeError`—check lengths first, or compare fixed-length HMAC digests of both inputs.\n" +
				"- Always generate tokens with `crypto.randomBytes` / `crypto.randomUUID()` (never `Math.random()`!), and hash passwords with `crypto.scrypt` (async, uses libuv threadpool).",
			Hints: []string{"Always check `expected.length === got.length` before `crypto.timingSafeEqual`."},
		},
		{
			Slug:       "nodejs-process-signals-uncaught-exceptions",
			Category:   models.CategoryNodeJS,
			Title:      "`uncaughtException` vs `unhandledRejection` & Why Crash-and-Restart Is Safer",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"reliability", "errors", "production"},
			Summary:    "Never swallow `uncaughtException` and continue serving—log, drain if safe, exit, and let orchestrator restart.",
			Prompt:     "Why does the Node.js documentation warn against catching `uncaughtException` to keep an HTTP server running indefinitely?",
			CodeSnippet: `process.on('uncaughtException', (err) => {
  logger.fatal({ err }, 'Uncaught exception; shutting down');
  process.exit(1); // let systemd / Kubernetes / PM2 restart clean process!
});`,
			Explanation: "An `uncaughtException` leaves the process in an **unknown corrupted state**—locks, file descriptors, streams, or partial transactions mid-flight were aborted at arbitrary lines, causing silent data corruption or resource leaks if execution continues.\n" +
				"- Use `uncaughtException` **only** for synchronous logging/cleanup before calling `process.exit(1)` so your process supervisor restarts a clean instance.",
			Hints: []string{"Think about corrupted in-flight state and leaked resources."},
		},
		{
			Slug:       "nodejs-npm-package-lock-supply-chain",
			Category:   models.CategoryNodeJS,
			Title:      "`npm install` vs `npm ci`, `package-lock.json` & Supply-Chain Hygiene",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"npm", "ci-cd", "security"},
			Summary:    "Deterministic CI builds with `npm ci`, integrity hashes, and `--ignore-scripts` security.",
			Prompt:     "What is the difference between `npm install` and `npm ci` in CI/CD pipelines, and why should `package-lock.json` always be committed?",
			CodeSnippet: `npm ci --omit=dev`,
			Explanation: "- **`package-lock.json`** pins exact resolved versions and SHA-512 `integrity` hashes for every transitive dependency, guaranteeing identical builds across developer machines and production.\n" +
				"- **`npm ci`** deletes `node_modules`, installs strictly from `package-lock.json` (failing immediately if `package.json` and `package-lock.json` are out of sync), and never modifies the lockfile—faster and deterministic for CI/Docker builds.",
			Hints: []string{"Focus on deterministic lockfile enforcement and `node_modules` clean wipe."},
		},
		{
			Slug:       "nodejs-circular-dependencies-commonjs-esm",
			Category:   models.CategoryNodeJS,
			Title:      "How Node.js Handles Circular Dependencies (`require` vs `import`)",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"modules", "internals", "bugs"},
			Summary:    "Why CommonJS returns partial `{}` exports on cycles while ESM live bindings succeed (unless accessed in TDZ).",
			Prompt:     "If `a.js` requires `b.js` and `b.js` requires `a.js` in CommonJS, what does `b.js` receive—and how does ESM behave differently?",
			CodeSnippet: `// In CommonJS, if a.js reassigns module.exports = fn AFTER requiring b.js,
// b.js already received the initial empty {} reference!`,
			Explanation: "- **CommonJS**: Immediately caches an empty `exports = {}` object before executing `a.js`. When `b.js` requires `a.js`, it gets the **unfinished partial `exports` object** as it exists at that moment (and misses later `module.exports = ...` reassignments).\n" +
				"- **ESM**: Creates **live bindings** during the linking phase before evaluation, so exported functions (hoisted) work across cycles—though accessing `const`/`let` exports before initialization throws a `ReferenceError` (Temporal Dead Zone).",
			Hints: []string{"Compare unfinished cached `exports` snapshots vs ESM live bindings."},
		},
		{
			Slug:       "nodejs-zero-copy-sendfile-and-compression",
			Category:   models.CategoryNodeJS,
			Title:      "Static File Serving, Compression Middleware & Reverse Proxy Offloading",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"http", "nginx", "performance"},
			Summary:    "Why gzip/Brotli compression and TLS/static caching are often offloaded to Nginx/CDN in front of Node.js.",
			Prompt:     "Why do high-traffic Node.js deployments typically place Nginx, Caddy, or a CDN in front of Node rather than compressing static assets in Express middleware?",
			CodeSnippet: `// Offload TLS termination, static caching, and gzip/brotli to Nginx/CDN
// so Node's Event Loop & libuv thread pool focus purely on dynamic API work.`,
			Explanation: "- Compressing responses in Node (`zlib`) runs on the **4-thread libuv thread pool**, competing directly with `fs` and `crypto` work.\n" +
				"- Reverse proxies (Nginx/Cloudflare/Envoy) use kernel `sendfile()`, pre-compressed static caches, efficient C TLS termination, and request buffering (protecting Node from slow mobile clients).",
			Hints: []string{"Think about libuv threadpool contention for `zlib` and slow-client buffering."},
		},
		{
			Slug:       "nodejs-v8-hidden-classes-inline-caching",
			Category:   models.CategoryNodeJS,
			Title:      "V8 Hidden Classes (Shapes) & Monomorphic Hot Paths",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"v8", "performance", "internals"},
			Summary:    "Why consistent property initialization order and avoiding `delete obj.prop` keep V8 fast.",
			Prompt:     "How do V8 Hidden Classes (Shapes/Maps) speed up property lookups, and why does initializing properties in different orders or using `delete` hurt hot-loop performance?",
			CodeSnippet: `// Good: consistent property shape & order (monomorphic IC)
class Point { constructor(x, y) { this.x = x; this.y = y; } }
// Avoid: delete point.x; (transitions object to slow dictionary mode!)`,
			Explanation: "V8 compiles JS objects dynamically using internal **Hidden Classes (Shapes)** describing fixed byte offsets for each property.\n" +
				"- Consistent constructor property order lets V8's **Inline Caches (ICs)** perform monomorphic O(1) offset reads.\n" +
				"- Adding properties conditionally out-of-order creates polymorphic/megamorphic shapes, and **`delete obj.prop`** forces V8 to degrade the object into a slow hash-table dictionary mode (`obj.prop = undefined` preserves the shape!).",
			Hints: []string{"Mention fixed property offset shapes and `delete` triggering dictionary mode."},
		},
	}
}
