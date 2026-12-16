package router_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"salon/internal/config"
	"salon/internal/db"
	"salon/internal/router"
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

	env := &testEnv{
		now: time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC),
	}
	env.handler = router.New(router.Deps{
		DB: conn,
		Config: config.Config{
			JWTSecret:     "test-secret-key",
			AllowOrigin:   "*",
			AdminEmail:    "admin@dnyansonsdesk.in",
			AdminPassword: "admin123",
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

func decodeMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode response (%d): %v | body=%s", rec.Code, err, rec.Body.String())
	}
	return m
}

func (e *testEnv) registerSalon(t *testing.T, slug, name, email, plan string) string {
	t.Helper()
	rec := e.do(t, http.MethodPost, "/api/auth/register", "", map[string]string{
		"salon_name": name,
		"salon_slug": slug,
		"owner_name": "Owner " + name,
		"phone":      "+91 9800000000",
		"email":      email,
		"password":   "secret123",
		"city":       "Mumbai",
		"plan_code":  plan,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 register for %s, got %d: %s", slug, rec.Code, rec.Body.String())
	}
	m := decodeMap(t, rec)
	sub := m["subscription"].(map[string]interface{})
	if sub["effective_status"] != "trialing" {
		t.Fatalf("expected trialing status, got %v", sub["effective_status"])
	}
	if int(sub["trial_days_remaining"].(float64)) != 7 {
		t.Fatalf("expected 7 trial days remaining, got %v", sub["trial_days_remaining"])
	}
	return m["token"].(string)
}

func TestSeparateSalonLoginAndTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	tokA := env.registerSalon(t, "salon-alpha", "Alpha Cuts", "owner@alpha.in", "premium")
	tokB := env.registerSalon(t, "salon-beta", "Beta Studio", "owner@beta.in", "premium")

	// Cross-salon login must fail even if email/password belong to another salon.
	badLogin := env.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"salon_slug": "salon-beta",
		"email":      "owner@alpha.in",
		"password":   "secret123",
	})
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for cross-salon login, got %d", badLogin.Code)
	}

	// Valid login for Alpha
	goodLogin := env.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"salon_slug": "salon-alpha",
		"email":      "owner@alpha.in",
		"password":   "secret123",
	})
	if goodLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 for salon-alpha login, got %d: %s", goodLogin.Code, goodLogin.Body.String())
	}

	// Alpha creates a customer
	custRec := env.do(t, http.MethodPost, "/api/customers", tokA, map[string]string{
		"name":  "Alpha VIP Customer",
		"phone": "9999911111",
	})
	if custRec.Code != http.StatusCreated {
		t.Fatalf("create customer failed: %d %s", custRec.Code, custRec.Body.String())
	}
	custA := decodeMap(t, custRec)
	custAID := int64(custA["id"].(float64))

	// Beta must NOT see Alpha's customer in list or detail
	listB := env.do(t, http.MethodGet, "/api/customers", tokB, nil)
	if listB.Code != http.StatusOK {
		t.Fatalf("beta customer list failed: %d", listB.Code)
	}
	custsB := decodeMap(t, listB)["customers"].([]interface{})
	if len(custsB) != 0 {
		t.Fatalf("tenant leak: beta sees %d customers", len(custsB))
	}

	detailB := env.do(t, http.MethodGet, fmt.Sprintf("/api/customers/%d", custAID), tokB, nil)
	if detailB.Code != http.StatusNotFound {
		t.Fatalf("expected 404 accessing Alpha customer from Beta, got %d", detailB.Code)
	}
}

