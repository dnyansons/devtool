package seo

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

type ssrSection struct {
	Heading    string
	Paragraphs []string
	Bullets    []string
}

type studySectionRow struct {
	Heading     string `json:"heading"`
	Body        string `json:"body"`
	KeyTakeaway string `json:"key_takeaway"`
}

type comparisonRowItem struct {
	Criterion string `json:"criterion"`
	Left      string `json:"left"`
	Right     string `json:"right"`
}

var toolSSRDetails = map[string]ssrSection{
	"json-formatter-validator": {
		Heading: "JSON Formatting, Validation & Tree Inspection Guide",
		Paragraphs: []string{
			"JSON (RFC 8259) powers REST APIs, configuration files, webhook events, and structured logs. Missing commas, trailing commas, unescaped quotes, or single-quoted keys immediately break parsers in Go, Node.js, and PHP.",
			"This utility formats minified JSON with 2-space, 4-space, or tab indentation, reports exact line and column parse errors, sorts object keys alphabetically for deterministic diffs, and offers an interactive tree inspector.",
		},
		Bullets: []string{
			"Validate webhook payloads and API responses with exact line/column diagnostics.",
			"Sort keys recursively before comparing JSON documents in version control or diff tools.",
			"Avoid pasting production API keys, personal identifiers, or regulated secrets.",
		},
	},
	"base64-encoder-decoder": {
		Heading: "Standard & URL-Safe Base64 Encoding Guide",
		Paragraphs: []string{
			"Base64 converts binary bytes or UTF-8 text into printable ASCII characters for HTTP Basic headers, MIME bodies, data URIs, and JWT segments.",
			"Standard Base64 uses +, /, and = padding, whereas URL-safe Base64 (RFC 4648 Section 5) uses - and _ without padding so tokens pass cleanly through query parameters.",
		},
		Bullets: []string{
			"Encode and decode UTF-8 strings or URL-safe Base64url segments interactively.",
			"Inspect exact byte lengths and hexadecimal byte dumps to spot hidden BOM or newline bytes.",
			"Remember that Base64 is reversible encoding, never encryption.",
		},
	},
	"jwt-decoder": {
		Heading: "JSON Web Token (JWT) Inspection & Verification",
		Paragraphs: []string{
			"JSON Web Tokens (JWS) carry three Base64url segments separated by dots: Header, Claims Payload, and Cryptographic Signature. Debugging authentication issues often requires checking issuer, audience, roles, and expiration timestamps.",
			"This tool decodes header and payload JSON, evaluates iat/nbf/exp timestamps, and verifies HS256, HS384, and HS512 signatures against test secrets.",
		},
		Bullets: []string{
			"Never store confidential secrets in JWS claims because headers and payloads are only Base64url-encoded.",
			"Always enforce the expected signing algorithm server-side to block algorithm confusion attacks.",
			"Use disposable development secrets when testing HMAC signature verification.",
		},
	},
	"sql-formatter": {
		Heading: "SQL Formatting & Query Readability Guide",
		Paragraphs: []string{
			"Application slow-query logs and ORM traces frequently print multi-table JOINs, Common Table Expressions (CTEs), and window functions on a single dense line.",
			"Formatting SQL standardizes keyword casing and clause alignment across SELECT, FROM, JOIN, WHERE, GROUP BY, and WITH blocks without changing execution plans.",
		},
		Bullets: []string{
			"Clean up slow-query logs before running EXPLAIN or sharing with teammates.",
			"Pair formatted SQL with our AI SQL Optimizer to detect non-sargable filters and missing indexes.",
		},
	},
	"url-encoder-decoder": {
		Heading: "URL Encoding & Query Parameter Builder",
		Paragraphs: []string{
			"Reserved characters such as &, =, ?, spaces, and non-ASCII text inside URL query strings must be percent-encoded under RFC 3986 so web servers and routers parse values unambiguously.",
			"Parse complex callback URLs into an editable parameter table, decode double-encoded %2520 mistakes, and rebuild clean URLs.",
		},
		Bullets: []string{
			"Use strict component encoding for query parameter values containing &, /, or ?.",
			"Strip signed tokens or OAuth secrets before sharing encoded URLs.",
		},
	},
	"cron-expression-generator": {
		Heading: "5-Field Cron Schedule Reference",
		Paragraphs: []string{
			"Standard 5-field cron expressions specify minute (0-59), hour (0-23), day of month (1-31), month (1-12), and day of week (0-6). Misplacing * in the minute field can accidentally run a task every minute instead of hourly.",
			"Build cron schedules visually, translate expressions into plain English, and preview the next 10 run timestamps.",
		},
		Bullets: []string{
			"Confirm server or container timezone (usually UTC) before scheduling billing or cleanup jobs.",
			"Preview the next 10 runs to validate step (*/) and range (-) operators.",
		},
	},
	"regex-tester": {
		Heading: "Regular Expression Testing & ReDoS Safety",
		Paragraphs: []string{
			"Regular expressions streamline validation, log extraction, and text refactoring across Go, JavaScript, PHP, and SQL. Inspecting live match highlights and capture groups prevents subtle boundary bugs.",
			"Test global, case-insensitive, multiline, and dotall flags alongside substitution previews ($1, $2) with anonymized sample text.",
		},
		Bullets: []string{
			"Prefer lazy quantifiers or anchored character classes to avoid catastrophic backtracking (ReDoS).",
			"Go's standard regexp package uses RE2 linear-time matching, avoiding exponential backtracking.",
		},
	},
	"diff-checker": {
		Heading: "Side-by-Side & Unified Text Diffing",
		Paragraphs: []string{
			"Reviewing changes across configuration manifests, SQL migrations, or JSON API payloads is faster when additions and removals are highlighted line-by-line.",
			"Compare snippets in split or unified patch mode with optional whitespace ignoring, and remove credentials before pasting config files.",
		},
		Bullets: []string{
			"Sort JSON keys first to eliminate noisy key-reordering differences.",
			"Export standard unified patches for documentation and peer code reviews.",
		},
	},
	"json-to-code": {
		Heading: "Generating Typed Go, TypeScript & PHP 8 DTOs",
		Paragraphs: []string{
			"Mapping nested webhook or REST JSON payloads into strongly typed structs and interfaces catches field typos at compile time rather than in production.",
			"Generate idiomatic Go structs with json tags, TypeScript interfaces, and PHP 8.2+ readonly DTO classes from representative sample payloads.",
		},
		Bullets: []string{
			"Use non-null sample values so numeric, boolean, and nested object types are inferred accurately.",
			"Review pointer fields (*int, *bool) in Go when distinguishing omitted fields from zero values.",
		},
	},
	"hash-hmac-generator": {
		Heading: "Cryptographic Hashing & HMAC Webhook Verification",
		Paragraphs: []string{
			"Cryptographic digests verify payload integrity, while keyed HMAC-SHA256 signatures authenticate payment and SaaS webhooks using a shared secret.",
			"Compute MD5, SHA-1, SHA-256, SHA-384, and SHA-512 digests and test HMAC signature verification using disposable test secrets.",
		},
		Bullets: []string{
			"Prefer SHA-256 or SHA-512 over deprecated MD5 and SHA-1 algorithms.",
			"Never hash passwords with fast SHA digests; use bcrypt or Argon2id instead.",
		},
	},
	"uuid-password-generator": {
		Heading: "UUID v4, Time-Ordered UUID v7 & Entropy Guide",
		Paragraphs: []string{
			"Random UUID v4 identifiers are great for stateless correlation tokens, while time-ordered UUID v7 identifiers embed a millisecond timestamp so InnoDB B-Tree indexes append sequentially without page fragmentation.",
			"Generate bulk UUID batches, prefixed API keys, and strong random passwords cleanly.",
		},
		Bullets: []string{
			"Prefer UUID v7 over UUID v4 when using UUID primary keys in MySQL InnoDB tables.",
			"Generate production root secrets inside an offline vault or password manager.",
		},
	},
	"explain-code": {
		Heading: "Static AST Code Analysis & Walkthroughs",
		Paragraphs: []string{
			"Understanding unfamiliar Go, PHP, SQL, or JavaScript modules during reviews starts by mapping declared functions, control flow, complexity, and common language pitfalls.",
			"Dnyansons AI Code Explainer runs built-in Go AST and static pattern inspection locally without requiring an external API key.",
		},
		Bullets: []string{
			"Detects common pitfalls including missing context timeouts, unclosed SQL rows, and loose == checks.",
			"Optional user-provided API keys are never persisted on disk or logged.",
		},
	},
	"sql-generator": {
		Heading: "Schema-Aware Natural Language SQL Builder",
		Paragraphs: []string{
			"Converting business reporting prompts into multi-table JOINs, CTEs, and window aggregations is easier when grounded in your exact CREATE TABLE DDL.",
			"Generate SQL queries from plain English and execute read-only SELECT statements safely in our isolated MySQL sandbox.",
		},
		Bullets: []string{
			"SQL guard permits only read-only SELECT and EXPLAIN queries with bounded execution limits.",
			"Always review WHERE filters and LIMIT clauses before running queries on production data.",
		},
	},
	"sql-optimizer": {
		Heading: "MySQL Query Rewriting & Composite Index Advisor",
		Paragraphs: []string{
			"Slow MySQL queries often result from non-sargable functions on indexed columns (such as YEAR(created_at)), leading wildcard LIKE patterns, SELECT *, or NULL-unsafe NOT IN subqueries.",
			"Analyze queries against your DDL schema, rewrite anti-patterns into index-friendly predicates, generate leftmost-prefix CREATE INDEX DDL, and run live EXPLAIN plans.",
		},
		Bullets: []string{
			"Order composite InnoDB indexes by equality columns first, followed by sort and range columns.",
			"Replace NOT IN (SELECT ...) with NOT EXISTS to avoid SQL three-valued NULL traps.",
		},
	},
}

