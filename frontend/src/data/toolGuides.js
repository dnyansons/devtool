export const TOOL_GUIDES = {
  json: {
    overview: [
      'JSON (JavaScript Object Notation) is the standard interchange format for REST APIs, configuration manifests, webhook payloads, and log events. When payloads arrive minified on a single line or fail strict parsing due to a missing comma, trailing comma, or unescaped quote, tracking down the exact failure without tooling slows down debugging.',
      'This JSON Formatter & Validator validates syntax against RFC 8259 rules and highlights the exact line and column number of parse errors. You can switch between 2-space, 4-space, or tab indentation, sort object keys alphabetically to make diffs deterministic, minify payloads for compact transport, and inspect deeply nested structures in the interactive Tree Inspector.',
    ],
    useCases: [
      'Debug malformed API request or webhook payloads with exact line and column error locations.',
      'Sort JSON keys alphabetically before comparing two environment configs or API responses in a diff checker.',
      'Inspect deeply nested responses (such as GraphQL, OpenAPI specs, or Kubernetes manifests) using collapsible tree nodes.',
      'Minify formatted JSON payloads to reduce byte size before storing in environment variables or database columns.',
    ],
    privacyNote:
      'Formatting and validation are designed for rapid debugging of sample or non-sensitive payloads. Avoid pasting production API keys, customer PII, or regulated secrets into any online utility.',
    faqs: [
      {
        q: 'Why does valid JavaScript object syntax sometimes fail JSON validation?',
        a: 'JSON (RFC 8259) is stricter than JavaScript object literals: every property name must use double quotes, single-quoted strings are invalid, and trailing commas after the last property or array element are not allowed.',
      },
      {
        q: 'When should I use Sort Keys?',
        a: 'Sorting keys recursively puts object properties in consistent alphabetical order, which eliminates noisy key-order changes when comparing two JSON documents or storing snapshot fixtures.',
      },
      {
        q: 'Does minifying JSON change its data?',
        a: 'No. Minification only strips insignificant whitespace and newlines outside strings while preserving every key, value, type, and array order.',
      },
    ],
    relatedStudySlug: 'go-concurrency-and-sql-patterns',
    relatedComparisonSlug: 'rest-vs-graphql',
    relatedInterviewCategory: 'nodejs',
  },
  base64: {
    overview: [
      'Base64 encoding converts arbitrary binary bytes or UTF-8 text into a safe 64-character ASCII alphabet so data can travel cleanly through text-only protocols such as HTTP headers, JSON payloads, email MIME bodies, and URL query strings.',
      'Because standard Base64 uses +, /, and = padding characters that have special meanings in URLs, modern tokens such as JWTs and OAuth2 PKCE verifiers rely on URL-safe Base64 (- and _ without padding). This codec lets you toggle standard vs. URL-safe alphabets, control = padding, inspect raw hexadecimal bytes, and decode uploaded files.',
    ],
    useCases: [
      'Encode HTTP Basic Authentication credentials or webhook test fixtures into standard Base64.',
      'Decode URL-safe unpadded Base64url segments from JWT headers, OAuth state parameters, or signed tokens.',
      'Inspect the exact UTF-8 byte length and hexadecimal byte layout to catch invisible BOM markers or trailing newlines.',
      'Convert small files or certificates into Base64 strings and verify decoded output quickly.',
    ],
    privacyNote:
      'Base64 is an encoding scheme, not encryption—anyone can decode a Base64 string immediately. Never treat Base64 encoding as a security control or paste live private keys into web tools.',
    faqs: [
      {
        q: 'What is the difference between Standard Base64 and URL-Safe Base64?',
        a: 'Standard Base64 uses "+" and "/" as its 62nd and 63rd characters and "=" for padding. URL-safe Base64 (RFC 4648 Section 5) replaces "+" with "-" and "/" with "_" so values pass safely in URLs and filenames.',
      },
      {
        q: 'Why does Base64 increase payload size by about 33%?',
        a: 'Base64 maps every 3 input bytes (24 bits) into 4 ASCII characters (6 bits per character), adding roughly one-third overhead plus up to 2 padding characters.',
      },
      {
        q: 'Is Base64 safe for hiding passwords or secrets?',
        a: 'No. Base64 is completely reversible without a key. Always use strong encryption or cryptographic hashing (such as bcrypt/Argon2 for passwords) instead.',
      },
    ],
    relatedStudySlug: 'web-application-security-checklist',
    relatedComparisonSlug: 'jwt-vs-session-cookies',
    relatedInterviewCategory: 'go',
  },
  jwt: {
    overview: [
      'JSON Web Tokens (JWTs) are compact, self-contained credentials widely used for stateless API authentication, single sign-on (SSO), and microservice authorization. A signed JWS token consists of three Base64url-encoded parts separated by dots: Header, Payload (claims), and Signature.',
      'This JWT Decoder parses the header and claims JSON, displays standard timestamp claims (iat, nbf, exp) in human-readable form with live expiration status, and optionally verifies HMAC signatures (HS256, HS384, HS512) so developers can confirm whether a token matches a test secret.',
    ],
    useCases: [
      'Inspect user roles, audience (aud), issuer (iss), and custom claims inside development access or ID tokens.',
      'Verify whether an authentication failure is caused by an expired exp timestamp or clock skew.',
      'Test HMAC signing algorithms (HS256, HS384, HS512) against local development secrets.',
      'Detect insecure "alg": "none" headers or mismatched signing algorithms during security audits.',
    ],
    privacyNote:
      'Use development or synthetic secrets when verifying JWT signatures. Never paste production signing keys or active customer session tokens into third-party or public debugging pages.',
    faqs: [
      {
        q: 'Are JWT header and payload claims encrypted?',
        a: 'Standard JWS tokens are signed, not encrypted—anyone holding the token can Base64url-decode the header and payload. Never store sensitive secrets inside JWT claims.',
      },
      {
        q: 'Why must backend APIs always enforce an expected signing algorithm?',
        a: 'Trusting the token header "alg" blindly can expose applications to algorithm confusion attacks (such as switching RS256 to HS256 using a public key). Always validate both the signature and the expected algorithm server-side.',
      },
      {
        q: 'Should access tokens or session cookies be used for browser apps?',
        a: 'HttpOnly, Secure, SameSite cookies protect tokens from XSS theft, whereas short-lived Bearer JWTs work well for API-to-API or mobile clients. Compare tradeoffs in our JWT vs. Sessions guide.',
      },
    ],
    relatedStudySlug: 'web-application-security-checklist',
    relatedComparisonSlug: 'jwt-vs-session-cookies',
    relatedInterviewCategory: 'nodejs',
  },
  sql: {
    overview: [
      'Complex SQL queries involving Common Table Expressions (CTEs), multi-table JOINs, nested subqueries, and window functions quickly become unreadable when logged on a single line in application logs or ORM debug output.',
      'This SQL Formatter standardizes keyword casing, aligns SELECT columns, ON clauses, GROUP BY/HAVING blocks, and CTE boundaries, and lets you switch between readable multi-line formatting and compact single-line output for log inspection or query storage.',
    ],
    useCases: [
      'Format single-line slow query logs from MySQL or application ORMs into readable structured blocks.',
      'Standardize SQL keyword capitalization and indentation before committing migrations or code reviews.',
      'Inspect deeply nested CTEs, CASE expressions, and window partitions clearly.',
      'Minify multi-line queries when embedding into curl tests or single-line config scripts.',
    ],
    privacyNote:
      'SQL formatting inspects query syntax only and does not require live database credentials. Replace proprietary table names or literal customer data with placeholders if sharing snippets.',
    faqs: [
      {
        q: 'Does formatting a SQL query alter its execution plan in MySQL?',
        a: 'No. Whitespace, indentation, and keyword casing do not change the relational algebra or optimizer execution plan—only query structure, predicates, and indexes affect performance.',
      },
      {
        q: 'What SQL dialects work best with this formatter?',
        a: 'It supports standard ANSI SQL as well as MySQL 8+, PostgreSQL, and SQLite constructs including WITH CTEs, OVER() window clauses, JOINs, and UPSERT syntax.',
      },
      {
        q: 'How can I go further to speed up a slow formatted query?',
        a: 'After formatting, paste the query into our AI SQL Optimizer to detect non-sargable predicates, leading wildcards, or missing composite indexes and run EXPLAIN in the MySQL sandbox.',
      },
    ],
    relatedStudySlug: 'mysql-indexing-and-explain-tuning',
    relatedComparisonSlug: 'mysql-vs-postgresql',
    relatedInterviewCategory: 'sql',
  },
  url: {
    overview: [
      'URLs only permit a restricted set of ASCII characters. Spaces, ampersands, non-ASCII Unicode text, and nested redirect URLs inside query parameters must be percent-encoded (UTF-8 octets prefixed with %) so browsers, proxies, and backend routers parse parameters accurately.',
      'This URL Encoder / Decoder handles both full URI encoding and strict component encoding, automatically parses query strings into an editable key-value table, and rebuilds clean URLs without manually counting & and ? separators.',
    ],
    useCases: [
      'Inspect and edit multi-parameter OAuth callbacks, UTM tracking links, and webhook URLs cleanly.',
      'Fix double-encoded query parameters (%2520) or broken spaces (+ vs %20) in API requests.',
      'Safely encode JSON strings or return URLs passed as query parameters.',
      'Reconstruct full URLs interactively after adding, removing, or modifying query parameters.',
    ],
    privacyNote:
      'Strip secret tokens, password reset codes, or signed presigned URL signatures before saving or sharing encoded URLs.',
    faqs: [
      {
        q: 'When should I use Component Encoding vs. Full URL Encoding?',
        a: 'Use Component Encoding (encodeURIComponent behavior) when encoding a single query parameter value that contains &, =, ?, or / characters. Use Full URL Encoding only for complete URLs where protocol and path delimiters should stay intact.',
      },
      {
        q: 'Why do spaces sometimes become "+" instead of "%20"?',
        a: 'Query strings formatted as application/x-www-form-urlencoded represent spaces as "+", whereas standard RFC 3986 URI path and query encoding uses "%20".',
      },
      {
        q: 'What causes double encoding bugs in web apps?',
        a: 'Double encoding happens when an already percent-encoded string (like %20) is passed through an encoder a second time, turning % into %25 (%2520). Decoding once reveals the extra layer.',
      },
    ],
    relatedStudySlug: 'web-application-security-checklist',
    relatedComparisonSlug: 'rest-vs-graphql',
    relatedInterviewCategory: 'php',
  },
  cron: {
    overview: [
      'Five-field cron expressions control scheduled jobs across Linux crontab, Kubernetes CronJobs, GitHub Actions, and cloud schedulers. Because positional fields (minute, hour, day-of-month, month, day-of-week) and step/range operators (*/, -, ,) are easy to misread, a subtle typo can run a billing job every minute instead of once an hour.',
      'This Cron Expression Generator lets you build schedules visually or edit raw expressions, translates every cron string into plain English, and previews the next 10 exact execution timestamps so you can verify cadence before deploying.',
    ],
    useCases: [
      'Verify exact next run timestamps before deploying Kubernetes CronJobs or systemd/crontab schedules.',
      'Translate cryptic legacy cron expressions from production servers into plain English.',
      'Build common intervals such as every 5 minutes, weekday business hours, or monthly invoice runs.',
      'Catch accidental * vs 0 minute bugs that trigger jobs 60 times an hour.',
    ],
    privacyNote:
      'Cron expressions describe timing schedules only and involve no personal or sensitive data.',
    faqs: [
      {
        q: 'What do the 5 fields in a standard cron expression mean?',
        a: 'From left to right: Minute (0–59), Hour (0–23), Day of Month (1–31), Month (1–12), and Day of Week (0–6, where 0 is Sunday).',
      },
      {
        q: 'Why does "0 * * * *" run hourly while "* * * * *" runs every minute?',
        a: 'Leaving the minute field as "*" matches every minute (0 through 59). Setting minute to "0" restricts execution to the top of each hour.',
      },
      {
        q: 'Which timezone do cron schedulers use?',
        a: 'Most cloud schedulers and containers default to UTC unless explicitly configured. Always check server timezone settings when scheduling time-sensitive billing or report jobs.',
      },
    ],
    relatedStudySlug: 'go-concurrency-and-sql-patterns',
    relatedComparisonSlug: 'mutex-vs-channels',
    relatedInterviewCategory: 'go',
  },
  regex: {
    overview: [
      'Regular expressions power input validation, log parsing, route matching, and bulk text refactoring across Go, JavaScript, PHP, and SQL. However, subtle mistakes in greedy quantifiers, character classes, or capture group boundaries are hard to spot without live feedback.',
      'This Regex Tester highlights all matches and numbered capture groups in real time, lets you toggle flags (global, case-insensitive, multiline, dotall), previews find-and-replace substitutions ($1, $2), and provides a compact syntax reference.',
    ],
    useCases: [
      'Test validation patterns for IDs, semantic versions, dates, or log lines against edge-case inputs.',
      'Inspect numbered capture groups before writing extraction code in Go, JS, or PHP.',
      'Preview regex-based find-and-replace transformations before running scripts over source files.',
      'Verify multiline (^/$) and case-insensitive (i) flag behavior on multi-line logs.',
    ],
    privacyNote:
      'Use synthetic or anonymized log lines when testing patterns. Avoid pasting real customer emails, phone numbers, or sensitive production logs.',
    faqs: [
      {
        q: 'What is the difference between greedy (*) and lazy (*?) quantifiers?',
        a: 'Greedy quantifiers like .* match as many characters as possible up to the last match, while lazy quantifiers like .*? stop at the earliest possible match.',
      },
      {
        q: 'Why should untrusted user input never be tested against catastrophic backtracking regexes?',
        a: 'Nested quantifiers like (a+)+ can trigger exponential backtracking (ReDoS) in backtracking engines. Keep patterns anchored and avoid ambiguous nested repetitions; Go RE2 avoids backtracking entirely.',
      },
      {
        q: 'When do ^ and $ match line starts/ends instead of the whole string?',
        a: 'Enable the multiline flag (m) when you want ^ and $ to anchor at every newline boundary rather than only the start and end of the entire input.',
      },
    ],
    relatedStudySlug: 'php8-modern-features-and-pdo',
    relatedComparisonSlug: 'go-vs-php',
    relatedInterviewCategory: 'php',
  },
  diff: {
    overview: [
      'Comparing two versions of a JSON configuration, SQL migration, or source file manually is error-prone—especially when whitespace changes obscure a single changed value or deleted line.',
      'This Text & Code Diff Checker compares original and modified text line-by-line in either Side-by-Side or Unified patch view, reports exact added/removed line counts, supports whitespace-ignoring comparisons, and exports standard unified diffs.',
    ],
    useCases: [
      'Compare staging vs. production configuration files, .env templates, or Nginx/LiteSpeed rules.',
      'Inspect SQL schema or API response differences after a refactoring sprint.',
      'Ignore indentation changes during code review using the whitespace toggle.',
      'Generate a unified patch snippet for documentation or issue reports.',
    ],
    privacyNote:
      'Comparison runs on the provided snippets; remove secrets, credentials, or private tokens from config files before comparing.',
    faqs: [
      {
        q: 'When should I use Side-by-Side vs. Unified view?',
        a: 'Side-by-Side view makes it easy to scan modified lines horizontally across two columns, while Unified view mirrors git diff patches for compact reading and copying.',
      },
      {
        q: 'How does ignoring whitespace help?',
        a: 'When one file was auto-formatted with different indentation or trailing spaces, ignoring whitespace highlights only genuine content changes.',
      },
      {
        q: 'How can I reduce noise when diffing two JSON payloads?',
        a: 'Format both payloads with Sort Keys enabled in our JSON Formatter first, then compare the sorted outputs here.',
      },
    ],
    relatedStudySlug: 'react-hooks-and-rendering-model',
    relatedComparisonSlug: 'rest-vs-graphql',
    relatedInterviewCategory: 'react',
  },
  'json-to-code': {
    overview: [
      'Writing strongly typed data transfer objects (DTOs) by hand for deeply nested REST or webhook JSON payloads wastes time and invites subtle field-name mismatches. In Go, TypeScript, and PHP 8, accurate types turn runtime parsing bugs into compile-time guarantees.',
      'This JSON-to-Code Generator inspects nested objects, arrays, numbers, booleans, and nulls and generates idiomatic Go structs (with json:"..." tags and omitempty options), TypeScript interfaces, or PHP 8.2+ readonly classes ready to paste into your project.',
    ],
    useCases: [
      'Scaffold Go struct definitions from third-party webhook or REST API sample payloads.',
      'Generate TypeScript interfaces for React frontend API responses in seconds.',
      'Create clean PHP 8 readonly DTO classes with typed constructor promotion.',
      'Convert snake_case JSON keys cleanly into idiomatic Go PascalCase fields with accurate JSON tags.',
    ],
    privacyNote:
      'Use representative sample JSON payloads with dummy values rather than real user records when generating types.',
    faqs: [
      {
        q: 'How does the generator decide between int and float64 in Go?',
        a: 'Whole numeric literals map to int64/int while decimal numbers map to float64. If an API field can return decimals later, adjust integer fields to float64 manually.',
      },
      {
        q: 'What happens when a JSON field is null in the sample payload?',
        a: 'A single sample containing null has no runtime type hint, so it maps to any / interface{} / mixed. Replace null with a realistic sample value to generate exact types.',
      },
      {
        q: 'Why include omitempty on Go struct tags?',
        a: 'omitempty skips zero values when marshaling structs back to JSON, though for optional boolean false or numeric 0 values you may prefer pointer fields (*int, *bool) so explicit zeros are preserved.',
      },
    ],
    relatedStudySlug: 'go-concurrency-and-sql-patterns',
    relatedComparisonSlug: 'go-vs-php',
    relatedInterviewCategory: 'go',
  },
  hash: {
    overview: [
      'Cryptographic hashes and keyed-hash message authentication codes (HMAC) verify file integrity, fingerprint payloads, and authenticate webhook deliveries from payment gateways and SaaS APIs.',
      'This Hash & HMAC Generator computes MD5, SHA-1, SHA-256, SHA-384, and SHA-512 digests simultaneously and supports HMAC signature generation and constant-time-style verification against an expected signature.',
    ],
    useCases: [
      'Generate and verify HMAC-SHA256 webhook signatures when integrating payment or shipping APIs.',
      'Compute SHA-256 checksums for release artifacts or configuration strings.',
      'Compare lowercase vs. uppercase hex and Base64 digest encodings expected by different APIs.',
      'Demonstrate why legacy MD5/SHA-1 differ from modern SHA-256/SHA-512 digests.',
    ],
    privacyNote:
      'Never enter live production webhook secrets or real user passwords. Use disposable test secrets when debugging webhook signature verification.',
    faqs: [
      {
        q: 'Should MD5 or SHA-1 still be used for security?',
        a: 'No. Both MD5 and SHA-1 have practical collision attacks. Use SHA-256 or SHA-512 for integrity checks and HMAC-SHA256 for webhook authentication.',
      },
      {
        q: 'Why should passwords NOT be stored with plain SHA-256?',
        a: 'Fast hashes like SHA-256 can be brute-forced at billions of guesses per second on GPUs. Always use salted slow key-derivation functions such as bcrypt or Argon2id for passwords.',
      },
      {
        q: 'What is the difference between a plain hash and an HMAC?',
        a: 'A plain hash checks data integrity against accidental changes, whereas an HMAC combines the message with a shared secret key so attackers cannot forge a valid signature.',
      },
    ],
    relatedStudySlug: 'web-application-security-checklist',
    relatedComparisonSlug: 'jwt-vs-session-cookies',
    relatedInterviewCategory: 'go',
  },
  'uuid-password': {
    overview: [
      'Distributed systems, idempotency keys, database primary keys, and API tokens depend on collision-resistant identifiers generated from a cryptographically secure random source.',
      'This UUID & Password Generator creates bulk batches of RFC 4122 UUID v4 identifiers, time-ordered UUID v7 identifiers (ideal for B-Tree database index locality), prefixed API keys, and customizable high-entropy passwords with instant entropy strength feedback.',
    ],
    useCases: [
      'Generate time-ordered UUID v7 primary keys for relational tables to minimize B-Tree page splitting.',
      'Create unique idempotency keys and correlation IDs for API integration tests.',
      'Generate strong random passwords and development API tokens with configurable character sets.',
      'Export clean batches of identifiers for database seeding and automated test fixtures.',
    ],
    privacyNote:
      'For production root credentials or live API keys, generate secrets offline inside your password manager or secrets vault rather than copying from a browser tool.',
    faqs: [
      {
        q: 'Why choose UUID v7 over UUID v4 for MySQL primary keys?',
        a: 'UUID v4 is completely random, causing random B-Tree index insertions and page fragmentation on large InnoDB tables. UUID v7 embeds a leading millisecond timestamp so new IDs insert sequentially.',
      },
      {
        q: 'How many bits of randomness are in a UUID v4?',
        a: 'A standard UUID v4 contains 122 random bits (with 6 fixed version/variant bits), making collisions astronomically unlikely across billions of generated IDs.',
      },
      {
        q: 'What makes a strong password or API secret?',
        a: 'Length dominates entropy: 16+ random characters (or 32+ bytes for server-side JWT/HMAC secrets) resists offline cracking far better than short complex strings.',
      },
    ],
    relatedStudySlug: 'mysql-indexing-and-explain-tuning',
    relatedComparisonSlug: 'mysql-vs-postgresql',
    relatedInterviewCategory: 'sql',
  },
  'explain-code': {
    overview: [
      'Reading unfamiliar Go, PHP, SQL, or JavaScript functions during code reviews or incident triage requires quickly mapping symbols, control flow, concurrency constructs, and subtle failure modes.',
      'The AI Code Explainer performs built-in Go AST and static pattern analysis out of the box (no API key required) to extract functions, types, complexity signals, line-by-line walkthroughs, and common pitfalls—and optionally supports your own OpenAI-compatible key for deeper narrative explanations.',
    ],
    useCases: [
      'Get an instant structural breakdown and line-by-line walkthrough of unfamiliar Go, PHP, SQL, or JS snippets.',
      'Spot common pitfalls such as missing context timeouts, unclosed SQL rows, loose PHP == comparisons, or SELECT * scans.',
      'Estimate cyclomatic complexity and identify extracted functions, types, and imports quickly.',
      'Use built-in deterministic analysis offline/keyless or bring your own OpenAI-compatible endpoint.',
    ],
    privacyNote:
      'Built-in AST and static analysis runs directly on our backend without forwarding code externally. Optional BYOK credentials are never persisted on disk; avoid pasting proprietary code or production secrets.',
    faqs: [
      {
        q: 'Does the AI Code Explainer work without an external API key?',
        a: 'Yes. By default it uses Dnyansons’ built-in Go AST parser and language-aware static analyzer to produce structured explanations, symbol tables, and pitfall warnings.',
      },
      {
        q: 'Which languages are supported?',
        a: 'Auto-detection and static analysis support Go, PHP, SQL (MySQL/ANSI), and JavaScript/Node.js.',
      },
      {
        q: 'Is my optional API key stored?',
        a: 'No. If you supply an optional API key in the settings drawer, it is used only for that single request and never logged or saved in the database.',
      },
    ],
    relatedStudySlug: 'go-concurrency-and-sql-patterns',
    relatedComparisonSlug: 'go-vs-php',
    relatedInterviewCategory: 'go',
  },
  'sql-generator': {
    overview: [
      'Translating reporting questions—such as top customers by revenue, monthly cohort retention, or unfulfilled order queues—into accurate JOINs, aggregations, and window functions takes careful attention to schema columns and NULL handling.',
      'The AI SQL Generator parses your CREATE TABLE DDL schema and plain-English prompt to generate clean, formatted SQL queries, and lets you execute read-only SELECT queries directly against a live sandboxed MySQL database to verify results immediately.',
    ],
    useCases: [
      'Turn natural-language reporting requests into structured SELECT, JOIN, GROUP BY, and window-function queries.',
      'Provide custom CREATE TABLE DDL so generated queries match your exact table and column names.',
      'Test generated SELECT queries safely in the read-only MySQL sandbox with sample data.',
      'Learn how window functions like DENSE_RANK() and CTEs solve analytical SQL problems.',
    ],
    privacyNote:
      'The sandbox executes only validated read-only SELECT queries against isolated sample tables. Never paste confidential customer data or proprietary production DDL dumps.',
    faqs: [
      {
        q: 'How does the live MySQL sandbox protect the database?',
        a: 'All queries pass through a strict SQL guard that permits read-only SELECT/EXPLAIN statements on sandbox tables with enforced row and execution-time limits.',
      },
      {
        q: 'Can I paste my own CREATE TABLE schema?',
        a: 'Yes. Paste any simplified DDL schema in the schema box and the generator uses those table names, columns, and foreign keys when building the query.',
      },
      {
        q: 'Should I review generated SQL before running it in production?',
        a: 'Always verify WHERE filters, LIMIT clauses, and index usage with EXPLAIN before executing analytical queries against large production tables.',
      },
    ],
    relatedStudySlug: 'mysql-indexing-and-explain-tuning',
    relatedComparisonSlug: 'mysql-vs-postgresql',
    relatedInterviewCategory: 'sql',
  },
  'sql-optimizer': {
    overview: [
      'Many production MySQL slowdowns trace back to a handful of recurring query anti-patterns: wrapping indexed columns in functions (YEAR(created_at) = 2026), leading-wildcard LIKE "%term%" filters, OR predicates across unindexed columns, SELECT * fetching unnecessary blobs, and NOT IN subqueries exposed to NULL traps.',
      'The AI SQL Optimizer analyzes your SQL query against your DDL schema, flags sargability and index-blocking issues, rewrites the query into an index-friendly form, recommends leftmost-prefix composite CREATE INDEX DDL, and lets you run live EXPLAIN plans in MySQL.',
    ],
    useCases: [
      'Rewrite non-sargable date functions into half-open range predicates (>= and <) that use B-Tree indexes.',
      'Replace dangerous NOT IN (subquery) filters with NULL-safe NOT EXISTS or LEFT JOIN ... IS NULL.',
      'Generate composite CREATE INDEX statements ordered by equality predicates, range filters, and ORDER BY columns.',
      'Inspect live MySQL EXPLAIN output (type, key, rows, Extra) to confirm full table scans are eliminated.',
    ],
    privacyNote:
      'EXPLAIN runs against the isolated MySQL sandbox schema. Use anonymized table/column examples rather than sensitive production queries.',
    faqs: [
      {
        q: 'What does "non-sargable" mean in SQL?',
        a: 'SARGable (Search ARGument-able) predicates allow the database engine to seek directly into a B-Tree index. Wrapping a column in a function like DATE(col) or LOWER(col) forces a full index or table scan.',
      },
      {
        q: 'How should columns be ordered in a composite InnoDB index?',
        a: 'Follow the Equality-Sort-Range (ESR) / leftmost-prefix rule: place exact equality (=) columns first, then sorting or range columns so MySQL can satisfy both filtering and ordering in one index pass.',
      },
      {
        q: 'Why can NOT IN return zero rows unexpectedly?',
        a: 'In SQL three-valued logic, if the subquery returns even a single NULL, every comparison with NOT IN evaluates to UNKNOWN rather than TRUE. NOT EXISTS avoids this trap cleanly.',
      },
    ],
    relatedStudySlug: 'mysql-indexing-and-explain-tuning',
    relatedComparisonSlug: 'mysql-vs-postgresql',
    relatedInterviewCategory: 'sql',
  },
};
