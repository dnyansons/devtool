package seo

import (
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type metaInfo struct {
	Title       string
	Description string
	Canonical   string
}

var toolMeta = map[string]metaInfo{
	"json-formatter-validator": {
		Title:       "Free JSON Formatter & Validator Online — Beautify, Minify & Tree View | Dnyansons",
		Description: "Format, validate, minify, sort keys, and inspect JSON trees online with exact line and column syntax error diagnostics.",
		Canonical:   "/tools/json-formatter-validator",
	},
	"base64-encoder-decoder": {
		Title:       "Free Base64 Encoder & Decoder Online (UTF-8 & URL-Safe) | Dnyansons",
		Description: "Encode and decode Base64 strings, URL-safe Base64 tokens, and files with instant hexadecimal byte inspection.",
		Canonical:   "/tools/base64-encoder-decoder",
	},
	"jwt-decoder": {
		Title:       "Free JWT Decoder & Signature Verifier Online (HS256/HS384/HS512) | Dnyansons",
		Description: "Decode JSON Web Tokens (JWT), inspect header and payload claims, check expiration timestamps, and verify HMAC signatures.",
		Canonical:   "/tools/jwt-decoder",
	},
	"sql-formatter": {
		Title:       "Free SQL Formatter & Beautifier Online (MySQL & Standard SQL) | Dnyansons",
		Description: "Format and beautify SQL queries, CTEs, JOINs, and window functions with customizable indentation and keyword casing.",
		Canonical:   "/tools/sql-formatter",
	},
	"url-encoder-decoder": {
		Title:       "Free URL Encoder / Decoder & Query Parameter Builder Online | Dnyansons",
		Description: "Encode or decode URLs and URI components, parse query parameters, and rebuild URLs interactively.",
		Canonical:   "/tools/url-encoder-decoder",
	},
	"cron-expression-generator": {
		Title:       "Free Cron Expression Generator & Next Run Schedule Tester | Dnyansons",
		Description: "Build 5-field cron schedules visually, translate cron expressions to plain English, and preview the next 10 execution times.",
		Canonical:   "/tools/cron-expression-generator",
	},
	"regex-tester": {
		Title:       "Free Regex Tester & Capture Group Debugger Online | Dnyansons",
		Description: "Test regular expressions with live match highlighting, capture group inspection, flags, and find-and-replace previews.",
		Canonical:   "/tools/regex-tester",
	},
	"diff-checker": {
		Title:       "Free Text & Code Diff Checker Online — Side-by-Side & Unified | Dnyansons",
		Description: "Compare code, JSON configs, and SQL queries online with line-by-line additions, removals, split view, and patch export.",
		Canonical:   "/tools/diff-checker",
	},
	"json-to-code": {
		Title:       "Free JSON to Go Struct, TypeScript Interface & PHP 8 Class Generator | Dnyansons",
		Description: "Instant JSON converter generating typed Go structs with json tags, TypeScript interfaces, and PHP 8 readonly classes.",
		Canonical:   "/tools/json-to-code",
	},
	"hash-hmac-generator": {
		Title:       "Free Hash & HMAC Generator Online (MD5, SHA-256, SHA-512) | Dnyansons",
		Description: "Compute MD5, SHA-1, SHA-256, SHA-384, and SHA-512 cryptographic hashes and HMAC signatures locally in your browser.",
		Canonical:   "/tools/hash-hmac-generator",
	},
	"uuid-password-generator": {
		Title:       "Free UUID v4 / v7 & Strong Password / API Key Generator | Dnyansons",
		Description: "Generate bulk cryptographic UUID v4 and time-ordered UUID v7 identifiers, API tokens, and high-entropy passwords.",
		Canonical:   "/tools/uuid-password-generator",
	},
}

var categorySlugMap = map[string]string{
	"go":                 "go-interview-questions",
	"php":                "php-interview-questions",
	"sql":                "sql-interview-questions",
	"react":              "react-interview-questions",
	"nodejs":             "nodejs-interview-questions",
	"coding_challenge":   "coding-challenges",
	"output_prediction":  "output-prediction-questions",
	"practical_exercise": "practical-programming-exercises",
}

var categoryMeta = map[string]metaInfo{
	"go-interview-questions": {
		Title:       "Go (Golang) Interview Questions & Answers — Concurrency, Maps, Interfaces | Dnyansons",
		Description: "Master Go interview questions covering goroutines, channels, typed-nil interfaces, context cancellation, and map internals.",
		Canonical:   "/interview/go-interview-questions",
	},
	"php-interview-questions": {
		Title:       "PHP 8 Interview Questions & Answers — LSB, PDO Security, Fibers & Enums | Dnyansons",
		Description: "Prepare for PHP backend interviews with in-depth questions on Late Static Binding, PDO prepared statements, closures, and PHP 8 features.",
		Canonical:   "/interview/php-interview-questions",
	},
	"sql-interview-questions": {
		Title:       "SQL & MySQL Interview Questions — Window Functions, Indexes, ACID | Dnyansons",
		Description: "Practice SQL and MySQL interview questions on window functions, B-Tree composite indexes, three-valued NULL logic, and isolation levels.",
		Canonical:   "/interview/sql-interview-questions",
	},
	"react-interview-questions": {
		Title:       "React JS Interview Questions & Answers — Hooks, Fiber, Memoization, RSC | Dnyansons",
		Description: "Master React JS interviews with questions covering Hooks, reconciliation, closures, state batching, Concurrent rendering, and performance.",
		Canonical:   "/interview/react-interview-questions",
	},
	"nodejs-interview-questions": {
		Title:       "Node.js Interview Questions & Answers — Event Loop, Streams, Cluster, Security | Dnyansons",
		Description: "Prepare for Node.js backend interviews covering libuv Event Loop phases, Streams & Backpressure, Worker Threads, memory leaks, and async patterns.",
		Canonical:   "/interview/nodejs-interview-questions",
	},
	"coding-challenges": {
		Title:       "Go, PHP & Node.js Coding Challenges with Live Test Execution | Dnyansons",
		Description: "Solve interactive Go, PHP, and JavaScript/Node.js coding challenges with live execution and automated test verification.",
		Canonical:   "/interview/coding-challenges",
	},
	"output-prediction-questions": {
		Title:       "Go, PHP, SQL, React & Node.js Output Prediction Questions | Dnyansons",
		Description: "Test your language mastery by predicting outputs for tricky Go, PHP, SQL, React, and Node.js snippets with step-by-step traces.",
		Canonical:   "/interview/output-prediction-questions",
	},
	"practical-programming-exercises": {
		Title:       "Practical Go, PHP, Node.js & Live MySQL Programming Exercises | Dnyansons",
		Description: "Build real-world Go concurrency utilities, PHP security verifiers, Node.js async tools, and MySQL queries against a live sandbox.",
		Canonical:   "/interview/practical-programming-exercises",
	},
}

var toolIDToSlug = map[string]string{
	"json":          "json-formatter-validator",
	"base64":        "base64-encoder-decoder",
	"jwt":           "jwt-decoder",
	"sql":           "sql-formatter",
	"url":           "url-encoder-decoder",
	"cron":          "cron-expression-generator",
	"regex":         "regex-tester",
	"diff":          "diff-checker",
	"json-to-code":  "json-to-code",
	"hash":          "hash-hmac-generator",
	"uuid-password": "uuid-password-generator",
}

var validGAMeasurementID = regexp.MustCompile(`^G-[A-Z0-9]{4,20}$`)

// Handler serves robots.txt, dynamic MySQL-backed sitemap.xml, and SEO-enriched SPA HTML.
type Handler struct {
	db              *sql.DB
	canonicalOrigin string
	gaMeasurementID string
}

// NewHandler creates an SEO handler backed by MySQL.
func NewHandler(db *sql.DB, canonicalOrigin string, gaMeasurementID ...string) *Handler {
	gaID := ""
	if len(gaMeasurementID) > 0 {
		cand := strings.ToUpper(strings.TrimSpace(gaMeasurementID[0]))
		if validGAMeasurementID.MatchString(cand) {
			gaID = cand
		}
	}
	return &Handler{
		db:              db,
		canonicalOrigin: strings.TrimRight(strings.TrimSpace(canonicalOrigin), "/"),
		gaMeasurementID: gaID,
	}
}

// RegisterRoutes mounts /robots.txt, /sitemap.xml, and /ads.txt.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /robots.txt", h.handleRobots)
	mux.HandleFunc("GET /sitemap.xml", h.handleSitemap)
	mux.HandleFunc("GET /ads.txt", h.handleAdsTxt)
}