func (h *Handler) buildSSRFallback(reqPath string, meta metaInfo, found bool) string {
	clean := strings.Trim(reqPath, "/")
	parts := []string{}
	if clean != "" {
		parts = strings.Split(clean, "/")
	}

	var body strings.Builder
	writeSection := func(sec ssrSection) {
		if sec.Heading != "" {
			fmt.Fprintf(&body, `<section style="margin-top:20px"><h2>%s</h2>`, html.EscapeString(sec.Heading))
		} else {
			body.WriteString(`<section style="margin-top:20px">`)
		}
		for _, p := range sec.Paragraphs {
			fmt.Fprintf(&body, `<p>%s</p>`, html.EscapeString(p))
		}
		if len(sec.Bullets) > 0 {
			body.WriteString(`<ul>`)
			for _, b := range sec.Bullets {
				fmt.Fprintf(&body, `<li>%s</li>`, html.EscapeString(b))
			}
			body.WriteString(`</ul>`)
		}
		body.WriteString(`</section>`)
	}

	// Render primary heading and lead description
	fmt.Fprintf(&body, `<h1>%s</h1><p>%s</p>`, html.EscapeString(meta.Title), html.EscapeString(meta.Description))

	switch {
	case !found:
		writeSection(ssrSection{
			Heading: "Page Not Found",
			Paragraphs: []string{
				"The requested URL could not be found on Dnyansons. Use the navigation links below to return to the homepage, browse free developer tools, or read our engineering study guides.",
			},
		})
	case clean == "":
		writeSection(ssrSection{
			Heading: "Custom Web Applications, SaaS Products & Backend Engineering",
			Paragraphs: []string{
				"Dnyansons is a software and web engineering studio with over 15 years of production delivery experience across E-Commerce, Multimedia & OTT streaming, Healthcare, FinTech ledgers, Logistics, and EdTech platforms. We build fast, maintainable applications in React, Go, PHP 8, Node.js, and MySQL with complete source code ownership.",
				"Alongside custom software delivery, we build KReport (our client desk, KYC data entry, editable billing, A4 PDF receipt, and revenue reporting app) and DnyansonsDesk (our multi-tenant salon SaaS), plus free daily developer tools, AST code/SQL analyzers, study guides, and interview practice.",
			},
			Bullets: []string{
				"KReport (Client Desk & Billing): Keyboard-first data entry (Ctrl+Enter), Aadhaar/PAN KYC, editable billing, UPI QR, A4 PDF receipts, CSV reports & shareable feedback URLs.",
				"DnyansonsDesk (Salon Desk): Multi-tenant salon workspaces, appointment booking, GST/UPI billing & staff commissions.",
				"Custom Web & Application Software: React SPAs, multi-tenant B2B portals, and high-concurrency Go/Node/PHP APIs.",
				"Free Developer Studio & Prep: 11 utilities, 3 AI Code/SQL assistants, study guides, comparisons & 200+ interview questions.",
			},
		})
	case clean == "about":
		writeSection(ssrSection{
			Heading: "Engineering-First Software & Web Studio",
			Paragraphs: []string{
				"Dnyansons designs and ships production software backed by clean architecture, parameterized database access, strict security headers, and automated test coverage. Every utility, AST analyzer, and SQL sandbox hosted on dnyansons.com is built and maintained in-house by our engineering team.",
				"Our core stack pairs React JS interfaces with Go, PHP 8.2+, and Node.js backend services backed by well-indexed MySQL / InnoDB databases.",
			},
			Bullets: []string{
				"Clean, maintainable codebases with zero unnecessary abstraction and 100% client source ownership.",
				"Security by default: parameterized SQL, rate limiting, strict CSP headers, and input validation.",
				"Direct communication with our engineering team at support@dnyansons.com or +91 8459504084 / 7020153445.",
			},
		})
	case clean == "services" || clean == "case-studies" || clean == "audit":
		writeSection(ssrSection{
			Heading: "Software Engineering Services, Domain Case Studies & Readiness Audit",
			Paragraphs: []string{
				"We partner with businesses for 2–4 week MVP launch sprints, 1–3 month full-product builds, legacy PHP/Node/Go modernization, and MySQL indexing and security hardening audits.",
				"Explore production architecture case studies across E-Commerce marketplaces, adaptive video streaming pipelines, clinical healthcare portals, double-entry FinTech ledgers, logistics dispatch centers, and EdTech assessment platforms.",
			},
			Bullets: []string{
				"MVP Launch Sprint (2–4 Weeks): Core React UI, REST API, MySQL schema, authentication, and deployment.",
				"Full Product Engineering (1–3 Months): Multi-role portals, automated QA, reporting, and integrations.",
				"60-Second Readiness Audit: Benchmark Security, MySQL Scalability, Reliability, and SEO best practices.",
			},
		})
	case clean == "contact":
		writeSection(ssrSection{
			Heading: "Contact Dnyansons Software & Web Engineering",
			Paragraphs: []string{
				"Share your web application, backend API, or database optimization requirements with the Dnyansons Team. Inquiries submitted through our project form are validated by our Go API and stored safely in MySQL for engineering scoping.",
				"Direct contact: Email support@dnyansons.com or call +91 8459504084 / 7020153445 (WhatsApp: +91 8459504084).",
			},
			Bullets: []string{
				"100% source code ownership on custom software deliverables.",
				"Transparent stack guidance across React, Go, PHP 8, Node.js, and MySQL.",
			},
		})
	case clean == "privacy-policy":
		writeSection(ssrSection{
			Heading: "1. Developer Tools & Browser-First Data Handling",
			Paragraphs: []string{
				"Dnyansons developer utilities (JSON Formatter, Base64 Codec, JWT Decoder, SQL Formatter, Diff Checker, Hash & HMAC, UUID Generator, and JSON-to-Code) process sample inputs statelessly. Do not paste production secrets, customer PII, or regulated data into public online utilities. Saved presets and interview bookmarks are tied only to a random anonymous browser session key.",
			},
		})
		writeSection(ssrSection{
			Heading: "2. Project Inquiries, Cookies & Google AdSense Advertising",
			Paragraphs: []string{
				"Contact form submissions collect only the name, email, company, and project message you submit to respond to your inquiry. We never sell or rent inquiry contact details.",
				"We participate in Google AdSense (declared in /ads.txt). Third-party vendors, including Google, use cookies to serve ads based on a user's prior visits to dnyansons.com or other websites. Google's use of advertising cookies enables it and its partners to serve ads to users based on their visit to Dnyansons and/or other sites on the Internet.",
				"Users may opt out of personalized advertising by visiting Google Ads Settings (https://adssettings.google.com/) or www.aboutads.info/choices/. For data requests, contact support@dnyansons.com.",
			},
		})
	case clean == "terms":
		writeSection(ssrSection{
			Heading: "Terms of Use, Original Content & Software Services",
			Paragraphs: []string{
				"All developer tools, study guides, technology comparisons, and interview questions on Dnyansons are original technical materials authored by our engineering team and provided as-is for developer productivity and education. Always review generated code or SQL queries before running them in production.",
				"Automated scraping, rate-limit circumvention, or abusive payloads against our live code sandbox or API endpoints are prohibited. Custom software engagements are governed by a signed Statement of Work with full client ownership of bespoke deliverables.",
			},
		})
	case parts[0] == "tools" || parts[0] == "ai-tools":
		if len(parts) == 2 {
			slugKey := parts[1]
			if mapped, ok := toolIDToSlug[slugKey]; ok {
				slugKey = mapped
			}
			if sec, ok := toolSSRDetails[slugKey]; ok {
				writeSection(sec)
			}
		} else {
			writeSection(ssrSection{
				Heading: "Free Developer Tools & AI Code/SQL Utilities",
				Paragraphs: []string{
					"Dnyansons provides 11 essential browser-first developer utilities alongside 3 AI-assisted Code and MySQL tools powered by Go AST parsing and a read-only MySQL sandbox.",
				},
				Bullets: []string{
					"JSON Formatter & Validator, Base64 Codec, JWT Decoder, SQL Formatter, URL Builder, Cron Generator, Regex Tester.",
					"Text & Code Diff Checker, JSON-to-Go/TS/PHP Converter, Hash & HMAC Generator, UUID v4/v7 & Password Generator.",
					"AI Code Explainer, AI SQL Generator, and AI SQL Optimizer with composite CREATE INDEX recommendations.",
				},
			})
		}
	case parts[0] == "study":
		if len(parts) == 2 && h.db != nil {
			h.appendStudySSR(&body, parts[1])
		} else {
			writeSection(ssrSection{
				Heading: "Structured Engineering Study Guides & Cheatsheets",
				Paragraphs: []string{
					"Explore deep-dive technical guides covering Go concurrency and database/sql, MySQL InnoDB composite indexing and EXPLAIN tuning, React Hooks and Fiber reconciliation, PHP 8.2+ PDO security, Node.js event loop and streams, and Web Application Security checklists.",
				},
			})
		}
	case parts[0] == "comparisons":
		if len(parts) == 2 && h.db != nil {
			h.appendComparisonSSR(&body, parts[1])
		} else {
			writeSection(ssrSection{
				Heading: "Engineering Technology & Architecture Comparisons",
				Paragraphs: []string{
					"Side-by-side technical comparisons evaluating Go vs. PHP 8, MySQL vs. PostgreSQL, REST vs. GraphQL, JWT vs. Session Cookies, and Mutexes vs. Channels with code examples and concrete selection criteria.",
				},
			})
		}
	case parts[0] == "interview" || parts[0] == "questions":
		qSlug := ""
		if parts[0] == "interview" && len(parts) == 3 {
			qSlug = parts[2]
		} else if parts[0] == "questions" && len(parts) == 2 {
			qSlug = parts[1]
		}
		if qSlug != "" && h.db != nil {
			h.appendQuestionSSR(&body, qSlug)
		} else {
			writeSection(ssrSection{
				Heading: "Programming Interview Questions & Interactive Code Sandbox",
				Paragraphs: []string{
					"Practice curated Go, PHP 8, SQL/MySQL, React JS, and Node.js interview questions alongside live coding challenges, output prediction exercises, and sandboxed MySQL queries.",
				},
			})
		}
	case clean == "chatbot" || clean == "chat":
		writeSection(ssrSection{
			Heading: "Dnyansons Interactive Scoping Assistant",
			Paragraphs: []string{
				"Get instant answers about Dnyansons custom software services, technology stack recommendations, project timelines, and quick navigation to our developer tools and study material.",
			},
		})
	case clean == "admin":
		writeSection(ssrSection{
			Heading: "Restricted Operations Console",
			Paragraphs: []string{
				"This administrative endpoint requires authentication and is excluded from public indexing and advertising.",
			},
		})
	default:
		writeSection(ssrSection{
			Heading: "Dnyansons Software & Developer Platform",
			Paragraphs: []string{
				"Browse custom software services, free developer utilities, AI Code/SQL assistants, study guides, technology comparisons, and interview practice resources.",
			},
		})
	}

	return fmt.Sprintf(
		`<div style="max-width:980px;margin:0 auto;padding:24px 20px;font-family:Inter,system-ui,sans-serif;line-height:1.65;color:#0f172a">`+
			`<header style="border-bottom:1px solid #e2e8f0;padding-bottom:14px;margin-bottom:20px">`+
			`<a href="/" style="font-weight:800;font-size:18px;color:#0f172a;text-decoration:none">Dnyansons</a>`+
			`<nav aria-label="Primary links" style="margin-top:8px;display:flex;flex-wrap:wrap;gap:14px;font-size:14px">`+
			`<a href="/">Home</a>`+
			`<a href="/about">About Us</a>`+
			`<a href="/services">Services</a>`+
			`<a href="/case-studies">Case Studies</a>`+
			`<a href="/tools">Developer Tools</a>`+
			`<a href="/ai-tools">AI Tools</a>`+
			`<a href="/study">Study Material</a>`+
			`<a href="/comparisons">Tech Comparisons</a>`+
			`<a href="/interview/go-interview-questions">Interview Prep</a>`+
			`<a href="/contact">Contact</a>`+
			`</nav></header>`+
			`<main aria-label="Main content"><article>%s</article></main>`+
			`<footer style="margin-top:32px;padding-top:16px;border-top:1px solid #e2e8f0;font-size:13px;color:#475569">`+
			`<p style="margin:0 0 8px 0">Dnyansons Software &amp; Web Engineering · Email: <a href="mailto:support@dnyansons.com">support@dnyansons.com</a> · Phone: <a href="tel:+918459504084">+91 8459504084</a> / <a href="tel:+917020153445">7020153445</a></p>`+
			`<nav aria-label="Footer links" style="display:flex;flex-wrap:wrap;gap:14px">`+
			`<a href="/about">About Us</a>`+
			`<a href="/contact">Contact</a>`+
			`<a href="/privacy-policy">Privacy Policy</a>`+
			`<a href="/terms">Terms of Service</a>`+
			`<a href="/sitemap">Sitemap</a>`+
			`<a href="/ads.txt">ads.txt</a>`+
			`</nav></footer></div>`,
		body.String(),
	)
}