func TestSevenDayTrialExpiryAndSubscriptionPlans(t *testing.T) {
	env := newTestEnv(t)
	tok := env.registerSalon(t, "trial-salon", "Trial Glow", "owner@trial.in", "basic")

	// During trial, Basic allows appointments/customers, blocks billing/reports/staff
	if rec := env.do(t, http.MethodGet, "/api/customers", tok, nil); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on customers during Basic trial, got %d", rec.Code)
	}
	if rec := env.do(t, http.MethodGet, "/api/invoices", tok, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on billing under Basic plan, got %d", rec.Code)
	}
	if rec := env.do(t, http.MethodGet, "/api/reports/daily", tok, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on reports under Basic plan, got %d", rec.Code)
	}
	if rec := env.do(t, http.MethodGet, "/api/staff", tok, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on staff under Basic plan, got %d", rec.Code)
	}

	// Advance clock past 7-day free trial -> must lock workspace (no unlimited free usage!)
	env.now = env.now.Add(7*24*time.Hour + time.Minute)
	relogin := env.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"salon_slug": "trial-salon",
		"email":      "owner@trial.in",
		"password":   "secret123",
	})
	if relogin.Code != http.StatusOK {
		t.Fatalf("expected login to succeed even when trial expired so salon can subscribe, got %d", relogin.Code)
	}
	reloginData := decodeMap(t, relogin)
	tok = reloginData["token"].(string)
	if reloginData["subscription"].(map[string]interface{})["effective_status"] != "expired" {
		t.Fatalf("expected effective_status expired, got %v", reloginData["subscription"])
	}

	locked := env.do(t, http.MethodGet, "/api/customers", tok, nil)
	if locked.Code != http.StatusPaymentRequired {
		t.Fatalf("expected 402 Payment Required after 7-day trial expiry, got %d: %s", locked.Code, locked.Body.String())
	}

	// Direct self-activation is blocked (Path B requires manual payment + Platform Admin verification)
	selfAct := env.do(t, http.MethodPost, "/api/subscription/activate", tok, map[string]string{
		"plan_code":      "standard",
		"payment_method": "upi",
	})
	if selfAct.Code != http.StatusForbidden {
		t.Fatalf("expected 403 blocking direct self-activation, got %d: %s", selfAct.Code, selfAct.Body.String())
	}

	// Salon pays via UPI QR / WhatsApp and submits UTR reference -> stays pending (402 locked) until Admin approves
	reqRec := env.do(t, http.MethodPost, "/api/subscription/requests", tok, map[string]string{
		"plan_code":      "standard",
		"payment_method": "upi",
		"reference_id":   "UTR402918331",
		"note":           "Paid via GPay",
	})
	if reqRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 submitting payment request, got %d: %s", reqRec.Code, reqRec.Body.String())
	}
	subReqID := int64(decodeMap(t, reqRec)["request"].(map[string]interface{})["id"].(float64))

	if stillLocked := env.do(t, http.MethodGet, "/api/customers", tok, nil); stillLocked.Code != http.StatusPaymentRequired {
		t.Fatalf("expected workspace to remain 402 while payment request is pending, got %d", stillLocked.Code)
	}

	// Platform Admin logs in and approves the manual payment request -> unlocks Standard (₹749)
	adminTok := decodeMap(t, env.do(t, http.MethodPost, "/api/admin/login", "", map[string]string{
		"email":    "admin@dnyansonsdesk.in",
		"password": "admin123",
	}))["token"].(string)

	approveRec := env.do(t, http.MethodPost, fmt.Sprintf("/api/admin/subscription-requests/%d/review", subReqID), adminTok, map[string]interface{}{
		"action": "approve",
		"days":   30,
	})
	if approveRec.Code != http.StatusOK {
		t.Fatalf("admin approve failed: %d %s", approveRec.Code, approveRec.Body.String())
	}
	trialSalonID := int64(decodeMap(t, approveRec)["salon"].(map[string]interface{})["id"].(float64))

	if rec := env.do(t, http.MethodGet, "/api/customers", tok, nil); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on customers after Standard activation, got %d", rec.Code)
	}
	if rec := env.do(t, http.MethodGet, "/api/invoices", tok, nil); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on invoices under Standard plan, got %d", rec.Code)
	}
	if rec := env.do(t, http.MethodGet, "/api/reports/daily", tok, nil); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on reports under Standard plan, got %d", rec.Code)
	}
	if rec := env.do(t, http.MethodGet, "/api/staff", tok, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on staff under Standard plan, got %d", rec.Code)
	}

	// Admin upgrades to Premium (₹1,499) via custom reference: unlocks staff
	upRec := env.do(t, http.MethodPatch, fmt.Sprintf("/api/admin/salons/%d/subscription", trialSalonID), adminTok, map[string]interface{}{
		"action":            "activate",
		"plan_code":         "premium",
		"subscription_days": 30,
		"payment_method":    "bank_transfer",
		"reference_id":      "IMPS991100",
	})
	if upRec.Code != http.StatusOK {
		t.Fatalf("admin upgrade to premium failed: %d: %s", upRec.Code, upRec.Body.String())
	}
	if rec := env.do(t, http.MethodGet, "/api/staff", tok, nil); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on staff after Premium upgrade, got %d", rec.Code)
	}
}

