package router_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kreport/internal/config"
	"kreport/internal/db"
	"kreport/internal/router"
)

type testEnv struct {
	handler http.Handler
	now     time.Time
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := db.SeedIfEmpty(conn); err != nil {
		t.Fatalf("seed db: %v", err)
	}

	env := &testEnv{
		now: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC),
	}
	env.handler = router.New(router.Deps{
		DB: conn,
		Config: config.Config{
			JWTSecret:   "test-kreport-secret",
			AllowOrigin: "*",
		},
		Now: func() time.Time { return env.now },
	})
	return env
}

func (e *testEnv) do(t *testing.T, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode JSON (%d): %v | body=%s", rec.Code, err, rec.Body.String())
	}
	return m
}

func (e *testEnv) loginAdmin(t *testing.T) string {
	t.Helper()
	rec := e.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "admin@kreport.in",
		"password": "kreport123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 login, got %d: %s", rec.Code, rec.Body.String())
	}
	m := decodeJSON(t, rec)
	return m["token"].(string)
}

func TestAuthAndRegister(t *testing.T) {
	env := newTestEnv(t)

	// Unauthenticated request rejected
	unauth := env.do(t, http.MethodGet, "/api/clients", "", nil)
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", unauth.Code)
	}

	// Invalid login rejected
	bad := env.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "admin@kreport.in",
		"password": "wrongpassword",
	})
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 bad login, got %d", bad.Code)
	}

	// Valid seeded login
	tok := env.loginAdmin(t)
	me := env.do(t, http.MethodGet, "/api/auth/me", tok, nil)
	if me.Code != http.StatusOK {
		t.Fatalf("expected 200 me, got %d", me.Code)
	}

	// Register new operator
	reg := env.do(t, http.MethodPost, "/api/auth/register", "", map[string]string{
		"name":     "New Operator",
		"email":    "newop@kreport.in",
		"mobile":   "9800001122",
		"password": "password123",
	})
	if reg.Code != http.StatusCreated {
		t.Fatalf("expected 201 register, got %d: %s", reg.Code, reg.Body.String())
	}
}

func TestClientValidationAndCRUD(t *testing.T) {
	env := newTestEnv(t)
	tok := env.loginAdmin(t)

	// Bad Aadhaar (<12 digits)
	badAadhar := env.do(t, http.MethodPost, "/api/clients", tok, map[string]string{
		"name":          "Test User",
		"mobile":        "9811122233",
		"aadhar_number": "12345",
	})
	if badAadhar.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 bad aadhaar, got %d: %s", badAadhar.Code, badAadhar.Body.String())
	}

	// Bad PAN
	badPAN := env.do(t, http.MethodPost, "/api/clients", tok, map[string]string{
		"name":       "Test User",
		"mobile":     "9811122233",
		"pan_number": "INVALID",
	})
	if badPAN.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 bad PAN, got %d: %s", badPAN.Code, badPAN.Body.String())
	}

	// Valid Client Create with Aadhaar, PAN, Address, and related fields
	ok := env.do(t, http.MethodPost, "/api/clients", tok, map[string]string{
		"name":          "Vikram Sawant",
		"mobile":        "+91 98220 44556",
		"alt_mobile":    "9822044557",
		"email":         "vikram.s@example.com",
		"aadhar_number": "4455 6677 8899",
		"pan_number":    "abcpv9988k",
		"dob":           "1990-05-14",
		"gender":        "Male",
		"guardian_name": "Raghav Sawant",
		"occupation":    "Architect",
		"address":       "18, FC Road, Deccan",
		"city":          "Pune",
		"state":         "Maharashtra",
		"pincode":       "411004",
		"reference_by":  "Walk-in",
		"notes":         "All KYC docs verified",
	})
	if ok.Code != http.StatusCreated {
		t.Fatalf("expected 201 create client, got %d: %s", ok.Code, ok.Body.String())
	}
	res := decodeJSON(t, ok)
	cl := res["client"].(map[string]interface{})
	if cl["aadhar_number"] != "445566778899" {
		t.Fatalf("expected normalized aadhaar, got %v", cl["aadhar_number"])
	}
	if cl["pan_number"] != "ABCPV9988K" {
		t.Fatalf("expected uppercased PAN, got %v", cl["pan_number"])
	}

	// Search by Aadhaar substring
	search := env.do(t, http.MethodGet, "/api/clients?q=8899", tok, nil)
	if search.Code != http.StatusOK {
		t.Fatalf("expected 200 search, got %d", search.Code)
	}
	sm := decodeJSON(t, search)
	clients := sm["clients"].([]interface{})
	if len(clients) != 1 {
		t.Fatalf("expected 1 client matching 8899, got %d", len(clients))
	}
}