func (h *Handler) appendStudySSR(b *strings.Builder, slug string) {
	var title, stack, level, summary, sectionsRaw, cheatRaw string
	err := h.db.QueryRow(
		`SELECT title, stack, level, summary, sections_json, cheatsheet_json FROM study_guides WHERE slug = ?`,
		slug,
	).Scan(&title, &stack, &level, &summary, &sectionsRaw, &cheatRaw)
	if err != nil {
		return
	}
	fmt.Fprintf(b, `<p><strong>Stack:</strong> %s · <strong>Level:</strong> %s</p>`, html.EscapeString(stack), html.EscapeString(level))
	fmt.Fprintf(b, `<p>%s</p>`, html.EscapeString(summary))
	var sections []studySectionRow
	if json.Unmarshal([]byte(sectionsRaw), &sections) == nil {
		for _, sec := range sections {
			fmt.Fprintf(b, `<section style="margin-top:16px"><h2>%s</h2><p>%s</p>`, html.EscapeString(sec.Heading), html.EscapeString(sec.Body))
			if sec.KeyTakeaway != "" {
				fmt.Fprintf(b, `<p><strong>Key Takeaway:</strong> %s</p>`, html.EscapeString(sec.KeyTakeaway))
			}
			b.WriteString(`</section>`)
		}
	}
	var cheat []string
	if json.Unmarshal([]byte(cheatRaw), &cheat) == nil && len(cheat) > 0 {
		b.WriteString(`<section style="margin-top:16px"><h2>Cheatsheet</h2><ul>`)
		for _, item := range cheat {
			fmt.Fprintf(b, `<li>%s</li>`, html.EscapeString(item))
		}
		b.WriteString(`</ul></section>`)
	}
}

