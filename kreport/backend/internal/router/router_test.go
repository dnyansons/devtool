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

func TestEditBillAddServicesAndChangeStatus(t *testing.T) {
	env := newTestEnv(t)
	tok := env.loginAdmin(t)

	// Create a Data Entry + Bill for client 1
	batchRec := env.do(t, http.MethodPost, "/api/data-entries/batch", tok, map[string]interface{}{
		"entry_date": "2026-12-20",
		"client_id":  1,
		"items": []map[string]interface{}{
			{
				"service_id":    1,
				"service_name":  "Aadhaar Address / Demographic Update",
				"quantity":      1,
				"unit_charges":  150,
				"extra_charges": 0,
				"reference_no":  "ACK-EDIT-ONE",
				"status":        "completed",
			},
		},
		"create_bill":    true,
		"paid_amount":    150,
		"payment_method": "upi",
		"bill_notes":     "Initial bill",
	})
	if batchRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 batch, got %d: %s", batchRec.Code, batchRec.Body.String())
	}
	batch := decodeJSON(t, batchRec)
	bill := batch["bill"].(map[string]interface{})
	billID := int64(bill["id"].(float64))
	entries := batch["entries"].([]interface{})
	entID := int64(entries[0].(map[string]interface{})["id"].(float64))

	// Edit bill: update first item, add second service, set partial payment
	editRec := env.do(t, http.MethodPut, fmt.Sprintf("/api/bills/%d", billID), tok, map[string]interface{}{
		"client_id":       1,
		"bill_date":       "2026-12-21",
		"discount_amount": 0,
		"tax_pct":         0,
		"paid_amount":     150,
		"payment_status":  "partial",
		"payment_method":  "cash",
		"notes":           "Added extra service",
		"items": []map[string]interface{}{
			{
				"entry_id":     entID,
				"service_id":   1,
				"description":  "Aadhaar Address / Demographic Update",
				"reference_no": "ACK-EDIT-TWO",
				"qty":          1,
				"unit_price":   200,
				"extra_charge": 0,
			},
			{
				"service_id":   2,
				"description":  "New PAN Card / Correction",
				"reference_no": "PAN-998",
				"qty":          1,
				"unit_price":   250,
				"extra_charge": 25,
			},
		},
	})
	if editRec.Code != http.StatusOK {
		t.Fatalf("expected 200 edit bill, got %d: %s", editRec.Code, editRec.Body.String())
	}
	edited := decodeJSON(t, editRec)["bill"].(map[string]interface{})
	if edited["total_amount"].(float64) != 475 {
		t.Fatalf("expected total 475 (200+250+25), got %v", edited["total_amount"])
	}
	if edited["paid_amount"].(float64) != 150 || edited["payment_status"] != "partial" {
		t.Fatalf("expected partial paid 150, got status=%v paid=%v", edited["payment_status"], edited["paid_amount"])
	}
	if len(edited["items"].([]interface{})) != 2 {
		t.Fatalf("expected 2 bill items, got %d", len(edited["items"].([]interface{})))
	}

	// Verify linked data entry synced to new unit_charges / total_charges / reference_no
	entList := decodeJSON(t, env.do(t, http.MethodGet, "/api/data-entries?q=ACK-EDIT-TWO", tok, nil))["entries"].([]interface{})
	if len(entList) != 1 || entList[0].(map[string]interface{})["total_charges"].(float64) != 200 {
		t.Fatalf("expected linked data_entry synced to 200 with updated ref, got %v", entList)
	}

	// Verify PDF receipt reflects new service and partial status
	pdfRec := env.do(t, http.MethodGet, fmt.Sprintf("/api/bills/%d/receipt.pdf", billID), tok, nil)
	if pdfRec.Code != http.StatusOK {
		t.Fatalf("expected 200 PDF after edit, got %d", pdfRec.Code)
	}
	pdfText := pdfRec.Body.String()
	if !strings.Contains(pdfText, "New PAN Card") || !strings.Contains(pdfText, "STATUS: PARTIAL") {
		t.Fatalf("updated PDF receipt missing added service or PARTIAL status")
	}

	// Quick status changes via PATCH /api/bills/{id}/payment: partial -> paid -> unpaid -> void -> paid
	for _, tc := range []struct {
		body       map[string]interface{}
		wantStatus string
		wantPaid   float64
	}{
		{map[string]interface{}{"payment_status": "paid", "payment_method": "upi"}, "paid", 475},
		{map[string]interface{}{"payment_status": "unpaid"}, "unpaid", 0},
		{map[string]interface{}{"payment_status": "void"}, "void", 0},
		{map[string]interface{}{"payment_status": "paid", "payment_method": "card"}, "paid", 475},
	} {
		rec := env.do(t, http.MethodPatch, fmt.Sprintf("/api/bills/%d/payment", billID), tok, tc.body)
		if rec.Code != http.StatusOK {
			t.Fatalf("status patch %v failed (%d): %s", tc.body, rec.Code, rec.Body.String())
		}
		got := decodeJSON(t, rec)["bill"].(map[string]interface{})
		if got["payment_status"] != tc.wantStatus || got["paid_amount"].(float64) != tc.wantPaid {
			t.Fatalf("expected status=%s paid=%.0f, got status=%v paid=%v", tc.wantStatus, tc.wantPaid, got["payment_status"], got["paid_amount"])
		}
	}

	// Verify entry was re-linked after unvoiding
	entAfterUnvoid := decodeJSON(t, env.do(t, http.MethodGet, "/api/data-entries?q=ACK-EDIT-TWO", tok, nil))["entries"].([]interface{})
	if len(entAfterUnvoid) != 1 || entAfterUnvoid[0].(map[string]interface{})["bill_id"] == nil {
		t.Fatalf("expected linked data_entry bill_id restored after unvoid, got %v", entAfterUnvoid)
	}

	// Remove linked entry item and add 16 custom services -> verify entry unlinked and PDF scales cleanly
	manyItems := make([]map[string]interface{}, 0, 16)
	for i := 1; i <= 16; i++ {
		manyItems = append(manyItems, map[string]interface{}{
			"description": fmt.Sprintf("Extra Filing Service #%d", i),
			"qty":         1,
			"unit_price":  50,
		})
	}
	removeLinkedRec := env.do(t, http.MethodPut, fmt.Sprintf("/api/bills/%d", billID), tok, map[string]interface{}{
		"client_id":      1,
		"payment_status": "paid",
		"payment_method": "upi",
		"items":          manyItems,
	})
	if removeLinkedRec.Code != http.StatusOK {
		t.Fatalf("expected 200 editing bill with 16 items, got %d: %s", removeLinkedRec.Code, removeLinkedRec.Body.String())
	}
	entAfterRemove := decodeJSON(t, env.do(t, http.MethodGet, "/api/data-entries?q=ACK-EDIT-TWO", tok, nil))["entries"].([]interface{})
	if len(entAfterRemove) != 1 || entAfterRemove[0].(map[string]interface{})["bill_id"] != nil {
		t.Fatalf("expected data_entry bill_id cleared when removed from bill, got %v", entAfterRemove)
	}
	pdfMany := env.do(t, http.MethodGet, fmt.Sprintf("/api/bills/%d/receipt.pdf", billID), tok, nil)
	if pdfMany.Code != http.StatusOK || !strings.Contains(pdfMany.Body.String(), "Extra Filing Service #16") {
		t.Fatalf("expected 16-item PDF receipt to contain item 16, got status %d", pdfMany.Code)
	}

	// Validation: empty items rejected, missing bill returns 404
	badEdit := env.do(t, http.MethodPut, fmt.Sprintf("/api/bills/%d", billID), tok, map[string]interface{}{
		"client_id": 1,
		"items":     []interface{}{},
	})
	if badEdit.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty items, got %d", badEdit.Code)
	}
	notFound := env.do(t, http.MethodPut, "/api/bills/999999", tok, map[string]interface{}{
		"client_id": 1,
		"items": []map[string]interface{}{
			{"description": "Test", "qty": 1, "unit_price": 100},
		},
	})
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown bill, got %d", notFound.Code)
	}
}