func TestBookingConflictBillingCommissionsAndReports(t *testing.T) {
	env := newTestEnv(t)
	tok := env.registerSalon(t, "luxe-test", "Luxe Test", "owner@luxetest.in", "premium")

	// Get starter services
	svcList := decodeMap(t, env.do(t, http.MethodGet, "/api/services", tok, nil))["services"].([]interface{})
	if len(svcList) < 1 {
		t.Fatalf("expected starter services")
	}
	svc0 := svcList[0].(map[string]interface{})
	svcID := int64(svc0["id"].(float64))

	// Create customer & staff
	cust := decodeMap(t, env.do(t, http.MethodPost, "/api/customers", tok, map[string]string{
		"name":  "Nikhil Rao",
		"phone": "9811122233",
	}))
	custID := int64(cust["id"].(float64))

	st := decodeMap(t, env.do(t, http.MethodPost, "/api/staff", tok, map[string]interface{}{
		"name":           "Kavya Stylist",
		"phone":          "9822233344",
		"role":           "Hair Stylist",
		"commission_pct": 20,
	}))
	staffID := int64(st["id"].(float64))

	today := env.now.Format("2006-01-02")
	// Book appointment at 11:00 (45 min -> 11:45)
	apptRec := env.do(t, http.MethodPost, "/api/appointments", tok, map[string]interface{}{
		"customer_id":      custID,
		"staff_id":         staffID,
		"service_ids":      []int64{svcID},
		"appointment_date": today,
		"start_time":       "11:00",
	})
	if apptRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 appointment, got %d: %s", apptRec.Code, apptRec.Body.String())
	}
	apptID := int64(decodeMap(t, apptRec)["id"].(float64))

	// Overlapping booking for same staff at 11:15 must return 409 conflict
	conflictRec := env.do(t, http.MethodPost, "/api/appointments", tok, map[string]interface{}{
		"customer_id":      custID,
		"staff_id":         staffID,
		"service_ids":      []int64{svcID},
		"appointment_date": today,
		"start_time":       "11:15",
	})
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 conflict for double-booked staff, got %d", conflictRec.Code)
	}

	// Create paid invoice for that appointment (₹500, 20% staff commission = ₹100)
	invRec := env.do(t, http.MethodPost, "/api/invoices", tok, map[string]interface{}{
		"customer_id":    custID,
		"appointment_id": apptID,
		"invoice_date":   today,
		"paid_amount":    500,
		"payment_method": "upi",
		"items": []map[string]interface{}{
			{
				"service_id":  svcID,
				"staff_id":    staffID,
				"description": "Classic Haircut & Styling",
				"qty":         1,
				"unit_price":  500,
			},
		},
	})
	if invRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 invoice, got %d: %s", invRec.Code, invRec.Body.String())
	}

	// Check commission calculation
	commRec := decodeMap(t, env.do(t, http.MethodGet, "/api/staff/commissions?from="+today+"&to="+today, tok, nil))
	if commRec["total_commission"].(float64) != 100 {
		t.Fatalf("expected total_commission 100, got %v", commRec["total_commission"])
	}

	// Check daily report reflects ₹500 paid sales
	rep := decodeMap(t, env.do(t, http.MethodGet, "/api/reports/daily?from="+today+"&to="+today, tok, nil))
	summary := rep["summary"].(map[string]interface{})
	if summary["paid_inr"].(float64) != 500 {
		t.Fatalf("expected paid_inr 500 in daily report, got %v", summary["paid_inr"])
	}
}

