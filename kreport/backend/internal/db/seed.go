package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func RandomToken(bytesLen int) string {
	b := make([]byte, bytesLen)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func SeedIfEmpty(conn *sql.DB) error {
	var userCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return err
	}
	if userCount > 0 {
		return nil
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte("kreport123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	ts := FormatTime(now)
	localNow := time.Now()
	today := localNow.Format("2006-01-02")
	yesterday := localNow.AddDate(0, 0, -1).Format("2006-01-02")
	twoDaysAgo := localNow.AddDate(0, 0, -2).Format("2006-01-02")
	fourDaysAgo := localNow.AddDate(0, 0, -4).Format("2006-01-02")

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`
		INSERT INTO users (name, email, mobile, password_hash, role, is_active, created_at)
		VALUES
			('Center Admin', 'admin@kreport.in', '9820011223', ?, 'admin', 1, ?),
			('Desk Operator', 'operator@kreport.in', '9820022334', ?, 'operator', 1, ?)`,
		string(passHash), ts, string(passHash), ts,
	); err != nil {
		return err
	}

	servicesSeed := []struct {
		code, name, cat, turnaround, desc string
		charges, gst                      float64
	}{
		{"SRV-01", "Aadhaar Address / Demographic Update", "Identity & KYC", "5-7 Days", "Online/biometric demographic update form & document upload", 150, 0},
		{"SRV-02", "New PAN Card / Correction", "Identity & KYC", "7-10 Days", "NSDL/UTIITSL PAN application with document verification", 250, 0},
		{"SRV-03", "Income Certificate Assistance", "Certificates", "7 Days", "Tehsil portal filing, affidavit prep & tracking", 300, 0},
		{"SRV-04", "Domicile & Nationality Certificate", "Certificates", "10 Days", "Complete document compilation & online submission", 400, 0},
		{"SRV-05", "Income Tax Return (ITR-1) Filing", "Tax & Compliance", "1-2 Days", "Salaried/individual ITR computation and e-verification", 800, 18},
		{"SRV-06", "Udyam MSME Registration", "Tax & Compliance", "Same Day", "Official Udyam registration certificate generation", 500, 18},
		{"SRV-07", "Passport Seva Appointment & Form", "Documentation", "Same Day", "Form filing, fee challan & slot booking assistance", 450, 0},
		{"SRV-08", "Notary Affidavit & Print Pack", "Documentation", "Same Day", "Drafting, stamp paper guidance, scanning & laminated print", 200, 0},
	}
	serviceIDs := make([]int64, 0, len(servicesSeed))
	for _, s := range servicesSeed {
		res, err := tx.Exec(`
			INSERT INTO services (service_code, name, category, charges, gst_pct, turnaround_days, description, is_active, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)`,
			s.code, s.name, s.cat, s.charges, s.gst, s.turnaround, s.desc, ts,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		serviceIDs = append(serviceIDs, id)
	}

	clientsSeed := []struct {
		code, name, mobile, alt, email, aadhar, pan, dob, gender, guardian, occ, addr, city, state, pin, ref, notes string
	}{
		{"CL-0001", "Rajeshwari Kulkarni", "9823011201", "9823011200", "rajeshwari.k@example.com", "451289341201", "ABCPK1234F", "1991-04-12", "Female", "Suresh Kulkarni", "Teacher", "Flat 302, Sai Residency, Kothrud", "Pune", "Maharashtra", "411038", "Walk-in", "Verified original Aadhaar & electricity bill"},
		{"CL-0002", "Pranav Deshmukh", "9823011202", "", "pranav.d@example.com", "562390452312", "DEFPB5678M", "1988-09-23", "Male", "Vilas Deshmukh", "Small Business Owner", "Shop 12, Shastri Nagar", "Pune", "Maharashtra", "411006", "Referral", "Needs MSME & ITR yearly filing"},
		{"CL-0003", "Sneha Jadhav", "9823011203", "9765011203", "sneha.jadhav@example.com", "673401563423", "GHIPS9012K", "1999-01-17", "Female", "Ramesh Jadhav", "Student", "Plot 45, Shivaji Colony", "Satara", "Maharashtra", "415001", "Walk-in", "Applied for domicile & scholarship income cert"},
		{"CL-0004", "Mohammed Irfan Shaikh", "9823011204", "", "irfan.shaikh@example.com", "784512674534", "JKLPS3456L", "1984-11-05", "Male", "Abdul Shaikh", "IT Consultant", "B-14, Camp Area, MG Road", "Pune", "Maharashtra", "411001", "Google Maps", "Passport renewal + PAN link check"},
		{"CL-0005", "Anita Sharma", "9823011205", "", "anita.sharma@example.com", "895623785645", "", "1994-06-29", "Female", "Mahesh Sharma", "Homemaker", "22, Tilak Road, Sadashiv Peth", "Pune", "Maharashtra", "411030", "Walk-in", "Aadhaar address update after marriage"},
	}
	clientIDs := make([]int64, 0, len(clientsSeed))
	for _, c := range clientsSeed {
		res, err := tx.Exec(`
			INSERT INTO clients (
				client_code, name, mobile, alt_mobile, email, aadhar_number, pan_number,
				dob, gender, guardian_name, occupation, address, city, state, pincode,
				reference_by, notes, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c.code, c.name, c.mobile, c.alt, c.email, c.aadhar, c.pan,
			c.dob, c.gender, c.guardian, c.occ, c.addr, c.city, c.state, c.pin,
			c.ref, c.notes, ts, ts,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		clientIDs = append(clientIDs, id)
	}

	// Create 4 realistic bills + linked data entries
	type seedBillDef struct {
		billNo   string
		clientIx int
		date     string
		serviceIxs []int
		discount float64
		taxPct   float64
		paidPct  float64
		method   string
		status   string
		refBase  string
		remarks  string
	}
	billDefs := []seedBillDef{
		{"KR-2026-0001", 0, fourDaysAgo, []int{0, 7}, 0, 0, 1.0, "upi", "delivered", "ACK-99401", "Docs verified and delivered"},
		{"KR-2026-0002", 1, twoDaysAgo, []int{4, 5}, 100, 18, 1.0, "bank_transfer", "completed", "ITR-44812", "MSME cert & ITR filed"},
		{"KR-2026-0003", 2, yesterday, []int{2, 3}, 0, 0, 0.5, "cash", "in_progress", "Maha-77310", "50% advance paid, pending tehsil approval"},
		{"KR-2026-0004", 3, today, []int{6}, 0, 0, 1.0, "upi", "completed", "PSK-55109", "Appointment booked for 24th"},
	}

	entryCounter := 1
	billIDs := make([]int64, 0, len(billDefs))
	billTokens := make([]string, 0, len(billDefs))

	for _, bd := range billDefs {
		var subtotal float64
		for _, six := range bd.serviceIxs {
			subtotal += servicesSeed[six].charges
		}
		afterDisc := subtotal - bd.discount
		if afterDisc < 0 {
			afterDisc = 0
		}
		taxAmt := afterDisc * bd.taxPct / 100.0
		total := afterDisc + taxAmt
		paid := total * bd.paidPct
		pStatus := "unpaid"
		if paid >= total-0.01 {
			pStatus = "paid"
		} else if paid > 0 {
			pStatus = "partial"
		}
		tok := RandomToken(12)
		res, err := tx.Exec(`
			INSERT INTO bills (
				bill_number, client_id, bill_date, subtotal, discount_amount, tax_pct, tax_amount,
				total_amount, paid_amount, payment_status, payment_method, feedback_token, notes, created_by, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'Center Admin', ?)`,
			bd.billNo, clientIDs[bd.clientIx], bd.date, subtotal, bd.discount, bd.taxPct, taxAmt,
			total, paid, pStatus, bd.method, tok, bd.remarks, ts,
		)
		if err != nil {
			return err
		}
		billID, _ := res.LastInsertId()
		billIDs = append(billIDs, billID)
		billTokens = append(billTokens, tok)

		for idx, six := range bd.serviceIxs {
			s := servicesSeed[six]
			entNo := fmt.Sprintf("ENT-2026-%04d", entryCounter)
			entryCounter++
			refNo := fmt.Sprintf("%s-%d", bd.refBase, idx+1)
			eRes, err := tx.Exec(`
				INSERT INTO data_entries (
					entry_number, entry_date, client_id, service_id, service_name, quantity,
					unit_charges, extra_charges, total_charges, reference_no, status, remarks,
					bill_id, created_by, created_at, updated_at
				) VALUES (?, ?, ?, ?, ?, 1, ?, 0, ?, ?, ?, ?, ?, 'Center Admin', ?, ?)`,
				entNo, bd.date, clientIDs[bd.clientIx], serviceIDs[six], s.name,
				s.charges, s.charges, refNo, bd.status, bd.remarks,
				billID, ts, ts,
			)
			if err != nil {
				return err
			}
			entID, _ := eRes.LastInsertId()
			if _, err := tx.Exec(`
				INSERT INTO bill_items (bill_id, entry_id, service_id, description, reference_no, qty, unit_price, extra_charge, line_total)
				VALUES (?, ?, ?, ?, ?, 1, ?, 0, ?)`,
				billID, entID, serviceIDs[six], s.name, refNo, s.charges, s.charges,
			); err != nil {
				return err
			}
		}

		if _, err := tx.Exec(`
			INSERT INTO feedback_links (token, client_id, bill_id, service_name, submitted, created_at)
			VALUES (?, ?, ?, ?, 0, ?)`,
			tok, clientIDs[bd.clientIx], billID, servicesSeed[bd.serviceIxs[0]].name, ts,
		); err != nil {
			return err
		}
	}

	// Add 1 pending unbilled entry for Anita Sharma (today)
	if _, err := tx.Exec(`
		INSERT INTO data_entries (
			entry_number, entry_date, client_id, service_id, service_name, quantity,
			unit_charges, extra_charges, total_charges, reference_no, status, remarks,
			bill_id, created_by, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, 1, ?, 50, ?, 'AAD-22019', 'pending', 'Marriage certificate copy pending scan', NULL, 'Desk Operator', ?, ?)`,
		fmt.Sprintf("ENT-2026-%04d", entryCounter), today, clientIDs[4], serviceIDs[0], servicesSeed[0].name,
		servicesSeed[0].charges, servicesSeed[0].charges+50, ts, ts,
	); err != nil {
		return err
	}

	// Seed 2 client feedbacks (marking first two feedback links submitted)
	if _, err := tx.Exec(`
		INSERT INTO feedbacks (
			client_id, bill_id, feedback_token, client_name, client_mobile, service_name,
			rating, speed_rating, staff_rating, would_recommend, comments, source, status, created_at
		) VALUES
			(?, ?, ?, 'Rajeshwari Kulkarni', '9823011201', 'Aadhaar Address / Demographic Update', 5, 5, 5, 1, 'Very fast data entry and instant receipt print. Staff explained required documents clearly.', 'link', 'published', ?),
			(?, ?, ?, 'Pranav Deshmukh', '9823011202', 'Income Tax Return (ITR-1) Filing', 5, 4, 5, 1, 'Clean billing with GST invoice and smooth MSME + ITR filing experience.', 'counter', 'published', ?)`,
		clientIDs[0], billIDs[0], billTokens[0], ts,
		clientIDs[1], billIDs[1], billTokens[1], ts,
	); err != nil {
		return err
	}
	_, _ = tx.Exec(`UPDATE feedback_links SET submitted = 1 WHERE token IN (?, ?)`, billTokens[0], billTokens[1])

	return tx.Commit()
}