func sanitizeHostHeader(raw string) string {
	h := strings.TrimSpace(strings.Split(raw, ",")[0])
	if h == "" || strings.ContainsAny(h, " \t\r\n/@?#\\") {
		return ""
	}
	return h
}

func (h *Handler) requestOrigin(r *http.Request) string {
	if h.canonicalOrigin != "" {
		return h.canonicalOrigin
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := sanitizeHostHeader(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = sanitizeHostHeader(r.Host)
	}
	if host == "" {
		host = "localhost:8080"
	}
	return scheme + "://" + host
}

func (h *Handler) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = fmt.Fprintf(
		w,
		"User-agent: Mediapartners-Google\nAllow: /\n\nUser-agent: *\nAllow: /\nDisallow: /api/\n\nSitemap: %s/sitemap.xml\n",
		h.requestOrigin(r),
	)
}

func (h *Handler) handleAdsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = fmt.Fprintln(w, "google.com, pub-6134201403224343, DIRECT, f08c47fec0942fa0")
}

type xmlURLSet struct {
	XMLName xml.Name `xml:"urlset"`
	Xmlns   string   `xml:"xmlns,attr"`
	URLs    []xmlURL `xml:"url"`
}

type xmlURL struct {
	Loc        string `xml:"loc"`
	LastMod    string `xml:"lastmod,omitempty"`
	ChangeFreq string `xml:"changefreq,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

func (h *Handler) handleSitemap(w http.ResponseWriter, r *http.Request) {
	origin := h.requestOrigin(r)
	today := time.Now().UTC().Format("2006-01-02")

	urls := []xmlURL{
		{Loc: origin + "/", LastMod: today, ChangeFreq: "weekly", Priority: "1.0"},
		{Loc: origin + "/about", LastMod: today, ChangeFreq: "monthly", Priority: "0.9"},
		{Loc: origin + "/services", LastMod: today, ChangeFreq: "weekly", Priority: "0.9"},
		{Loc: origin + "/case-studies", LastMod: today, ChangeFreq: "weekly", Priority: "0.9"},
		{Loc: origin + "/audit", LastMod: today, ChangeFreq: "weekly", Priority: "0.9"},
		{Loc: origin + "/contact", LastMod: today, ChangeFreq: "monthly", Priority: "0.9"},
		{Loc: origin + "/chatbot", LastMod: today, ChangeFreq: "monthly", Priority: "0.8"},
		{Loc: origin + "/tools", LastMod: today, ChangeFreq: "weekly", Priority: "0.9"},
		{Loc: origin + "/study", LastMod: today, ChangeFreq: "weekly", Priority: "0.9"},
		{Loc: origin + "/ai-tools", LastMod: today, ChangeFreq: "weekly", Priority: "0.9"},
		{Loc: origin + "/ai-tools/explain-code", LastMod: today, ChangeFreq: "monthly", Priority: "0.9"},
		{Loc: origin + "/ai-tools/sql-generator", LastMod: today, ChangeFreq: "monthly", Priority: "0.9"},
		{Loc: origin + "/ai-tools/sql-optimizer", LastMod: today, ChangeFreq: "monthly", Priority: "0.9"},
		{Loc: origin + "/comparisons", LastMod: today, ChangeFreq: "weekly", Priority: "0.9"},
		{Loc: origin + "/privacy-policy", LastMod: today, ChangeFreq: "monthly", Priority: "0.5"},
		{Loc: origin + "/terms", LastMod: today, ChangeFreq: "monthly", Priority: "0.5"},
		{Loc: origin + "/sitemap", LastMod: today, ChangeFreq: "weekly", Priority: "0.5"},
	}

	for slug := range toolMeta {
		urls = append(urls, xmlURL{
			Loc:        origin + "/tools/" + slug,
			LastMod:    today,
			ChangeFreq: "monthly",
			Priority:   "0.9",
		})
	}

	for slug := range categoryMeta {
		urls = append(urls, xmlURL{
			Loc:        origin + "/interview/" + slug,
			LastMod:    today,
			ChangeFreq: "weekly",
			Priority:   "0.8",
		})
	}

	if h.db != nil {
		rows, err := h.db.Query(`SELECT slug, category, created_at FROM interview_questions ORDER BY id ASC`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var qSlug, cat string
				var created time.Time
				if err := rows.Scan(&qSlug, &cat, &created); err == nil {
					catSlug := categorySlugMap[cat]
					if catSlug == "" {
						catSlug = cat
					}
					urls = append(urls, xmlURL{
						Loc:        fmt.Sprintf("%s/interview/%s/%s", origin, catSlug, qSlug),
						LastMod:    created.UTC().Format("2006-01-02"),
						ChangeFreq: "monthly",
						Priority:   "0.7",
					})
				}
			}
		}

		cmpRows, err := h.db.Query(`SELECT slug, created_at FROM tech_comparisons ORDER BY id ASC`)
		if err == nil {
			defer cmpRows.Close()
			for cmpRows.Next() {
				var cSlug string
				var created time.Time
				if err := cmpRows.Scan(&cSlug, &created); err == nil {
					urls = append(urls, xmlURL{
						Loc:        fmt.Sprintf("%s/comparisons/%s", origin, cSlug),
						LastMod:    created.UTC().Format("2006-01-02"),
						ChangeFreq: "monthly",
						Priority:   "0.8",
					})
				}
			}
		}

		studyRows, err := h.db.Query(`SELECT slug, created_at FROM study_guides ORDER BY id ASC`)
		if err == nil {
			defer studyRows.Close()
			for studyRows.Next() {
				var sSlug string
				var created time.Time
				if err := studyRows.Scan(&sSlug, &created); err == nil {
					urls = append(urls, xmlURL{
						Loc:        fmt.Sprintf("%s/study/%s", origin, sSlug),
						LastMod:    created.UTC().Format("2006-01-02"),
						ChangeFreq: "monthly",
						Priority:   "0.8",
					})
				}
			}
		}
	}

	out, err := xml.MarshalIndent(xmlURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}, "", "  ")
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(out)
}

var (
	reTitle     = regexp.MustCompile(`(?is)<title>.*?</title>`)
	reDesc      = regexp.MustCompile(`(?is)<meta\s+name="description"[^>]*>`)
	reCanonical = regexp.MustCompile(`(?is)<link\s+rel="canonical"[^>]*>`)
	reOGType    = regexp.MustCompile(`(?is)<meta\s+property="og:type"[^>]*>`)
	reOGTitle   = regexp.MustCompile(`(?is)<meta\s+property="og:title"[^>]*>`)
	reOGDesc    = regexp.MustCompile(`(?is)<meta\s+property="og:description"[^>]*>`)
	reOGURL     = regexp.MustCompile(`(?is)<meta\s+property="og:url"[^>]*>`)
	reOGImage   = regexp.MustCompile(`(?is)<meta\s+property="og:image"[^>]*>`)
	reTWTitle   = regexp.MustCompile(`(?is)<meta\s+name="twitter:title"[^>]*>`)
	reTWDesc    = regexp.MustCompile(`(?is)<meta\s+name="twitter:description"[^>]*>`)
	reTWImage        = regexp.MustCompile(`(?is)<meta\s+name="twitter:image"[^>]*>`)
	reLDJSON         = regexp.MustCompile(`(?is)<script\s+type="application/ld\+json"\s+id="ld-json-schema"[^>]*>.*?</script>`)
	reSSROutletBlock = regexp.MustCompile(`(?is)<!--ssr-outlet-->.*?<!--/ssr-outlet-->`)
	reAdSenseMeta    = regexp.MustCompile(`(?is)[ \t]*<meta\s+name="google-adsense-account"[^>]*>\r?\n?`)
	reAdSenseScript  = regexp.MustCompile(`(?is)[ \t]*<script[^>]*src="https://pagead2\.googlesyndication\.com/pagead/js/adsbygoogle\.js[^"]*"[^>]*>\s*</script>\r?\n?`)
)