func TestSalonProfileAdditionalInfoAndLogoUpdate(t *testing.T) {
	env := newTestEnv(t)
	tok := env.registerSalon(t, "velvet-rose", "Velvet Rose", "owner@velvetrose.in", "standard")

	// Tiny valid 1x1 PNG data URI
	pngLogo := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

	// Reject SVG data URI for XSS safety
	badLogoRec := env.do(t, http.MethodPost, "/api/profile/logo", tok, map[string]string{
		"logo_url": "data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=",
	})
	if badLogoRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for svg logo, got %d", badLogoRec.Code)
	}

	// Upload valid PNG logo
	logoRec := env.do(t, http.MethodPost, "/api/profile/logo", tok, map[string]string{
		"logo_url": pngLogo,
	})
	if logoRec.Code != http.StatusOK {
		t.Fatalf("expected 200 logo upload, got %d: %s", logoRec.Code, logoRec.Body.String())
	}

	// Update owner profile, password, and additional salon details
	updRec := env.do(t, http.MethodPut, "/api/profile", tok, map[string]interface{}{
		"user_name":        "Neha Kapoor",
		"user_email":       "neha@velvetrose.in",
		"current_password": "secret123",
		"new_password":     "newpass456",
		"salon_name":       "Velvet Rose Luxury Studio",
		"owner_name":       "Neha Kapoor",
		"phone":            "+91 98200 12345",
		"email":            "hello@velvetrose.in",
		"address":          "22 Linking Road, Bandra",
		"city":             "Mumbai",
		"state":            "Maharashtra",
		"pincode":          "400050",
		"tagline":          "Precision Cuts & Botanical Facials",
		"gst_number":       "27aabcu9603r1zm",
		"opening_hours":    "Tue–Sun • 10:00 AM – 8:30 PM",
		"website":          "https://velvetrose.in",
		"instagram":        "@velvetrose.mumbai",
		"about":            "Boutique unisex hair & skincare studio in Bandra.",
		"upi_id":           "velvetrose@okaxis",
	})
	if updRec.Code != http.StatusOK {
		t.Fatalf("expected 200 profile update, got %d: %s", updRec.Code, updRec.Body.String())
	}
	upd := decodeMap(t, updRec)
	salon := upd["salon"].(map[string]interface{})
	if salon["gst_number"] != "27AABCU9603R1ZM" || salon["logo_url"] != pngLogo || salon["tagline"] != "Precision Cuts & Botanical Facials" || salon["upi_id"] != "velvetrose@okaxis" {
		t.Fatalf("unexpected updated salon fields: %v", salon)
	}

	// Public lookup reflects new name, tagline, and logo for branded portal login
	pub := decodeMap(t, env.do(t, http.MethodGet, "/api/public/salon/velvet-rose", "", nil))
	if pub["logo_url"] != pngLogo || pub["name"] != "Velvet Rose Luxury Studio" {
		t.Fatalf("public salon lookup missing updated logo/name: %v", pub)
	}

	// Login works with updated user email + new password
	relogin := env.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"salon_slug": "velvet-rose",
		"email":      "neha@velvetrose.in",
		"password":   "newpass456",
	})
	if relogin.Code != http.StatusOK {
		t.Fatalf("expected 200 login with updated email & password, got %d: %s", relogin.Code, relogin.Body.String())
	}

	// Clear logo
	delRec := env.do(t, http.MethodDelete, "/api/profile/logo", tok, nil)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 delete logo, got %d", delRec.Code)
	}
	if decodeMap(t, delRec)["salon"].(map[string]interface{})["logo_url"] != "" {
		t.Fatalf("expected empty logo_url after delete")
	}
}