func TestDataEntryBatchBillingPDFReceiptReportsAndFeedback(t *testing.T) {
	env := newTestEnv(t)
	tok := env.loginAdmin(t)

	// 1. Create a service
	svcRec := env.do(t, http.MethodPost, "/api/services", tok, map[string]interface{}{
		"service_code": "SRV-99",
		"name":         "Gazette Name Change Filing",
		"category":     "Certificates",
		"charges":      650,
		"gst_pct":      0,
	})
	if svcRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 service create, got %d: %s", svcRec.Code, svcRec.Body.String())
	}
	svc := decodeJSON(t, svcRec)["service"].(map[string]interface{})
	svcID := int64(svc["id"].(float64))

	// 2. Submit Data Entry workbench batch with inline New Client + Create Bill
	batchRec := env.do(t, http.MethodPost, "/api/data-entries/batch", tok, map[string]interface{}{
		"entry_date": "2026-12-20",
		"new_client": map[string]string{
			"name":          "Meenal Joshi",
			"mobile":        "9850012345",
			"email":         "meenal.j@example.com",
			"aadhar_number": "998877665544",
			"address":       "101, Prabhat Road",
			"city":          "Pune",
			"pincode":       "411004",
		},
		"items": []map[string]interface{}{
			{
				"service_id":    svcID,
				"service_name":  "Gazette Name Change Filing",
				"quantity":      1,
				"unit_charges":  650,
				"extra_charges": 50,
				"reference_no":  "GAZ-2026-77",
				"status":        "completed",
				"remarks":       "Submitted online",
			},
		},
		"create_bill":     true,
		"discount_amount": 50,
		"tax_pct":         0,
		"paid_amount":     650,
		"payment_method":  "upi",
		"bill_notes":      "Paid via GPay",
	})
	if batchRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 data entry batch, got %d: %s", batchRec.Code, batchRec.Body.String())
	}
	batch := decodeJSON(t, batchRec)
	bill := batch["bill"].(map[string]interface{})
	billID := int64(bill["id"].(float64))
	fbToken := bill["feedback_token"].(string)
	if bill["total_amount"].(float64) != 650 {
		t.Fatalf("expected bill total 650 (650+50-50), got %v", bill["total_amount"])
	}
	if bill["payment_status"] != "paid" {
		t.Fatalf("expected paid status, got %v", bill["payment_status"])
	}

	// 3. Download PDF Receipt and verify valid PDF bytes
	pdfRec := env.do(t, http.MethodGet, fmt.Sprintf("/api/bills/%d/receipt.pdf", billID), tok, nil)
	if pdfRec.Code != http.StatusOK {
		t.Fatalf("expected 200 PDF receipt, got %d: %s", pdfRec.Code, pdfRec.Body.String())
	}
	if ct := pdfRec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("expected application/pdf, got %s", ct)
	}
	pdfBody := pdfRec.Body.String()
	if !strings.HasPrefix(pdfBody, "%PDF-1.4") || !strings.Contains(pdfBody, "%%EOF") {
		t.Fatalf("invalid PDF structure")
	}
	if !strings.Contains(pdfBody, "Meenal Joshi") || !strings.Contains(pdfBody, "XXXX XXXX 5544") {
		t.Fatalf("PDF receipt missing expected client/masked aadhaar content")
	}

	// 4. Reports (Entries JSON + CSV, Summary JSON + CSV)
	repEntries := env.do(t, http.MethodGet, "/api/reports/entries?from=2026-12-01&to=2026-12-31", tok, nil)
	if repEntries.Code != http.StatusOK {
		t.Fatalf("expected 200 entries report, got %d", repEntries.Code)
	}
	repCSV := env.do(t, http.MethodGet, "/api/reports/entries?from=2026-12-01&to=2026-12-31&format=csv", tok, nil)
	if repCSV.Code != http.StatusOK || !strings.Contains(repCSV.Body.String(), "Meenal Joshi") {
		t.Fatalf("expected entries CSV containing Meenal Joshi, got %d", repCSV.Code)
	}
	repSum := env.do(t, http.MethodGet, "/api/reports/summary?mode=daily&from=2026-12-10&to=2026-12-20", tok, nil)
	if repSum.Code != http.StatusOK {
		t.Fatalf("expected 200 summary report, got %d", repSum.Code)
	}

	// 5. Public Feedback Flow using token from bill
	pubGet := env.do(t, http.MethodGet, "/api/public/feedback/"+fbToken, "", nil)
	if pubGet.Code != http.StatusOK {
		t.Fatalf("expected 200 public feedback get, got %d: %s", pubGet.Code, pubGet.Body.String())
	}
	pubMeta := decodeJSON(t, pubGet)
	if pubMeta["client_name"] != "Meenal Joshi" {
		t.Fatalf("expected prefilled client name Meenal Joshi, got %v", pubMeta["client_name"])
	}

	pubPost := env.do(t, http.MethodPost, "/api/public/feedback/"+fbToken, "", map[string]interface{}{
		"rating":          5,
		"speed_rating":    5,
		"staff_rating":    5,
		"would_recommend": true,
		"comments":        "Super quick service and clear PDF receipt!",
	})
	if pubPost.Code != http.StatusCreated {
		t.Fatalf("expected 201 public feedback submit, got %d: %s", pubPost.Code, pubPost.Body.String())
	}

	// Duplicate submission on same receipt token returns 409
	dupPost := env.do(t, http.MethodPost, "/api/public/feedback/"+fbToken, "", map[string]interface{}{
		"rating": 4,
	})
	if dupPost.Code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate feedback submit, got %d", dupPost.Code)
	}

	// Authenticated feedback list includes the submitted feedback
	fbList := env.do(t, http.MethodGet, "/api/feedback?q=Meenal", tok, nil)
	if fbList.Code != http.StatusOK {
		t.Fatalf("expected 200 feedback list, got %d", fbList.Code)
	}
	fbRes := decodeJSON(t, fbList)
	fbs := fbRes["feedbacks"].([]interface{})
	if len(fbs) != 1 {
		t.Fatalf("expected 1 feedback for Meenal, got %d", len(fbs))
	}

	// 6. Monthly summary + CSV, Center Profile update, General Feedback, Void bill & delete unbilled entry
	monthCSV := env.do(t, http.MethodGet, "/api/reports/summary?mode=monthly&year=2026&format=csv", tok, nil)
	if monthCSV.Code != http.StatusOK || !strings.Contains(monthCSV.Body.String(), "2026-12") {
		t.Fatalf("expected monthly CSV report, got %d", monthCSV.Code)
	}

	profPut := env.do(t, http.MethodPut, "/api/profile", tok, map[string]string{
		"name":           "KReport Digital Seva Kendra",
		"tagline":        "Fast KYC & Billing",
		"owner_name":     "Admin",
		"phone":          "9820011223",
		"email":          "desk@kreport.in",
		"address":        "MG Road",
		"city":           "Pune",
		"state":          "Maharashtra",
		"pincode":        "411001",
		"gst_number":     "27AABCU9603R1ZM",
		"upi_id":         "kreport@okaxis",
		"receipt_footer": "Thank you!",
	})
	if profPut.Code != http.StatusOK {
		t.Fatalf("expected 200 profile update, got %d: %s", profPut.Code, profPut.Body.String())
	}

	genFB := env.do(t, http.MethodPost, "/api/public/feedback/center", "", map[string]interface{}{
		"client_name": "Walk-in Visitor",
		"rating":      4,
		"comments":    "Good experience",
	})
	if genFB.Code != http.StatusCreated {
		t.Fatalf("expected 201 general public feedback, got %d: %s", genFB.Code, genFB.Body.String())
	}

	// Void the bill and verify linked entry can now be deleted
	voidRec := env.do(t, http.MethodPatch, fmt.Sprintf("/api/bills/%d/payment", billID), tok, map[string]string{
		"action": "void",
	})
	if voidRec.Code != http.StatusOK {
		t.Fatalf("expected 200 void bill, got %d: %s", voidRec.Code, voidRec.Body.String())
	}
	entries := batch["entries"].([]interface{})
	entID := int64(entries[0].(map[string]interface{})["id"].(float64))
	delEnt := env.do(t, http.MethodDelete, fmt.Sprintf("/api/data-entries/%d", entID), tok, nil)
	if delEnt.Code != http.StatusOK {
		t.Fatalf("expected 200 delete unlinked entry after void, got %d: %s", delEnt.Code, delEnt.Body.String())
	}

	// Duplicate Aadhaar rejected
	dupAadhar := env.do(t, http.MethodPost, "/api/clients", tok, map[string]string{
		"name":          "Duplicate Person",
		"mobile":        "9811199988",
		"aadhar_number": "998877665544",
	})
	if dupAadhar.Code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate aadhaar, got %d: %s", dupAadhar.Code, dupAadhar.Body.String())
	}

	// 7. Dashboard counters and trend graphs
	dashRec := env.do(t, http.MethodGet, "/api/dashboard?days=14", tok, nil)
	if dashRec.Code != http.StatusOK {
		t.Fatalf("expected 200 dashboard, got %d: %s", dashRec.Code, dashRec.Body.String())
	}
	dash := decodeJSON(t, dashRec)
	counters := dash["counters"].(map[string]interface{})
	if int(counters["total_clients"].(float64)) < 6 {
		t.Fatalf("expected at least 6 clients in dashboard counters, got %v", counters["total_clients"])
	}
	trend := dash["trend"].([]interface{})
	if len(trend) != 14 {
		t.Fatalf("expected 14 trend days, got %d", len(trend))
	}
}

