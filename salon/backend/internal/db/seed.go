package db

import (
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type seedService struct {
	Name        string
	Category    string
	DurationMin int
	PriceINR    float64
	Description string
}

type seedStaff struct {
	Name          string
	Phone         string
	Email         string
	Role          string
	CommissionPct float64
}

type seedCustomer struct {
	Name   string
	Phone  string
	Email  string
	Gender string
	Notes  string
}

func SeedIfEmpty(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM salons`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte("salon123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	localNow := time.Now()
	today := localNow.Format("2006-01-02")
	yesterday := localNow.AddDate(0, 0, -1).Format("2006-01-02")
	twoDaysAgo := localNow.AddDate(0, 0, -2).Format("2006-01-02")
	tomorrow := localNow.AddDate(0, 0, 1).Format("2006-01-02")
	inTwoDays := localNow.AddDate(0, 0, 2).Format("2006-01-02")
	lastMonth := localNow.AddDate(0, -1, 0).Format("2006-01-02")

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	// 1. Premium Active Salon: Luxe Aura Salon
	periodStart := now.Add(-10 * 24 * time.Hour)
	periodEnd := now.Add(20 * 24 * time.Hour)
	luxeID, err := insertSalonAndOwner(tx, salonSeedInput{
		Slug:               "luxe-aura",
		Name:               "Luxe Aura Salon & Spa",
		OwnerName:          "Ananya Deshmukh",
		Phone:              "+91 98201 44120",
		Email:              "owner@luxeaura.in",
		Address:            "14th Road, Bandra West",
		City:               "Mumbai",
		PlanCode:           "premium",
		SubscriptionStatus: "active",
		TrialStartedAt:     now.Add(-17 * 24 * time.Hour),
		TrialEndsAt:        now.Add(-10 * 24 * time.Hour),
		PeriodStart:        &periodStart,
		PeriodEnd:          &periodEnd,
		CreatedAt:          now.Add(-17 * 24 * time.Hour),
		PasswordHash:       string(passHash),
	})
	if err != nil {
		return err
	}
	_, err = tx.Exec(`
		INSERT INTO subscription_payments (salon_id, plan_code, amount_inr, payment_method, reference_id, period_start, period_end, created_at)
		VALUES (?, 'premium', 1499, 'upi', 'PAY-LUXE-001', ?, ?, ?)`,
		luxeID, FormatTime(periodStart), FormatTime(periodEnd), FormatTime(periodStart))
	if err != nil {
		return err
	}

	luxeServices, err := insertServices(tx, luxeID, []seedService{
		{"Signature Haircut & Blowdry", "Haircut", 45, 750, "Precision cut, scalp wash, and blowdry styling"},
		{"Kids & Express Trim", "Haircut", 30, 450, "Clean dry/wet trim with quick finish"},
		{"Hydra-Glow Vitamin C Facial", "Facial", 60, 1800, "Deep cleansing, exfoliation, and brightening serum mask"},
		{"Charcoal Detox Facial", "Facial", 45, 1300, "Pore-purifying activated charcoal facial"},
		{"Royal Beard Sculpt & Steam", "Grooming", 30, 500, "Hot towel steam, razor line-up, and beard oil finish"},
		{"Executive Haircut + Grooming Combo", "Grooming", 60, 1100, "Haircut, beard styling, and relaxing shoulder massage"},
	}, now)
	if err != nil {
		return err
	}

	luxeStaff, err := insertStaffList(tx, luxeID, []seedStaff{
		{"Aarav Mehta", "+91 98204 11223", "aarav@luxeaura.in", "Senior Hair Stylist", 22},
		{"Meera Kapoor", "+91 98204 22334", "meera@luxeaura.in", "Skin & Facial Specialist", 20},
		{"Rohan Verma", "+91 98204 33445", "rohan@luxeaura.in", "Master Barber & Grooming", 18},
	}, now)
	if err != nil {
		return err
	}

	luxeCustomers, err := insertCustomers(tx, luxeID, []seedCustomer{
		{"Riya Sharma", "+91 98190 55101", "riya.sharma@example.com", "Female", "Prefers sulphate-free shampoo"},
		{"Kabir Malhotra", "+91 98190 55102", "kabir.m@example.com", "Male", "Regular 3-week haircut & beard trim"},
		{"Sneha Joshi", "+91 98190 55103", "sneha.j@example.com", "Female", "Sensitive skin - gentle facial products"},
		{"Vikram Nair", "+91 98190 55104", "vikram.n@example.com", "Male", "Prefers evening slots after 5 PM"},
		{"Priya Kulkarni", "+91 98190 55105", "priya.k@example.com", "Female", "Bridal trial booked next month"},
	}, now)
	if err != nil {
		return err
	}

	// Appointments & Invoices for Luxe Aura
	a1, err := insertAppointment(tx, luxeID, luxeCustomers[0], &luxeStaff[0], today, "10:30", "11:15", 45, 750, "completed", "Requested layered framing", now, []int64{luxeServices[0]}, []seedService{
		{"Signature Haircut & Blowdry", "Haircut", 45, 750, ""},
	})
	if err != nil {
		return err
	}
	a2, err := insertAppointment(tx, luxeID, luxeCustomers[1], &luxeStaff[2], today, "12:00", "13:00", 60, 1100, "completed", "Regular grooming session", now, []int64{luxeServices[5]}, []seedService{
		{"Executive Haircut + Grooming Combo", "Grooming", 60, 1100, ""},
	})
	if err != nil {
		return err
	}
	_, err = insertAppointment(tx, luxeID, luxeCustomers[2], &luxeStaff[1], today, "15:00", "16:00", 60, 1800, "in_progress", "Pre-event facial", now, []int64{luxeServices[2]}, []seedService{
		{"Hydra-Glow Vitamin C Facial", "Facial", 60, 1800, ""},
	})
	if err != nil {
		return err
	}
	_, err = insertAppointment(tx, luxeID, luxeCustomers[3], &luxeStaff[2], today, "17:30", "18:00", 30, 500, "scheduled", "After office beard tidy", now, []int64{luxeServices[4]}, []seedService{
		{"Royal Beard Sculpt & Steam", "Grooming", 30, 500, ""},
	})
	if err != nil {
		return err
	}
	_, err = insertAppointment(tx, luxeID, luxeCustomers[4], &luxeStaff[1], tomorrow, "11:30", "12:30", 60, 1800, "scheduled", "Skin consultation + facial", now, []int64{luxeServices[2]}, []seedService{
		{"Hydra-Glow Vitamin C Facial", "Facial", 60, 1800, ""},
	})
	if err != nil {
		return err
	}
	a6, err := insertAppointment(tx, luxeID, luxeCustomers[0], &luxeStaff[1], yesterday, "14:00", "14:45", 45, 1300, "completed", "Charcoal detox session", now, []int64{luxeServices[3]}, []seedService{
		{"Charcoal Detox Facial", "Facial", 45, 1300, ""},
	})
	if err != nil {
		return err
	}
	_, err = insertAppointment(tx, luxeID, luxeCustomers[1], &luxeStaff[0], inTwoDays, "16:00", "16:45", 45, 750, "scheduled", "", now, []int64{luxeServices[0]}, []seedService{
		{"Signature Haircut & Blowdry", "Haircut", 45, 750, ""},
	})
	if err != nil {
		return err
	}

	// Invoices for Luxe Aura (today, yesterday, twoDaysAgo, lastMonth)
	if err := insertSeedInvoice(tx, luxeID, "INV-2026-0001", luxeCustomers[0], &a1, today, "paid", "upi", 0, 750, []seedInvoiceItem{
		{&luxeServices[0], &luxeStaff[0], "Signature Haircut & Blowdry", 1, 750, 22},
	}, now); err != nil {
		return err
	}
	if err := insertSeedInvoice(tx, luxeID, "INV-2026-0002", luxeCustomers[1], &a2, today, "paid", "card", 100, 1000, []seedInvoiceItem{
		{&luxeServices[5], &luxeStaff[2], "Executive Haircut + Grooming Combo", 1, 1100, 18},
	}, now); err != nil {
		return err
	}
	if err := insertSeedInvoice(tx, luxeID, "INV-2026-0003", luxeCustomers[2], nil, today, "unpaid", "", 0, 0, []seedInvoiceItem{
		{&luxeServices[2], &luxeStaff[1], "Hydra-Glow Vitamin C Facial", 1, 1800, 20},
	}, now); err != nil {
		return err
	}
	if err := insertSeedInvoice(tx, luxeID, "INV-2026-0004", luxeCustomers[0], &a6, yesterday, "paid", "upi", 0, 1300, []seedInvoiceItem{
		{&luxeServices[3], &luxeStaff[1], "Charcoal Detox Facial", 1, 1300, 20},
	}, now); err != nil {
		return err
	}
	if err := insertSeedInvoice(tx, luxeID, "INV-2026-0005", luxeCustomers[3], nil, twoDaysAgo, "paid", "cash", 0, 950, []seedInvoiceItem{
		{&luxeServices[0], &luxeStaff[0], "Signature Haircut & Blowdry", 1, 750, 22},
		{&luxeServices[4], &luxeStaff[2], "Royal Beard Sculpt & Steam", 1, 500, 18},
	}, now); err != nil {
		return err
	}
	if err := insertSeedInvoice(tx, luxeID, "INV-2026-0006", luxeCustomers[4], nil, lastMonth, "paid", "card", 0, 2550, []seedInvoiceItem{
		{&luxeServices[2], &luxeStaff[1], "Hydra-Glow Vitamin C Facial", 1, 1800, 20},
		{&luxeServices[0], &luxeStaff[0], "Signature Haircut & Blowdry", 1, 750, 22},
	}, now); err != nil {
		return err
	}

	// 2. Standard 7-Day Trial Salon: Urban Trim Studio (5 days remaining)
	urbanID, err := insertSalonAndOwner(tx, salonSeedInput{
		Slug:               "urban-trim",
		Name:               "Urban Trim Studio",
		OwnerName:          "Siddharth Rao",
		Phone:              "+91 99001 77210",
		Email:              "owner@urbantrim.in",
		Address:            "100 Feet Road, Indiranagar",
		City:               "Bengaluru",
		PlanCode:           "standard",
		SubscriptionStatus: "trialing",
		TrialStartedAt:     now.Add(-2 * 24 * time.Hour),
		TrialEndsAt:        now.Add(5 * 24 * time.Hour),
		CreatedAt:          now.Add(-2 * 24 * time.Hour),
		PasswordHash:       string(passHash),
	})
	if err != nil {
		return err
	}
	urbanServices, err := insertServices(tx, urbanID, []seedService{
		{"Urban Fade & Style", "Haircut", 40, 550, "Skin fade or classic scissor cut"},
		{"Clean-Up & De-Tan Facial", "Facial", 45, 950, "Refreshing herbal de-tan facial"},
		{"Hot Towel Shave & Trim", "Grooming", 25, 350, "Traditional straight-razor grooming"},
	}, now)
	if err != nil {
		return err
	}
	urbanCustomers, err := insertCustomers(tx, urbanID, []seedCustomer{
		{"Arjun Reddy", "+91 99002 10001", "arjun.r@example.com", "Male", "Mid skin fade"},
		{"Neha Menon", "+91 99002 10002", "neha.m@example.com", "Female", "Prefers herbal facials"},
	}, now)
	if err != nil {
		return err
	}
	ua1, err := insertAppointment(tx, urbanID, urbanCustomers[0], nil, today, "11:00", "12:05", 65, 900, "completed", "Haircut + shave", now, []int64{urbanServices[0], urbanServices[2]}, []seedService{
		{"Urban Fade & Style", "Haircut", 40, 550, ""},
		{"Hot Towel Shave & Trim", "Grooming", 25, 350, ""},
	})
	if err != nil {
		return err
	}
	_, err = insertAppointment(tx, urbanID, urbanCustomers[1], nil, today, "16:30", "17:15", 45, 950, "scheduled", "", now, []int64{urbanServices[1]}, []seedService{
		{"Clean-Up & De-Tan Facial", "Facial", 45, 950, ""},
	})
	if err != nil {
		return err
	}
	if err := insertSeedInvoice(tx, urbanID, "INV-2026-0001", urbanCustomers[0], &ua1, today, "paid", "upi", 0, 900, []seedInvoiceItem{
		{&urbanServices[0], nil, "Urban Fade & Style", 1, 550, 0},
		{&urbanServices[2], nil, "Hot Towel Shave & Trim", 1, 350, 0},
	}, now); err != nil {
		return err
	}

	// 3. Basic Active Salon: Glow & Grace Parlour (Booking + Customers)
	glowID, err := insertSalonAndOwner(tx, salonSeedInput{
		Slug:               "glow-grace",
		Name:               "Glow & Grace Parlour",
		OwnerName:          "Pooja Patwardhan",
		Phone:              "+91 97650 33112",
		Email:              "owner@glowgrace.in",
		Address:            "Lane 6, Koregaon Park",
		City:               "Pune",
		PlanCode:           "basic",
		SubscriptionStatus: "active",
		TrialStartedAt:     now.Add(-20 * 24 * time.Hour),
		TrialEndsAt:        now.Add(-13 * 24 * time.Hour),
		PeriodStart:        &periodStart,
		PeriodEnd:          &periodEnd,
		CreatedAt:          now.Add(-20 * 24 * time.Hour),
		PasswordHash:       string(passHash),
	})
	if err != nil {
		return err
	}
	_, err = tx.Exec(`
		INSERT INTO subscription_payments (salon_id, plan_code, amount_inr, payment_method, reference_id, period_start, period_end, created_at)
		VALUES (?, 'basic', 499, 'card', 'PAY-GLOW-001', ?, ?, ?)`,
		glowID, FormatTime(periodStart), FormatTime(periodEnd), FormatTime(periodStart))
	if err != nil {
		return err
	}
	glowServices, err := insertServices(tx, glowID, []seedService{
		{"Layered Cut & Wash", "Haircut", 45, 600, "Wash, cut, and natural blowdry"},
		{"Rosewater Hydrating Facial", "Facial", 50, 1100, "Soothing hydration ritual"},
		{"Eyebrow & Facial Grooming", "Grooming", 20, 250, "Threading & soothing aloe gel"},
	}, now)
	if err != nil {
		return err
	}
	glowCustomers, err := insertCustomers(tx, glowID, []seedCustomer{
		{"Aditi Gokhale", "+91 97651 88001", "aditi@example.com", "Female", "Morning preference"},
		{"Tanvi Deshpande", "+91 97651 88002", "tanvi@example.com", "Female", "Weekend regular"},
	}, now)
	if err != nil {
		return err
	}
	_, err = insertAppointment(tx, glowID, glowCustomers[0], nil, today, "11:00", "11:45", 45, 600, "scheduled", "", now, []int64{glowServices[0]}, []seedService{
		{"Layered Cut & Wash", "Haircut", 45, 600, ""},
	})
	if err != nil {
		return err
	}
	_, err = insertAppointment(tx, glowID, glowCustomers[1], nil, tomorrow, "14:00", "14:50", 50, 1100, "scheduled", "", now, []int64{glowServices[1]}, []seedService{
		{"Rosewater Hydrating Facial", "Facial", 50, 1100, ""},
	})
	if err != nil {
		return err
	}

	// 4. Trial Expired Salon: Heritage Blades (Trial ended 2 days ago)
	heritageID, err := insertSalonAndOwner(tx, salonSeedInput{
		Slug:               "heritage-blades",
		Name:               "Heritage Blades Grooming",
		OwnerName:          "Karan Khanna",
		Phone:              "+91 98110 66543",
		Email:              "owner@heritage.in",
		Address:            "Inner Circle, Connaught Place",
		City:               "New Delhi",
		PlanCode:           "premium",
		SubscriptionStatus: "trialing",
		TrialStartedAt:     now.Add(-9 * 24 * time.Hour),
		TrialEndsAt:        now.Add(-2 * 24 * time.Hour),
		CreatedAt:          now.Add(-9 * 24 * time.Hour),
		PasswordHash:       string(passHash),
	})
	if err != nil {
		return err
	}
	_, err = insertServices(tx, heritageID, []seedService{
		{"Classic Gentleman Cut", "Haircut", 40, 500, "Scissor cut and neck clean-up"},
		{"Luxury Shave & Face Massage", "Grooming", 35, 450, "Traditional hot lather shave"},
	}, now)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	return nil
}

type salonSeedInput struct {
	Slug               string
	Name               string
	OwnerName          string
	Phone              string
	Email              string
	Address            string
	City               string
	PlanCode           string
	SubscriptionStatus string
	TrialStartedAt     time.Time
	TrialEndsAt        time.Time
	PeriodStart        *time.Time
	PeriodEnd          *time.Time
	CreatedAt          time.Time
	PasswordHash       string
}

func insertSalonAndOwner(tx *sql.Tx, in salonSeedInput) (int64, error) {
	var ps, pe interface{}
	if in.PeriodStart != nil {
		ps = FormatTime(*in.PeriodStart)
	}
	if in.PeriodEnd != nil {
		pe = FormatTime(*in.PeriodEnd)
	}
	res, err := tx.Exec(`
		INSERT INTO salons (slug, name, owner_name, phone, email, address, city, plan_code, subscription_status, trial_started_at, trial_ends_at, current_period_start, current_period_end, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Slug, in.Name, in.OwnerName, in.Phone, in.Email, in.Address, in.City,
		in.PlanCode, in.SubscriptionStatus, FormatTime(in.TrialStartedAt), FormatTime(in.TrialEndsAt),
		ps, pe, FormatTime(in.CreatedAt),
	)
	if err != nil {
		return 0, err
	}
	salonID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(`
		INSERT INTO users (salon_id, name, email, password_hash, role, is_active, created_at)
		VALUES (?, ?, ?, ?, 'owner', 1, ?)`,
		salonID, in.OwnerName, in.Email, in.PasswordHash, FormatTime(in.CreatedAt),
	)
	return salonID, err
}

func insertServices(tx *sql.Tx, salonID int64, list []seedService, now time.Time) ([]int64, error) {
	ids := make([]int64, 0, len(list))
	for _, s := range list {
		res, err := tx.Exec(`
			INSERT INTO services (salon_id, name, category, duration_min, price_inr, description, is_active, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?)`,
			salonID, s.Name, s.Category, s.DurationMin, s.PriceINR, s.Description, FormatTime(now),
		)
		if err != nil {
			return nil, err
		}
		id, _ := res.LastInsertId()
		ids = append(ids, id)
	}
	return ids, nil
}

func insertStaffList(tx *sql.Tx, salonID int64, list []seedStaff, now time.Time) ([]int64, error) {
	ids := make([]int64, 0, len(list))
	for _, st := range list {
		res, err := tx.Exec(`
			INSERT INTO staff (salon_id, name, phone, email, role, commission_pct, is_active, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?)`,
			salonID, st.Name, st.Phone, st.Email, st.Role, st.CommissionPct, FormatTime(now),
		)
		if err != nil {
			return nil, err
		}
		id, _ := res.LastInsertId()
		ids = append(ids, id)
	}
	return ids, nil
}

func insertCustomers(tx *sql.Tx, salonID int64, list []seedCustomer, now time.Time) ([]int64, error) {
	ids := make([]int64, 0, len(list))
	for _, c := range list {
		res, err := tx.Exec(`
			INSERT INTO customers (salon_id, name, phone, email, gender, notes, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			salonID, c.Name, c.Phone, c.Email, c.Gender, c.Notes, FormatTime(now),
		)
		if err != nil {
			return nil, err
		}
		id, _ := res.LastInsertId()
		ids = append(ids, id)
	}
	return ids, nil
}

func insertAppointment(tx *sql.Tx, salonID, customerID int64, staffID *int64, date, start, end string, dur int, amount float64, status, notes string, now time.Time, serviceIDs []int64, meta []seedService) (int64, error) {
	res, err := tx.Exec(`
		INSERT INTO appointments (salon_id, customer_id, staff_id, appointment_date, start_time, end_time, total_duration_min, estimated_amount, status, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		salonID, customerID, staffID, date, start, end, dur, amount, status, notes, FormatTime(now),
	)
	if err != nil {
		return 0, err
	}
	apptID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, sid := range serviceIDs {
		_, err := tx.Exec(`
			INSERT INTO appointment_services (appointment_id, service_id, service_name, duration_min, price_inr)
			VALUES (?, ?, ?, ?, ?)`,
			apptID, sid, meta[i].Name, meta[i].DurationMin, meta[i].PriceINR,
		)
		if err != nil {
			return 0, err
		}
	}
	return apptID, nil
}

type seedInvoiceItem struct {
	ServiceID     *int64
	StaffID       *int64
	Description   string
	Qty           int
	UnitPrice     float64
	CommissionPct float64
}

func insertSeedInvoice(tx *sql.Tx, salonID int64, number string, customerID int64, apptID *int64, date, status, method string, discount, paid float64, items []seedInvoiceItem, now time.Time) error {
	subtotal := 0.0
	for _, it := range items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}
	total := subtotal - discount
	if total < 0 {
		total = 0
	}
	res, err := tx.Exec(`
		INSERT INTO invoices (salon_id, invoice_number, customer_id, appointment_id, invoice_date, subtotal, discount_amount, tax_pct, tax_amount, total_amount, paid_amount, payment_status, payment_method, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?, ?, ?, '', ?)`,
		salonID, number, customerID, apptID, date, subtotal, discount, total, paid, status, method, FormatTime(now),
	)
	if err != nil {
		return err
	}
	invID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	discountRatio := 1.0
	if subtotal > 0 && discount > 0 {
		discountRatio = (subtotal - discount) / subtotal
	}
	for _, it := range items {
		lineTotal := float64(it.Qty) * it.UnitPrice
		commissionAmt := (lineTotal * discountRatio) * (it.CommissionPct / 100.0)
		_, err := tx.Exec(`
			INSERT INTO invoice_items (invoice_id, service_id, staff_id, description, qty, unit_price, line_total, commission_pct, commission_amount)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			invID, it.ServiceID, it.StaffID, it.Description, it.Qty, it.UnitPrice, lineTotal, it.CommissionPct, commissionAmt,
		)
		if err != nil {
			return err
		}
	}
	return nil
}
