package chat

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"Dnyansons/internal/security"
)

// Handler serves the Dnyansons company & engineering assistant chatbot endpoint.
type Handler struct {
	db *sql.DB
}

// NewHandler creates a chat HTTP handler backed optionally by MySQL for live catalog stats.
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// RegisterRoutes mounts the chatbot API endpoint on the given ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/chat", h.handleChat)
}

// ChatMessage represents a prior turn in the conversation history.
type ChatMessage struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

// ChatRequest is the JSON payload accepted by POST /api/chat.
type ChatRequest struct {
	Message string        `json:"message"`
	History []ChatMessage `json:"history,omitempty"`
}

// ChatAction is a clickable navigation chip returned alongside the bot reply.
type ChatAction struct {
	Label string `json:"label"`
	Route string `json:"route,omitempty"`
	Href  string `json:"href,omitempty"`
}

// ChatResponse is the structured assistant response returned by POST /api/chat.
type ChatResponse struct {
	Reply       string       `json:"reply"`
	Topic       string       `json:"topic"`
	Suggestions []string     `json:"suggestions"`
	Actions     []ChatAction `json:"actions"`
}

type liveCounts struct {
	Questions   int
	StudyGuides int
	Comparisons int
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *Handler) fetchCounts() liveCounts {
	counts := liveCounts{
		Questions:   200,
		StudyGuides: 6,
		Comparisons: 6,
	}
	if h.db == nil {
		return counts
	}
	var q, s, c int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM interview_questions`).Scan(&q); err == nil && q > 0 {
		counts.Questions = q
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM study_guides`).Scan(&s); err == nil && s > 0 {
		counts.StudyGuides = s
	}
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM tech_comparisons`).Scan(&c); err == nil && c > 0 {
		counts.Comparisons = c
	}
	return counts
}

func (h *Handler) handleChat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if code, msg := security.DecodeJSONBody(w, r, 512<<10, &req); code != 0 {
		writeJSON(w, code, map[string]string{"error": msg})
		return
	}

	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "message cannot be empty"})
		return
	}
	if len(msg) > 2000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "message must be 2000 characters or fewer"})
		return
	}

	counts := h.fetchCounts()
	resp := GenerateReply(msg, counts)
	writeJSON(w, http.StatusOK, resp)
}

const (
	whatsappURL      = "https://wa.me/918459504084?text=Hello%20Dnyansons%20Team%2C%20I%20would%20like%20to%20discuss%20a%20web%20or%20application%20software%20project."
	supportEmail     = "support@dnyansons.com"
	supportEmailHref = "mailto:support@dnyansons.com"
)

// GenerateReply resolves user intent and produces a tailored company/engineering assistant response.
func GenerateReply(message string, counts liveCounts) ChatResponse {
	q := strings.ToLower(strings.TrimSpace(message))

	// Specific developer tool shortcuts
	if containsAny(q, "jwt", "token", "hs256") {
		return ChatResponse{
			Topic: "tools-jwt",
			Reply: "You can inspect JWT headers, payload claims, expiration status, and verify HS256/HS384/HS512 signatures using our free JWT Decoder. We also cover JWT vs Session Cookie security in our study guide.",
			Suggestions: []string{
				"Compare JWT vs Session Cookies",
				"Can Dnyansons build auth for my web app?",
				"Open all developer tools",
			},
			Actions: []ChatAction{
				{Label: "Open JWT Decoder", Route: "/tools/jwt-decoder"},
				{Label: "Web Security Study Guide", Route: "/study/web-application-security-and-auth"},
			},
		}
	}

	if containsAny(q, "regex", "regular expression", "cron", "json-to-code", "json to go", "json to code", "json", "base64", "sql formatter", "url encoder", "diff", "hash", "hmac", "md5", "sha256", "uuid", "password generator") {
		toolLabel := "Open Developer Tools Hub"
		toolRoute := "/tools"
		switch {
		case strings.Contains(q, "json-to-code") || strings.Contains(q, "json to"):
			toolLabel, toolRoute = "Open JSON to Code", "/tools/json-to-code"
		case strings.Contains(q, "diff"):
			toolLabel, toolRoute = "Open Diff Checker", "/tools/diff-checker"
		case containsAny(q, "hash", "hmac", "md5", "sha256"):
			toolLabel, toolRoute = "Open Hash & HMAC Generator", "/tools/hash-hmac-generator"
		case containsAny(q, "uuid", "password generator"):
			toolLabel, toolRoute = "Open UUID & Password Generator", "/tools/uuid-password-generator"
		case strings.Contains(q, "regex"):
			toolLabel, toolRoute = "Open Regex Tester", "/tools/regex-tester"
		case strings.Contains(q, "cron"):
			toolLabel, toolRoute = "Open Cron Generator", "/tools/cron-expression-generator"
		case strings.Contains(q, "json"):
			toolLabel, toolRoute = "Open JSON Formatter", "/tools/json-formatter-validator"
		case strings.Contains(q, "base64"):
			toolLabel, toolRoute = "Open Base64 Codec", "/tools/base64-encoder-decoder"
		case strings.Contains(q, "sql formatter"):
			toolLabel, toolRoute = "Open SQL Formatter", "/tools/sql-formatter"
		case strings.Contains(q, "url"):
			toolLabel, toolRoute = "Open URL Encoder", "/tools/url-encoder-decoder"
		}
		return ChatResponse{
			Topic: "tools",
			Reply: "All 11 developer utilities on Dnyansons (JSON, Base64, JWT, SQL, URL, Cron, Regex, Diff Checker, JSON-to-Code, Hash & HMAC, and UUID/Password Generator) are free, fast, and include MySQL preset saving—paired with our AI Code Explainer and AI SQL Generator.",
			Suggestions: []string{
				"What AI tools do you offer?",
				"Show me the Study Material hub",
				"I need custom software built",
			},
			Actions: []ChatAction{
				{Label: toolLabel, Route: toolRoute},
				{Label: "All 11 Dev Tools", Route: "/tools"},
				{Label: "AI Tools Hub", Route: "/ai-tools"},
			},
		}
	}

	if containsAny(q, "case stud", "portfolio", "experience", "ecommerce", "e-commerce", "multimedia", "streaming", "healthcare", "fintech", "logistics", "edtech", "estimator", "domain", "15+") {
		return ChatResponse{
			Topic: "case-studies",
			Reply: "Dnyansons brings 15+ years of production software delivery across 6 core domains: E-Commerce & Marketplaces, Multimedia/OTT Streaming, Clinical Healthcare, FinTech Ledgers, Logistics ERP, and EdTech Platforms.\n\nExplore our architecture case studies or calculate a sprint timeline with our interactive Project Scope Estimator.",
			Suggestions: []string{
				"What services does Dnyansons offer?",
				"How much time/budget does an MVP take?",
				"How do I contact Dnyansons Team?",
			},
			Actions: []ChatAction{
				{Label: "Case Studies & Estimator", Route: "/case-studies"},
				{Label: "Start a Project", Route: "/contact"},
				{Label: "WhatsApp Chat", Href: whatsappURL},
			},
		}
	}

	if containsAny(q, "privacy", "terms", "legal", "adsense", "cookie") {
		return ChatResponse{
			Topic: "legal",
			Reply: "You can review our full Privacy Policy (covering browser-first tool processing, Google AdSense cookies, and inquiry handling) and Terms of Service directly on Dnyansons.",
			Suggestions: []string{
				"Show 15+ yrs case studies",
				"Open free developer tools",
				"Contact Dnyansons Team",
			},
			Actions: []ChatAction{
				{Label: "Privacy Policy", Route: "/privacy-policy"},
				{Label: "Terms of Service", Route: "/terms"},
			},
		}
	}

	if containsAny(q, "price", "pricing", "cost", "budget", "quote", "timeline", "how long", "estimate", "hire") {
		return ChatResponse{
			Topic: "pricing-timeline",
			Reply: "We work across three flexible engagement models:\n" +
				"1. MVP Launch (2–4 weeks): Core web app, database schema, auth, and deployment.\n" +
				"2. Full Product Delivery (1–3 months): Custom SaaS, dashboards, APIs, and automated QA.\n" +
				"3. Architecture / MySQL Audit or Ongoing Retainer.\n\n" +
				"Try our interactive Scope Estimator on Case Studies, or reach Dnyansons Team at +91 8459504084 / 7020153445 (Call/WhatsApp +91 8459504084), email " + supportEmail + ", or submit your project brief on our Contact page.",
			Suggestions: []string{
				"Show 15+ yrs case studies & estimator",
				"What services does Dnyansons provide?",
				"Which tech stack do you recommend?",
			},
			Actions: []ChatAction{
				{Label: "Scope Estimator", Route: "/case-studies"},
				{Label: "WhatsApp Chat", Href: whatsappURL},
				{Label: "Request a Quote", Route: "/contact"},
				{Label: "Explore Services", Route: "/services"},
			},
		}
	}

	if containsAny(q, "kreport", "client desk", "pdf receipt", "receipt desk", "kyc desk") {
		return ChatResponse{
			Topic: "product-kreport",
			Reply: "KReport is our flagship Client Desk, Data Entry, Billing & Reporting application built with Go, Pure-Go SQLite, and React JS.\n" +
				"• High-speed keyboard data entry (Ctrl+Enter) with inline client KYC (Aadhaar, PAN, mobile & history)\n" +
				"• Editable itemized billing (add/remove services, Paid/Partial/Unpaid/Void status) & UPI QR dues\n" +
				"• 1-click A4 PDF receipts, daily/monthly CSV revenue reports & zero-login shareable feedback links",
			Suggestions: []string{
				"Request a KReport demo",
				"Tell me about DnyansonsDesk Salon Desk",
				"What custom services does Dnyansons offer?",
			},
			Actions: []ChatAction{
				{Label: "Request KReport Demo", Route: "/contact"},
				{Label: "WhatsApp for KReport Demo", Href: whatsappURL},
				{Label: "View Services", Route: "/services"},
			},
		}
	}

	if containsAny(q, "salon", "salondesk", "dnyansonsdesk", "salon desk", "our product", "salon software") {
		return ChatResponse{
			Topic: "product-salon",
			Reply: "Our in-house SaaS product is DnyansonsDesk (Salon Desk)—a multi-tenant Salon Management platform built with Go and React.\n" +
				"• Dedicated isolated workspace per salon (/s/<salon-id>/login)\n" +
				"• Day/Week/Month booking calendar, walk-in queue & staff overlap checks\n" +
				"• Itemized GST & UPI/Cash/Card invoicing, printable receipts & staff commissions\n" +
				"• 7-Day Free Trial · Basic ₹199/mo · Standard ₹299/mo · Premium ₹499/mo",
			Suggestions: []string{
				"Book a DnyansonsDesk demo",
				"What custom services does Dnyansons offer?",
				"Chat on WhatsApp with Dnyansons Team",
			},
			Actions: []ChatAction{
				{Label: "Book Salon Desk Demo", Route: "/contact"},
				{Label: "WhatsApp for 7-Day Trial", Href: whatsappURL},
				{Label: "View Services", Route: "/services"},
			},
		}
	}

	if containsAny(q, "audit", "readiness", "scorecard", "health check") {
		return ChatResponse{
			Topic: "audit",
			Reply: "Take our free 60-second Software & Architecture Readiness Audit to evaluate your codebase, MySQL indexing, security posture, and deployment milestones—then send your pre-filled scorecard straight to our engineering team.",
			Suggestions: []string{
				"Show 15+ yrs case studies & estimator",
				"What services does Dnyansons offer?",
				"How do I contact Dnyansons Team?",
			},
			Actions: []ChatAction{
				{Label: "Start 60s Readiness Audit", Route: "/audit"},
				{Label: "Case Studies & Estimator", Route: "/case-studies"},
				{Label: "Contact Team", Route: "/contact"},
			},
		}
	}

	if containsAny(q, "service", "build", "web app", "application software", "software", "website", "api", "backend", "custom") {
		return ChatResponse{
			Topic: "services",
			Reply: "With 15+ years of industry experience, Dnyansons specializes in four engineering areas:\n" +
				"• Custom Web Applications (React JS, Go, PHP, Node.js)\n" +
				"• Application & Business Software (dashboards, workflow automation, B2B portals)\n" +
				"• Backend APIs & Microservices (Go, Node.js, JWT/session auth, workers)\n" +
				"• MySQL & Performance Optimization (composite indexing, EXPLAIN tuning, safe migrations)\n\n" +
				"Want to scope a project, take our 60s Readiness Audit, or browse E-Commerce, Multimedia, and Healthcare case studies?",
			Suggestions: []string{
				"Show 15+ yrs case studies & estimator",
				"What is your pricing and timeline?",
				"Chat on WhatsApp with Dnyansons Team",
			},
			Actions: []ChatAction{
				{Label: "View Services", Route: "/services"},
				{Label: "60s Readiness Audit", Route: "/audit"},
				{Label: "Case Studies & Estimator", Route: "/case-studies"},
				{Label: "Start a Project", Route: "/contact"},
				{Label: "WhatsApp Chat", Href: whatsappURL},
			},
		}
	}

	if containsAny(q, "contact", "email", "reach", "talk", "call", "consult", "inquiry", "whatsapp", "wtsapp", "phone", "mobile", "mob", "number", "dnyansons team") {
		return ChatResponse{
			Topic: "contact",
			Reply: "You can reach Dnyansons Team directly:\n" +
				"• Email: " + supportEmail + "\n" +
				"• Mobile / Call: +91 8459504084 / 7020153445\n" +
				"• WhatsApp Chat: Instant direct project discussion (+91 8459504084)\n\n" +
				"Or submit your requirements on our Contact page—every inquiry is saved straight to our MySQL backend.",
			Suggestions: []string{
				"What services does Dnyansons offer?",
				"View engagement timelines",
				"Explore Services first",
			},
			Actions: []ChatAction{
				{Label: "Chat on WhatsApp", Href: whatsappURL},
				{Label: "Email " + supportEmail, Href: supportEmailHref},
				{Label: "Call +91 8459504084", Href: "tel:+918459504084"},
				{Label: "Call 7020153445", Href: "tel:+917020153445"},
				{Label: "Open Contact Form", Route: "/contact"},
			},
		}
	}

	if containsAny(q, "about", "company", "who are you", "dnyansons", "team", "process", "why choose") {
		return ChatResponse{
			Topic: "about",
			Reply: "Dnyansons is a software and web engineering company with 15+ years of experience building React, Go, PHP, Node.js, and MySQL applications—and maintains 11 free developer tools, 12 deep study guides, and interactive interview sandboxes as live proof of our craft.",
			Suggestions: []string{
				"Show 15+ yrs case studies & estimator",
				"What software services do you offer?",
				"How do I contact Dnyansons Team?",
			},
			Actions: []ChatAction{
				{Label: "About Us", Route: "/about"},
				{Label: "Case Studies", Route: "/case-studies"},
				{Label: "Contact Team", Route: "/contact"},
			},
		}
	}

	if containsAny(q, "study", "learn", "cheatsheet", "guide", "tutorial", "material", "compare", "comparison", "vs") {
		return ChatResponse{
			Topic: "study",
			Reply: fmt.Sprintf(
				"Our Study Material hub includes %d structured engineering guides & cheatsheets (Go internals/DB/testing, MySQL InnoDB/CTEs/tuning, React JS, PHP 8+, Node.js, and Web Security) plus %d side-by-side Tech Comparisons (such as Go vs PHP and MySQL vs PostgreSQL).",
				counts.StudyGuides,
				counts.Comparisons,
			),
			Suggestions: []string{
				"Take me to Interview Practice",
				"Compare Go vs PHP",
				"Open free developer tools",
			},
			Actions: []ChatAction{
				{Label: "Browse Study Material", Route: "/study"},
				{Label: "Tech Comparisons", Route: "/comparisons"},
			},
		}
	}

	if containsAny(q, "interview", "question", "practice", "challenge", "sandbox", "coding", "output") {
		return ChatResponse{
			Topic: "interview",
			Reply: fmt.Sprintf(
				"Our Interview Platform has %d curated items across Go, PHP, SQL, React JS, Node.js, live Coding Challenges, Output Prediction quizzes, and Practical MySQL/Go/PHP/Node exercises—complete with progress tracking and bookmarks.",
				counts.Questions,
			),
			Suggestions: []string{
				"Open Study Material & Cheatsheets",
				"Open Developer Tools Hub",
				"Tell me about Dnyansons services",
			},
			Actions: []ChatAction{
				{Label: "Start Interview Prep", Route: "/interview/go-interview-questions"},
				{Label: "Study Material", Route: "/study"},
			},
		}
	}

	if containsAny(q, "sql optimizer", "optimize sql", "index advisor", "explain plan", "explain query") {
		return ChatResponse{
			Topic: "tools",
			Reply: "Use our free AI SQL Optimizer & Index Advisor to detect slow SQL patterns (non-sargable YEAR()/DATE(), NOT IN NULL traps, leading LIKE '%', deep OFFSET, SELECT *), get safe SQL rewrites + leftmost-prefix CREATE INDEX DDL, and run live EXPLAIN in MySQL.",
			Suggestions: []string{
				"Open AI SQL Generator",
				"Browse MySQL study guides",
				"Open all developer tools",
			},
			Actions: []ChatAction{
				{Label: "Open SQL Optimizer", Route: "/ai-tools/sql-optimizer"},
				{Label: "AI Tools Hub", Route: "/ai-tools"},
				{Label: "MySQL Indexing Guide", Route: "/study/mysql-indexing-and-query-tuning"},
			},
		}
	}

	if containsAny(q, "tool", "utility", "ai", "explain code", "sql generator", "sql optimizer") {
		return ChatResponse{
			Topic: "tools",
			Reply: "We offer 11 essential free developer tools (JSON Formatter, Base64 Codec, JWT Decoder, SQL Formatter, URL Encoder, Cron Generator, Regex Tester, Diff Checker, JSON-to-Code Converter, Hash & HMAC, and UUID/Password Generator) plus AI Code Explainer, AI SQL Generator, and AI SQL Optimizer & Index Advisor.",
			Suggestions: []string{
				"Open Study Material",
				"Start Interview Prep",
				"I want to build a custom web app",
			},
			Actions: []ChatAction{
				{Label: "Open Tools Hub", Route: "/tools"},
				{Label: "AI Tools Hub", Route: "/ai-tools"},
				{Label: "SQL Optimizer", Route: "/ai-tools/sql-optimizer"},
			},
		}
	}

	if containsAny(q, "stack", "react", "golang", "go ", "php", "mysql", "node", "database") {
		return ChatResponse{
			Topic: "tech-stack",
			Reply: "For fast, maintainable web and application software, we typically pair React JS on the frontend with Go or Node.js for high-concurrency APIs, PHP 8+ for rapid CMS/SaaS delivery, and MySQL (InnoDB) for reliable relational storage. Check our study guides and comparisons—or ask us which stack fits your project.",
			Suggestions: []string{
				"Get a stack recommendation for my project",
				"Read Go vs PHP comparison",
				"Browse Study Material",
			},
			Actions: []ChatAction{
				{Label: "Tech Comparisons", Route: "/comparisons"},
				{Label: "Study Material", Route: "/study"},
				{Label: "Ask Our Engineers", Route: "/contact"},
			},
		}
	}

	if containsAny(q, "hi", "hello", "hey", "help", "menu", "start") {
		return ChatResponse{
			Topic: "greeting",
			Reply: "Hello! I am the Dnyansons Assistant. I can help you scope a custom web or application software project, explore our services and timelines, or point you directly to our free Developer Tools, Study Material, and Interview Platform.",
			Suggestions: []string{
				"What services does Dnyansons offer?",
				"How much time/budget does an MVP take?",
				"Show me the free Dev Tools & Study Material",
				"How do I contact your team?",
			},
			Actions: []ChatAction{
				{Label: "Explore Services", Route: "/services"},
				{Label: "Contact Us", Route: "/contact"},
				{Label: "Tools Hub", Route: "/tools"},
				{Label: "Study Material", Route: "/study"},
			},
		}
	}

	return ChatResponse{
		Topic: "general",
		Reply: "Thanks for reaching out! Dnyansons builds custom web applications, application software, APIs, and MySQL platforms—and also provides free developer tools, study guides, and interview prep. Pick an option below or ask about services, pricing/timelines, tech stacks, or tools.",
		Suggestions: []string{
			"What services do you provide?",
			"What is your typical project timeline?",
			"Show me free Dev Tools & Study Guides",
			"Take me to the Contact page",
		},
		Actions: []ChatAction{
			{Label: "Services", Route: "/services"},
			{Label: "About Us", Route: "/about"},
			{Label: "Contact", Route: "/contact"},
			{Label: "Tools & Study", Route: "/tools"},
		},
	}
}

func containsAny(text string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(text, n) {
			return true
		}
	}
	return false
}