func upsertHeadTag(pageHTML string, re *regexp.Regexp, tag string) string {
	if re.MatchString(pageHTML) {
		return re.ReplaceAllString(pageHTML, tag)
	}
	return strings.Replace(pageHTML, "</head>", "    "+tag+"\n  </head>", 1)
}

func resolveSocialAssets(reqPath string) (ogType, imgPath string) {
	clean := strings.Trim(reqPath, "/")
	ogType = "website"
	imgPath = "/images/home-hero-studio.jpg"
	switch {
	case strings.HasPrefix(clean, "study"), strings.HasPrefix(clean, "comparisons"):
		ogType = "article"
		imgPath = "/images/home-study-guides.jpg"
	case strings.HasPrefix(clean, "tools"), strings.HasPrefix(clean, "ai-tools"):
		imgPath = "/images/home-dev-tools.jpg"
	case strings.HasPrefix(clean, "interview"), strings.HasPrefix(clean, "questions"):
		imgPath = "/images/home-interview-prep.jpg"
	case clean == "about" || clean == "services" || clean == "case-studies":
		imgPath = "/images/about-software-dev.jpg"
	}
	return ogType, imgPath
}

func buildJSONLD(origin string, meta metaInfo, reqPath, imageFull string, found bool) string {
	if !found {
		return "{}"
	}
	clean := strings.Trim(reqPath, "/")
	canonicalFull := origin + meta.Canonical

	org := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "ProfessionalService",
		"name":        "Dnyansons",
		"url":         origin + "/",
		"logo":        origin + "/favicon.svg",
		"image":       origin + "/images/home-hero-studio.jpg",
		"email":       "support@dnyansons.com",
		"telephone":   []string{"+91 8459504084", "+91 7020153445"},
		"description": "Custom web application development (React, Go, PHP, Node.js), application software, and MySQL architecture—backed by 15+ years of domain experience, free developer tools, study guides, and interview prep.",
	}

	var graph []any
	graph = append(graph, org)

	switch {
	case clean == "":
		graph = append(graph, map[string]any{
			"@context":    "https://schema.org",
			"@type":       "WebSite",
			"name":        "Dnyansons",
			"url":         origin + "/",
			"description": meta.Description,
		})
	case strings.HasPrefix(clean, "tools/") || strings.HasPrefix(clean, "ai-tools/"):
		graph = append(graph, map[string]any{
			"@context":            "https://schema.org",
			"@type":               "SoftwareApplication",
			"name":                meta.Title,
			"description":         meta.Description,
			"url":                 canonicalFull,
			"image":               imageFull,
			"applicationCategory": "DeveloperApplication",
			"operatingSystem":     "Web",
			"offers": map[string]any{
				"@type":         "Offer",
				"price":         "0",
				"priceCurrency": "USD",
			},
			"publisher": map[string]any{"@type": "Organization", "name": "Dnyansons"},
		})
	case strings.HasPrefix(clean, "study/") || strings.HasPrefix(clean, "comparisons/"):
		graph = append(graph, map[string]any{
			"@context":         "https://schema.org",
			"@type":            "TechArticle",
			"headline":         meta.Title,
			"description":      meta.Description,
			"url":              canonicalFull,
			"image":            imageFull,
			"mainEntityOfPage": canonicalFull,
			"publisher":        map[string]any{"@type": "Organization", "name": "Dnyansons"},
		})
	default:
		graph = append(graph, map[string]any{
			"@context":    "https://schema.org",
			"@type":       "WebPage",
			"name":        meta.Title,
			"description": meta.Description,
			"url":         canonicalFull,
			"image":       imageFull,
		})
	}

	raw, err := json.Marshal(graph)
	if err != nil {
		return "{}"
	}
	return strings.ReplaceAll(string(raw), "<", `\u003c`)
}

