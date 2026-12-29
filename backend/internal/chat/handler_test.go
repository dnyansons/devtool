package chat

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateReplyIntents(t *testing.T) {
	counts := liveCounts{Questions: 205, StudyGuides: 12, Comparisons: 6}

	cases := []struct {
		prompt    string
		wantTopic string
		wantRoute string
		wantHref  string
	}{
		{"Hi there", "greeting", "/services", ""},
		{"Can you build a custom web application?", "services", "/services", ""},
		{"What is the pricing and timeline for an MVP?", "pricing-timeline", "/contact", ""},
		{"Tell me about Dnyansons company and team", "about", "/about", ""},
		{"Show ecommerce case studies", "case-studies", "/case-studies", ""},
		{"Tell me about KReport billing and PDF receipts", "product-kreport", "/contact", "https://wa.me/918459504084"},
		{"Tell me about your DnyansonsDesk salon product", "product-salon", "/contact", "https://wa.me/918459504084"},
		{"Run a readiness audit scorecard", "audit", "/audit", ""},
		{"Read your privacy policy", "legal", "/privacy-policy", ""},
		{"How do I chat on WhatsApp with Dnyansons Team?", "contact", "/contact", "https://wa.me/918459504084"},
		{"How do I contact Dnyansons Team?", "contact", "/contact", "https://wa.me/918459504084"},
		{"Can I call mobile number 7020153445?", "contact", "/contact", "tel:+917020153445"},
		{"What is your support email address?", "contact", "/contact", "mailto:support@dnyansons.com"},
		{"I need to decode a JWT token", "tools-jwt", "/tools/jwt-decoder", ""},
		{"Compare JSON with diff checker", "tools", "/tools/diff-checker", ""},
		{"Where can I find Go study material?", "study", "/study", ""},
		{"Show me coding challenge interview questions", "interview", "/interview/go-interview-questions", ""},
	}

	for _, tc := range cases {
		t.Run(tc.wantTopic, func(t *testing.T) {
			resp := GenerateReply(tc.prompt, counts)
			if resp.Topic != tc.wantTopic {
				t.Fatalf("GenerateReply(%q).Topic = %q, want %q", tc.prompt, resp.Topic, tc.wantTopic)
			}
			if resp.Reply == "" || len(resp.Actions) == 0 {
				t.Fatalf("expected non-empty reply and actions for %q", tc.prompt)
			}
			foundRoute := false
			foundHref := tc.wantHref == ""
			for _, a := range resp.Actions {
				if a.Route == tc.wantRoute {
					foundRoute = true
				}
				if tc.wantHref != "" && len(a.Href) >= len(tc.wantHref) && a.Href[:len(tc.wantHref)] == tc.wantHref {
					foundHref = true
				}
			}
			if !foundRoute || !foundHref {
				t.Fatalf("expected route %q and href prefix %q in %+v", tc.wantRoute, tc.wantHref, resp.Actions)
			}
		})
	}
}

func TestChatHTTPHandler(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(nil).RegisterRoutes(mux)

	// Empty message returns 400
	emptyBody, _ := json.Marshal(ChatRequest{Message: "   "})
	req := httptest.NewRequest(http.MethodPost, "/api/chat", bytes.NewReader(emptyBody))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty message, got %d", rec.Code)
	}

	// Valid message with nil DB returns 200 OK cleanly
	okBody, _ := json.Marshal(ChatRequest{Message: "What services do you offer?"})
	req = httptest.NewRequest(http.MethodPost, "/api/chat", bytes.NewReader(okBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	var resp ChatResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}
	if resp.Topic != "services" || len(resp.Suggestions) == 0 {
		t.Fatalf("unexpected chat response: %+v", resp)
	}
}