func TestDynamicServiceCategories(t *testing.T) {
	env := newTestEnv(t)
	tokA := env.registerSalon(t, "cat-salon-a", "Salon Cat A", "owner@cata.in", "basic")
	tokB := env.registerSalon(t, "cat-salon-b", "Salon Cat B", "owner@catb.in", "basic")

	// Default starter categories
	catRec := env.do(t, http.MethodGet, "/api/service-categories", tokA, nil)
	if catRec.Code != http.StatusOK {
		t.Fatalf("expected 200 categories, got %d", catRec.Code)
	}
	cats := decodeMap(t, catRec)["categories"].([]interface{})
	if len(cats) != 3 {
		t.Fatalf("expected 3 starter categories, got %d", len(cats))
	}

	// Create custom category
	newCatRec := env.do(t, http.MethodPost, "/api/service-categories", tokA, map[string]string{"name": "Spa & Massage"})
	if newCatRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 create category, got %d: %s", newCatRec.Code, newCatRec.Body.String())
	}
	newCatID := int64(decodeMap(t, newCatRec)["id"].(float64))

	// Duplicate check (case-insensitive)
	dupRec := env.do(t, http.MethodPost, "/api/service-categories", tokA, map[string]string{"name": "spa & massage"})
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate category, got %d", dupRec.Code)
	}

	// Create service in custom category
	svcRec := env.do(t, http.MethodPost, "/api/services", tokA, map[string]interface{}{
		"name":         "Aromatherapy Head Massage",
		"category":     "Spa & Massage",
		"duration_min": 45,
		"price_inr":    950,
	})
	if svcRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 create service in custom category, got %d: %s", svcRec.Code, svcRec.Body.String())
	}

	// Create service with inline brand-new category
	svcInline := env.do(t, http.MethodPost, "/api/services", tokA, map[string]interface{}{
		"name":         "Bridal HD Makeup",
		"category":     "Bridal Makeup",
		"duration_min": 120,
		"price_inr":    12000,
	})
	if svcInline.Code != http.StatusCreated {
		t.Fatalf("expected 201 inline category service, got %d: %s", svcInline.Code, svcInline.Body.String())
	}

	// Salon B must NOT see Salon A's custom categories
	catsB := decodeMap(t, env.do(t, http.MethodGet, "/api/service-categories", tokB, nil))["categories"].([]interface{})
	if len(catsB) != 3 {
		t.Fatalf("expected Salon B to still have only 3 starter categories, got %d", len(catsB))
	}

	// Deleting category that has services should return 409
	delInUse := env.do(t, http.MethodDelete, fmt.Sprintf("/api/service-categories/%d", newCatID), tokA, nil)
	if delInUse.Code != http.StatusConflict {
		t.Fatalf("expected 409 deleting category in use, got %d", delInUse.Code)
	}

	// Rename category updates associated services too
	renRec := env.do(t, http.MethodPut, fmt.Sprintf("/api/service-categories/%d", newCatID), tokA, map[string]string{"name": "Head & Body Spa"})
	if renRec.Code != http.StatusOK {
		t.Fatalf("expected 200 rename category, got %d: %s", renRec.Code, renRec.Body.String())
	}

	// Empty category can be deleted cleanly
	emptyCat := decodeMap(t, env.do(t, http.MethodPost, "/api/service-categories", tokA, map[string]string{"name": "Nail Art"}))
	emptyID := int64(emptyCat["id"].(float64))
	delOK := env.do(t, http.MethodDelete, fmt.Sprintf("/api/service-categories/%d", emptyID), tokA, nil)
	if delOK.Code != http.StatusOK {
		t.Fatalf("expected 200 delete empty category, got %d", delOK.Code)
	}
}