// ServeSPAWithMeta serves dist/index.html with route-specific SEO, Open Graph, JSON-LD, and analytics tags.
func (h *Handler) ServeSPAWithMeta(w http.ResponseWriter, r *http.Request, distDir string) {
	rawHTML, err := os.ReadFile(filepath.Join(distDir, "index.html"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	meta, found := h.resolveMeta(r.URL.Path)
	origin := h.requestOrigin(r)
	canonicalFull := origin + meta.Canonical
	ogType, imgRel := resolveSocialAssets(r.URL.Path)
	imageFull := origin + imgRel

	pageHTML := string(rawHTML)
	pageHTML = reTitle.ReplaceAllString(pageHTML, "<title>"+html.EscapeString(meta.Title)+"</title>")
	pageHTML = upsertHeadTag(pageHTML, reDesc, fmt.Sprintf(`<meta name="description" content="%s" />`, html.EscapeString(meta.Description)))
	pageHTML = upsertHeadTag(pageHTML, reCanonical, fmt.Sprintf(`<link rel="canonical" href="%s" />`, html.EscapeString(canonicalFull)))
	pageHTML = upsertHeadTag(pageHTML, reOGType, fmt.Sprintf(`<meta property="og:type" content="%s" />`, html.EscapeString(ogType)))
	pageHTML = upsertHeadTag(pageHTML, reOGTitle, fmt.Sprintf(`<meta property="og:title" content="%s" />`, html.EscapeString(meta.Title)))
	pageHTML = upsertHeadTag(pageHTML, reOGDesc, fmt.Sprintf(`<meta property="og:description" content="%s" />`, html.EscapeString(meta.Description)))
	pageHTML = upsertHeadTag(pageHTML, reOGURL, fmt.Sprintf(`<meta property="og:url" content="%s" />`, html.EscapeString(canonicalFull)))
	pageHTML = upsertHeadTag(pageHTML, reOGImage, fmt.Sprintf(`<meta property="og:image" content="%s" />`, html.EscapeString(imageFull)))
	pageHTML = upsertHeadTag(pageHTML, reTWTitle, fmt.Sprintf(`<meta name="twitter:title" content="%s" />`, html.EscapeString(meta.Title)))
	pageHTML = upsertHeadTag(pageHTML, reTWDesc, fmt.Sprintf(`<meta name="twitter:description" content="%s" />`, html.EscapeString(meta.Description)))
	pageHTML = upsertHeadTag(pageHTML, reTWImage, fmt.Sprintf(`<meta name="twitter:image" content="%s" />`, html.EscapeString(imageFull)))

	ldJSON := buildJSONLD(origin, meta, r.URL.Path, imageFull, found)
	ldScript := `<script type="application/ld+json" id="ld-json-schema">` + ldJSON + `</script>`
	pageHTML = upsertHeadTag(pageHTML, reLDJSON, ldScript)

	if h.gaMeasurementID != "" {
		gaTags := fmt.Sprintf(
			"    <meta name=\"ga-measurement-id\" content=\"%s\" />\n    <script async src=\"https://www.googletagmanager.com/gtag/js?id=%s\"></script>\n  </head>",
			html.EscapeString(h.gaMeasurementID),
			html.EscapeString(h.gaMeasurementID),
		)
		pageHTML = strings.Replace(pageHTML, "</head>", gaTags, 1)
	}

	suppressAdSense := !found || meta.Canonical == "/admin" || meta.Canonical == "/chatbot"
	if suppressAdSense {
		pageHTML = reAdSenseMeta.ReplaceAllString(pageHTML, "")
		pageHTML = reAdSenseScript.ReplaceAllString(pageHTML, "")
	}

	if !found || meta.Canonical == "/admin" {
		pageHTML = strings.Replace(pageHTML, "</head>", "    <meta name=\"robots\" content=\"noindex, nofollow\" />\n  </head>", 1)
	}

	ssrHTML := h.buildSSRFallback(r.URL.Path, meta, found)
	if reSSROutletBlock.MatchString(pageHTML) {
		pageHTML = reSSROutletBlock.ReplaceAllStringFunc(pageHTML, func(_ string) string {
			return ssrHTML
		})
	} else if strings.Contains(pageHTML, "<!--ssr-outlet-->") {
		pageHTML = strings.Replace(pageHTML, "<!--ssr-outlet-->", ssrHTML, 1)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if !found {
		w.WriteHeader(http.StatusNotFound)
	}
	_, _ = w.Write([]byte(pageHTML))
}

func (h *Handler) resolveMeta(reqPath string) (metaInfo, bool) {
	clean := strings.Trim(reqPath, "/")
	if clean == "" {
		return metaInfo{
			Title:       "Dnyansons — Custom Web & Application Software Development + Free Dev Tools",
			Description: "Custom web application development (React, Go, PHP, Node.js), application software, and MySQL architecture—backed by free developer tools, study guides, and interview prep.",
			Canonical:   "/",
		}, true
	}

	parts := strings.Split(clean, "/")
	if len(parts) == 1 {
		switch parts[0] {
		case "about":
			return metaInfo{
				Title:       "About Us — Engineering Team, Stack & Philosophy | Dnyansons",
				Description: "Learn about Dnyansons Software & Web Engineering—our React, Go, PHP, Node.js, and MySQL stack, delivery standards, and open developer ecosystem.",
				Canonical:   "/about",
			}, true
		case "services":
			return metaInfo{
				Title:       "Web & Application Software Development Services | Dnyansons",
				Description: "Custom web apps, business application software, Go/Node.js/PHP backend APIs, and MySQL performance architecture delivered iteratively.",
				Canonical:   "/services",
			}, true
		case "case-studies":
			return metaInfo{
				Title:       "Case Studies & Project Scope Estimator (E-Commerce, Multimedia, Healthcare) | Dnyansons",
				Description: "Explore 15+ years of production architecture case studies across E-Commerce, Multimedia/OTT, Healthcare, FinTech, Logistics, and EdTech, plus an interactive project scope estimator.",
				Canonical:   "/case-studies",
			}, true
		case "audit":
			return metaInfo{
				Title:       "Free Web App, Security & MySQL Readiness Audit | Dnyansons",
				Description: "Score your web application across Security, MySQL scalability, Reliability, and SEO in 60 seconds and get an actionable engineering hardening plan.",
				Canonical:   "/audit",
			}, true
		case "privacy-policy":
			return metaInfo{
				Title:       "Privacy Policy & AdSense / Data Handling | Dnyansons",
				Description: "Read Dnyansons Privacy Policy covering browser-first developer tool processing, Google AdSense cookies, analytics, and project inquiry confidentiality.",
				Canonical:   "/privacy-policy",
			}, true
		case "terms":
			return metaInfo{
				Title:       "Terms of Service & Engineering Guidelines | Dnyansons",
				Description: "Terms of use for Dnyansons free developer tools, coding sandbox, study guides, and custom software engineering services.",
				Canonical:   "/terms",
			}, true
		case "contact":
			return metaInfo{
				Title:       "Contact Us & Start a Software Project | Dnyansons",
				Description: "Send your custom web application, backend API, or software project requirements to Dnyansons for an architecture plan and estimate.",
				Canonical:   "/contact",
			}, true
		case "chatbot", "chat":
			return metaInfo{
				Title:       "Dnyansons Assistant — Project Scoping & Tech Stack Chatbot | Dnyansons",
				Description: "Chat with the Dnyansons Assistant for software service details, stack recommendations, project timelines, and quick navigation to tools and study guides.",
				Canonical:   "/chatbot",
			}, true
		case "sitemap":
			return metaInfo{
				Title:       "Sitemap & URL Directory | Dnyansons",
				Description: "Browse all services, free developer tools, study guides, tech comparisons, and interview questions on Dnyansons.",
				Canonical:   "/sitemap",
			}, true
		case "admin":
			return metaInfo{
				Title:       "Admin Console | Dnyansons",
				Description: "Protected Dnyansons operations console.",
				Canonical:   "/admin",
			}, true
		}
	}

	if parts[0] == "tools" {
		if len(parts) == 1 {
			return metaInfo{
				Title:       "Free Developer Tools Hub — JSON, Base64, JWT, SQL, URL, Cron & Regex | Dnyansons",
				Description: "Zero-clutter online developer utilities for JSON formatting, Base64 encoding, JWT decoding, SQL formatting, URL encoding, Cron scheduling, and Regex testing.",
				Canonical:   "/tools",
			}, true
		}
		if len(parts) == 2 {
			key := parts[1]
			if slug, ok := toolIDToSlug[key]; ok {
				key = slug
			}
			if m, ok := toolMeta[key]; ok {
				return m, true
			}
		}
	}

	if parts[0] == "study" {
		if len(parts) == 1 {
			return metaInfo{
				Title:       "Developer Study Material & Engineering Cheatsheets | Dnyansons",
				Description: "Structured study guides and cheatsheets for Go, React JS, MySQL/SQL, PHP 8, Node.js, and web application security.",
				Canonical:   "/study",
			}, true
		}
		if len(parts) == 2 && h.db != nil {
			var title, summary string
			err := h.db.QueryRow(
				`SELECT title, summary FROM study_guides WHERE slug = ?`,
				parts[1],
			).Scan(&title, &summary)
			if err == nil {
				return metaInfo{
					Title:       title + " | Dnyansons",
					Description: summary,
					Canonical:   "/study/" + parts[1],
				}, true
			}
		}
	}

	if parts[0] == "ai-tools" {
		if len(parts) == 1 {
			return metaInfo{
				Title:       "AI Developer Tools — Code Explainer, SQL Generator & SQL Optimizer | Dnyansons",
				Description: "AI-assisted developer tools for instant code explanations, schema-aware SQL generation, and MySQL query & index optimization.",
				Canonical:   "/ai-tools",
			}, true
		}
		if len(parts) == 2 && parts[1] == "explain-code" {
			return metaInfo{
				Title:       "AI Code Explainer — Go AST, PHP, SQL & JS Walkthroughs | Dnyansons",
				Description: "Analyze and explain Go, PHP, SQL, and JavaScript code line-by-line with symbol extraction, complexity analysis, and pitfall detection.",
				Canonical:   "/ai-tools/explain-code",
			}, true
		}
		if len(parts) == 2 && parts[1] == "sql-generator" {
			return metaInfo{
				Title:       "AI SQL Generator — Natural Language to MySQL Query Builder | Dnyansons",
				Description: "Convert plain-English analytics requests into formatted SQL queries from your DDL schema and test them against a live MySQL sandbox.",
				Canonical:   "/ai-tools/sql-generator",
			}, true
		}
		if len(parts) == 2 && parts[1] == "sql-optimizer" {
			return metaInfo{
				Title:       "AI SQL Optimizer & MySQL Index Advisor — Rewrite & EXPLAIN | Dnyansons",
				Description: "Analyze slow SQL queries, rewrite non-sargable filters and NULL traps, generate leftmost-prefix CREATE INDEX DDL, and run EXPLAIN in MySQL.",
				Canonical:   "/ai-tools/sql-optimizer",
			}, true
		}
	}

	if parts[0] == "comparisons" {
		if len(parts) == 1 {
			return metaInfo{
				Title:       "Developer Tech Comparisons — Go vs PHP, MySQL vs Postgres, REST vs GraphQL | Dnyansons",
				Description: "Side-by-side engineering comparisons across languages, databases, APIs, security, and concurrency patterns.",
				Canonical:   "/comparisons",
			}, true
		}
		if len(parts) == 2 && h.db != nil {
			var title, summary string
			err := h.db.QueryRow(
				`SELECT title, summary FROM tech_comparisons WHERE slug = ?`,
				parts[1],
			).Scan(&title, &summary)
			if err == nil {
				return metaInfo{
					Title:       title + " | Dnyansons",
					Description: summary,
					Canonical:   "/comparisons/" + parts[1],
				}, true
			}
		}
	}

	if parts[0] == "interview" && len(parts) == 2 {
		key := parts[1]
		if slug, ok := categorySlugMap[key]; ok {
			key = slug
		}
		if m, ok := categoryMeta[key]; ok {
			return m, true
		}
	}

	var qSlug string
	if parts[0] == "interview" && len(parts) == 3 {
		qSlug = parts[2]
	} else if parts[0] == "questions" && len(parts) == 2 {
		qSlug = parts[1]
	}

	if qSlug != "" && h.db != nil {
		var title, summary, cat string
		err := h.db.QueryRow(
			`SELECT title, summary, category FROM interview_questions WHERE slug = ?`,
			qSlug,
		).Scan(&title, &summary, &cat)
		if err == nil {
			catSlug := categorySlugMap[cat]
			if catSlug == "" {
				catSlug = cat
			}
			return metaInfo{
				Title:       title + " | Dnyansons",
				Description: summary,
				Canonical:   fmt.Sprintf("/interview/%s/%s", catSlug, qSlug),
			}, true
		}
	}

	return metaInfo{
		Title:       "Page Not Found | Dnyansons",
		Description: "The requested page could not be found on Dnyansons.",
		Canonical:   "/",
	}, false
}