func (h *Handler) appendComparisonSSR(b *strings.Builder, slug string) {
	var leftName, rightName, summary, verdict, rowsRaw string
	err := h.db.QueryRow(
		`SELECT left_name, right_name, summary, verdict, rows_json FROM tech_comparisons WHERE slug = ?`,
		slug,
	).Scan(&leftName, &rightName, &summary, &verdict, &rowsRaw)
	if err != nil {
		return
	}
	fmt.Fprintf(b, `<p>%s</p><p><strong>Architecture Verdict:</strong> %s</p>`, html.EscapeString(summary), html.EscapeString(verdict))
	var rows []comparisonRowItem
	if json.Unmarshal([]byte(rowsRaw), &rows) == nil && len(rows) > 0 {
		b.WriteString(`<section style="margin-top:16px"><h2>Comparison Summary</h2><ul>`)
		for _, r := range rows {
			fmt.Fprintf(b, `<li><strong>%s:</strong> %s (%s) vs %s (%s)</li>`,
				html.EscapeString(r.Criterion), html.EscapeString(leftName), html.EscapeString(r.Left),
				html.EscapeString(rightName), html.EscapeString(r.Right))
		}
		b.WriteString(`</ul></section>`)
	}
}

func (h *Handler) appendQuestionSSR(b *strings.Builder, slug string) {
	var difficulty, language, summary, prompt, explanation string
	err := h.db.QueryRow(
		`SELECT difficulty, language, summary, prompt, explanation FROM interview_questions WHERE slug = ?`,
		slug,
	).Scan(&difficulty, &language, &summary, &prompt, &explanation)
	if err != nil {
		return
	}
	fmt.Fprintf(b, `<p><strong>Language:</strong> %s · <strong>Difficulty:</strong> %s</p>`, html.EscapeString(language), html.EscapeString(difficulty))
	if summary != "" {
		fmt.Fprintf(b, `<p>%s</p>`, html.EscapeString(summary))
	}
	if prompt != "" {
		fmt.Fprintf(b, `<section style="margin-top:14px"><h2>Problem &amp; Concept</h2><p>%s</p></section>`, html.EscapeString(prompt))
	}
	if explanation != "" {
		fmt.Fprintf(b, `<section style="margin-top:14px"><h2>Detailed Engineering Explanation</h2><p>%s</p></section>`, html.EscapeString(explanation))
	}
}