func TestPlatformAdminPanel(t *testing.T) {
	env := newTestEnv(t)
	salonTok := env.registerSalon(t, "tenant-one", "Tenant One", "owner@tenantone.in", "basic")

	// Regular salon token must NOT access platform admin endpoints
	if rec := env.do(t, http.MethodGet, "/api/admin/salons", salonTok, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when salon token accesses admin API, got %d", rec.Code)
	}

	// Admin login
	loginRec := env.do(t, http.MethodPost, "/api/admin/login", "", map[string]string{
		"email":    "admin@dnyansonsdesk.in",
		"password": "admin123",
	})
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 admin login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}
	adminTok := decodeMap(t, loginRec)["token"].(string)

	// Admin token must NOT be accepted on tenant salon routes
	if rec := env.do(t, http.MethodGet, "/api/customers", adminTok, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when admin token hits tenant endpoint, got %d", rec.Code)
	}

	// Admin onboards a new active Standard salon
	createRec := env.do(t, http.MethodPost, "/api/admin/salons", adminTok, map[string]string{
		"salon_name": "Admin Created Studio",
		"salon_slug": "admin-studio",
		"owner_name": "Vikram Admin",
		"phone":      "+91 98111 22334",
		"email":      "vikram@adminstudio.in",
		"password":   "pass1234",
		"city":       "Pune",
		"plan_code":  "standard",
		"start_mode": "active",
	})
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 admin create salon, got %d: %s", createRec.Code, createRec.Body.String())
	}
	created := decodeMap(t, createRec)
	salonObj := created["salon"].(map[string]interface{})
	salonID := int64(salonObj["id"].(float64))

	// List salons & check MRR reflects ₹749 active salon
	listRec := decodeMap(t, env.do(t, http.MethodGet, "/api/admin/salons", adminTok, nil))
	ov := listRec["overview"].(map[string]interface{})
	if int(ov["total_salons"].(float64)) != 2 || int(ov["mrr_inr"].(float64)) != 749 {
		t.Fatalf("unexpected overview stats: %v", ov)
	}

	// Admin expires the salon -> salon owner gets 402
	expRec := env.do(t, http.MethodPatch, fmt.Sprintf("/api/admin/salons/%d/subscription", salonID), adminTok, map[string]interface{}{
		"action": "expire",
	})
	if expRec.Code != http.StatusOK {
		t.Fatalf("expected 200 expire salon, got %d", expRec.Code)
	}
	ownerLogin := decodeMap(t, env.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"salon_slug": "admin-studio",
		"email":      "vikram@adminstudio.in",
		"password":   "pass1234",
	}))
	if ownerLogin["subscription"].(map[string]interface{})["effective_status"] != "expired" {
		t.Fatalf("expected expired status after admin expire")
	}

	// Admin upgrades to Premium + activates 30 days + resets owner password
	actRec := env.do(t, http.MethodPatch, fmt.Sprintf("/api/admin/salons/%d/subscription", salonID), adminTok, map[string]interface{}{
		"action":    "activate",
		"plan_code": "premium",
	})
	if actRec.Code != http.StatusOK {
		t.Fatalf("expected 200 activate premium, got %d", actRec.Code)
	}
	updRec := env.do(t, http.MethodPatch, fmt.Sprintf("/api/admin/salons/%d", salonID), adminTok, map[string]string{
		"new_password": "resetpass789",
	})
	if updRec.Code != http.StatusOK {
		t.Fatalf("expected 200 admin password reset, got %d", updRec.Code)
	}
	relogin := env.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"salon_slug": "admin-studio",
		"email":      "vikram@adminstudio.in",
		"password":   "resetpass789",
	})
	if relogin.Code != http.StatusOK {
		t.Fatalf("expected 200 login with reset password, got %d", relogin.Code)
	}

	// Admin payment report reflects both active Standard (₹749) and upgraded Premium (₹1,499) payments
	if rec := env.do(t, http.MethodGet, "/api/admin/reports/payments", salonTok, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when salon token accesses admin payment report, got %d", rec.Code)
	}
	repRec := env.do(t, http.MethodGet, "/api/admin/reports/payments", adminTok, nil)
	if repRec.Code != http.StatusOK {
		t.Fatalf("expected 200 admin payment report, got %d: %s", repRec.Code, repRec.Body.String())
	}
	rep := decodeMap(t, repRec)
	repSum := rep["summary"].(map[string]interface{})
	if int(repSum["total_transactions"].(float64)) != 2 || int(repSum["total_collected_inr"].(float64)) != 2248 {
		t.Fatalf("expected 2 transactions and 2248 INR collected, got %v", repSum)
	}
	csvRec := env.do(t, http.MethodGet, "/api/admin/reports/payments?format=csv", adminTok, nil)
	if csvRec.Code != http.StatusOK || !bytes.Contains(csvRec.Body.Bytes(), []byte("admin-studio")) {
		t.Fatalf("expected 200 CSV export containing admin-studio, got %d", csvRec.Code)
	}

	// Admin saves collection UPI & bank settings -> visible to salons in GET /api/subscription
	setRec := env.do(t, http.MethodPut, "/api/admin/settings", adminTok, map[string]string{
		"upi_id":       "dnyansons@okicici",
		"upi_name":     "DnyansonsDesk SaaS",
		"bank_details": "HDFC Bank • A/C 1234 • IFSC HDFC0001",
	})
	if setRec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating admin collection settings, got %d: %s", setRec.Code, setRec.Body.String())
	}
	subView := decodeMap(t, env.do(t, http.MethodGet, "/api/subscription", salonTok, nil))
	if col, ok := subView["collection"].(map[string]interface{}); !ok || col["upi_id"] != "dnyansons@okicici" {
		t.Fatalf("expected salon subscription view to return configured collection UPI, got %v", subView["collection"])
	}

	// Salon submits a bogus claim -> Admin rejects it without activating
	badReq := env.do(t, http.MethodPost, "/api/subscription/requests", salonTok, map[string]string{
		"plan_code":      "premium",
		"payment_method": "upi",
		"reference_id":   "FAKE9999",
	})
	if badReq.Code != http.StatusCreated {
		t.Fatalf("expected 201 submitting request, got %d", badReq.Code)
	}
	badID := int64(decodeMap(t, badReq)["request"].(map[string]interface{})["id"].(float64))
	rejRec := env.do(t, http.MethodPost, fmt.Sprintf("/api/admin/subscription-requests/%d/review", badID), adminTok, map[string]string{
		"action":     "reject",
		"admin_note": "UTR not found in bank statement",
	})
	if rejRec.Code != http.StatusOK {
		t.Fatalf("expected 200 rejecting request, got %d", rejRec.Code)
	}

	// Admin deletes salon cleanly
	delRec := env.do(t, http.MethodDelete, fmt.Sprintf("/api/admin/salons/%d", salonID), adminTok, nil)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 delete salon, got %d: %s", delRec.Code, delRec.Body.String())
	}
}
