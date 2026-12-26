package pdf

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"kreport/internal/models"
)

// BuildReceiptPDF generates a standalone A4 PDF 1.4 receipt using built-in Type1 Helvetica fonts.
func BuildReceiptPDF(bill models.Bill, center models.CenterProfile) []byte {
	var stream bytes.Buffer

	const (
		pageW = 595.0
		pageH = 842.0
		left  = 40.0
		right = 555.0
		width = right - left
	)

	// Helpers to draw into PDF content stream
	setFill := func(r, g, b float64) {
		fmt.Fprintf(&stream, "%.3f %.3f %.3f rg\n", r, g, b)
	}
	setStroke := func(r, g, b float64) {
		fmt.Fprintf(&stream, "%.3f %.3f %.3f RG\n", r, g, b)
	}
	drawRect := func(x, y, w, h float64, fill, stroke bool) {
		fmt.Fprintf(&stream, "%.2f %.2f %.2f %.2f re ", x, y, w, h)
		switch {
		case fill && stroke:
			stream.WriteString("B\n")
		case fill:
			stream.WriteString("f\n")
		default:
			stream.WriteString("S\n")
		}
	}
	drawLine := func(x1, y1, x2, y2 float64) {
		fmt.Fprintf(&stream, "%.2f %.2f m %.2f %.2f l S\n", x1, y1, x2, y2)
	}
	drawText := func(x, y float64, font string, size float64, text string) {
		fmt.Fprintf(&stream, "BT /%s %.2f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, x, y, escapePDFText(text))
	}
	drawRightText := func(rightX, y float64, font string, size float64, text string) {
		estW := estimateTextWidth(text, font, size)
		drawText(rightX-estW, y, font, size, text)
	}

	// Outer page frame
	setStroke(0.84, 0.88, 0.94)
	fmt.Fprintf(&stream, "0.8 w\n")
	drawRect(left, 42, width, pageH-84, false, true)

	// Header banner
	setFill(0.06, 0.09, 0.16)
	drawRect(left, pageH-148, width, 106, true, false)

	setFill(1, 1, 1)
	centerName := strings.TrimSpace(center.Name)
	if centerName == "" {
		centerName = "KReport Service Kendra"
	}
	drawText(left+20, pageH-72, "F2", 18, truncateText(centerName, 44))
	if center.Tagline != "" {
		setFill(0.75, 0.82, 0.94)
		drawText(left+20, pageH-90, "F1", 9.5, truncateText(center.Tagline, 64))
	}

	addrLine := joinNonEmpty([]string{center.Address, center.City, center.State, center.Pincode}, ", ")
	setFill(0.85, 0.89, 0.96)
	if addrLine != "" {
		drawText(left+20, pageH-107, "F1", 9, truncateText(addrLine, 70))
	}
	contactLine := joinNonEmpty([]string{center.Phone, center.Email}, " | ")
	if contactLine != "" {
		drawText(left+20, pageH-121, "F1", 9, truncateText(contactLine, 70))
	}
	if center.GSTNumber != "" {
		drawText(left+20, pageH-135, "F1", 8.5, "GSTIN: "+center.GSTNumber)
	}

	// Right side receipt badge
	setFill(0.85, 0.91, 1.0)
	drawRightText(right-20, pageH-70, "F2", 14, "PAYMENT RECEIPT")
	setFill(1, 1, 1)
	drawRightText(right-20, pageH-90, "F3", 11, bill.BillNumber)
	setFill(0.82, 0.87, 0.95)
	drawRightText(right-20, pageH-107, "F1", 9.5, "Date: "+bill.BillDate)
	drawRightText(right-20, pageH-123, "F2", 9.5, "STATUS: "+strings.ToUpper(bill.PaymentStatus))

	// Client & Bill Info Box
	y := pageH - 168
	setFill(0.97, 0.98, 1.0)
	setStroke(0.86, 0.89, 0.94)
	drawRect(left+14, y-88, width-28, 88, true, true)

	setFill(0.35, 0.42, 0.54)
	drawText(left+26, y-18, "F2", 8.5, "CLIENT DETAILS")
	drawText(left+320, y-18, "F2", 8.5, "BILLING INFO")

	setFill(0.08, 0.12, 0.2)
	drawText(left+26, y-35, "F2", 11.5, truncateText(bill.ClientName, 40))
	setFill(0.25, 0.32, 0.42)
	drawText(left+26, y-50, "F1", 9.5, "Mobile: "+valueOrDash(bill.ClientMobile))
	if bill.ClientEmail != "" {
		drawText(left+170, y-50, "F1", 9.5, "Email: "+truncateText(bill.ClientEmail, 24))
	}
	if bill.ClientAadhar != "" {
		drawText(left+26, y-64, "F1", 9.5, "Aadhaar: "+maskAadhaar(bill.ClientAadhar))
	}
	if bill.ClientAddress != "" {
		drawText(left+26, y-78, "F1", 9, "Address: "+truncateText(bill.ClientAddress, 55))
	}

	payMode := strings.ToUpper(strings.ReplaceAll(bill.PaymentMethod, "_", " "))
	if payMode == "" {
		payMode = "PENDING"
	}
	setFill(0.25, 0.32, 0.42)
	drawText(left+320, y-35, "F1", 9.5, "Client Code: "+valueOrDash(bill.ClientCode))
	drawText(left+320, y-50, "F1", 9.5, "Payment Mode: "+payMode)
	if bill.CreatedBy != "" {
		drawText(left+320, y-64, "F1", 9.5, "Issued By: "+truncateText(bill.CreatedBy, 24))
	}

	// Items table header
	y -= 108
	setFill(0.93, 0.95, 0.99)
	setStroke(0.82, 0.86, 0.92)
	drawRect(left+14, y-22, width-28, 22, true, true)

	setFill(0.15, 0.22, 0.34)
	drawText(left+22, y-15, "F2", 9, "#")
	drawText(left+42, y-15, "F2", 9, "SERVICE / DESCRIPTION")
	drawText(left+275, y-15, "F2", 9, "REF NO.")
	drawRightText(left+372, y-15, "F2", 9, "QTY")
	drawRightText(left+442, y-15, "F2", 9, "RATE")
	drawRightText(right-24, y-15, "F2", 9, "AMOUNT")

	y -= 22
	items := bill.Items
	extraOverflow := 0
	if len(items) > 19 {
		extraOverflow = len(items) - 18
		items = items[:18]
	}

	rowH := 24.0
	itemFont := 9.5
	if len(items) > 13 {
		avail := 312.0
		if extraOverflow > 0 {
			avail -= 16.0
		}
		rowH = math.Floor(avail / float64(len(items)))
		if rowH < 16.0 {
			rowH = 16.0
		}
		itemFont = 8.5
	}
	textDrop := rowH * 0.67

	for idx, it := range items {
		if idx%2 == 1 {
			setFill(0.985, 0.99, 1.0)
			drawRect(left+14, y-rowH, width-28, rowH, true, false)
		}
		setStroke(0.90, 0.93, 0.96)
		drawLine(left+14, y-rowH, right-14, y-rowH)

		setFill(0.1, 0.14, 0.22)
		drawText(left+22, y-textDrop, "F1", itemFont, fmt.Sprintf("%d", idx+1))
		drawText(left+42, y-textDrop, "F1", itemFont, truncateText(it.Description, 42))
		setFill(0.35, 0.42, 0.52)
		drawText(left+275, y-textDrop, "F3", itemFont-1, truncateText(valueOrDash(it.ReferenceNo), 15))
		setFill(0.1, 0.14, 0.22)
		drawRightText(left+372, y-textDrop, "F3", itemFont, fmt.Sprintf("%d", it.Qty))
		rate := it.UnitPrice + it.ExtraCharge
		drawRightText(left+442, y-textDrop, "F3", itemFont, formatMoneyASCII(rate))
		drawRightText(right-24, y-textDrop, "F2", itemFont, formatMoneyASCII(it.LineTotal))

		y -= rowH
	}
	if extraOverflow > 0 {
		setFill(0.35, 0.42, 0.52)
		drawText(left+42, y-12, "F1", 8.5, fmt.Sprintf("...and %d more item(s) included in total", extraOverflow))
		y -= 16
	}

	// Totals summary block on right
	y -= 18
	boxX := right - 220
	boxW := 206.0
	setFill(0.98, 0.99, 1.0)
	setStroke(0.84, 0.88, 0.94)
	drawRect(boxX, y-118, boxW, 118, true, true)

	setFill(0.30, 0.37, 0.48)
	drawText(boxX+14, y-20, "F1", 9.5, "Subtotal")
	drawRightText(boxX+boxW-14, y-20, "F3", 9.5, formatMoneyASCII(bill.Subtotal))

	drawText(boxX+14, y-36, "F1", 9.5, "Discount")
	drawRightText(boxX+boxW-14, y-36, "F3", 9.5, "-"+formatMoneyASCII(bill.DiscountAmount))

	drawText(boxX+14, y-52, "F1", 9.5, fmt.Sprintf("Tax / GST (%.1f%%)", bill.TaxPct))
	drawRightText(boxX+boxW-14, y-52, "F3", 9.5, formatMoneyASCII(bill.TaxAmount))

	setStroke(0.75, 0.80, 0.88)
	drawLine(boxX+12, y-62, boxX+boxW-12, y-62)

	setFill(0.06, 0.09, 0.16)
	drawText(boxX+14, y-78, "F2", 11, "Net Total")
	drawRightText(boxX+boxW-14, y-78, "F2", 11, formatMoneyASCII(bill.TotalAmount))

	setFill(0.08, 0.50, 0.28)
	drawText(boxX+14, y-95, "F1", 9.5, "Amount Paid")
	drawRightText(boxX+boxW-14, y-95, "F3", 9.5, formatMoneyASCII(bill.PaidAmount))

	balance := math.Max(0, bill.TotalAmount-bill.PaidAmount)
	if balance > 0.01 {
		setFill(0.78, 0.15, 0.20)
	} else {
		setFill(0.30, 0.37, 0.48)
	}
	drawText(boxX+14, y-110, "F2", 9.5, "Balance Due")
	drawRightText(boxX+boxW-14, y-110, "F2", 9.5, formatMoneyASCII(balance))

	// Notes & Feedback note on left
	setFill(0.35, 0.42, 0.52)
	if bill.Notes != "" {
		drawText(left+18, y-22, "F2", 9, "REMARKS / NOTES:")
		setFill(0.20, 0.26, 0.35)
		drawText(left+18, y-37, "F1", 9, truncateText(bill.Notes, 54))
	}
	if bill.FeedbackToken != "" {
		setFill(0.15, 0.35, 0.72)
		drawText(left+18, y-68, "F2", 9, "WE VALUE YOUR FEEDBACK!")
		setFill(0.25, 0.32, 0.42)
		drawText(left+18, y-82, "F1", 8.5, "Feedback Ref: /feedback/"+bill.FeedbackToken)
	}

	// Footer
	setStroke(0.86, 0.89, 0.94)
	drawLine(left+14, 92, right-14, 92)
	setFill(0.35, 0.42, 0.52)
	footer := strings.TrimSpace(center.ReceiptFooter)
	if footer == "" {
		footer = "Thank you for choosing " + centerName + "."
	}
	drawText(left+18, 74, "F1", 9, truncateText(footer, 88))
	drawText(left+18, 58, "F1", 8, "This is a computer-generated receipt from KReport.")
	drawRightText(right-18, 58, "F1", 8, "Authorized Signatory")

	return assemblePDF(stream.Bytes())
}

func assemblePDF(content []byte) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	offsets := make([]int, 8)

	writeObj := func(id int, body string) {
		offsets[id] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", id, body)
	}

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	writeObj(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R /F2 5 0 R /F3 6 0 R >> >> /Contents 7 0 R >>")
	writeObj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	writeObj(5, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	writeObj(6, "<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")

	offsets[7] = out.Len()
	fmt.Fprintf(&out, "7 0 obj\n<< /Length %d >>\nstream\n", len(content))
	out.Write(content)
	out.WriteString("\nendstream\nendobj\n")

	xrefStart := out.Len()
	fmt.Fprintf(&out, "xref\n0 8\n")
	out.WriteString("0000000000 65535 f \n")
	for i := 1; i <= 7; i++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size 8 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xrefStart)
	return out.Bytes()
}

func escapePDFText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 32 || r > 126 {
			if r == '₹' {
				b.WriteString("Rs.")
			} else {
				b.WriteByte(' ')
			}
			continue
		}
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '(':
			b.WriteString(`\(`)
		case ')':
			b.WriteString(`\)`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func estimateTextWidth(s, font string, size float64) float64 {
	factor := 0.51
	if font == "F2" {
		factor = 0.55
	} else if font == "F3" {
		factor = 0.60
	}
	return float64(len(s)) * size * factor
}

func truncateText(s string, maxChars int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxChars {
		return s
	}
	if maxChars <= 3 {
		return s[:maxChars]
	}
	return s[:maxChars-3] + "..."
}

func formatMoneyASCII(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.005 {
		return fmt.Sprintf("Rs. %.0f", math.Round(v))
	}
	return fmt.Sprintf("Rs. %.2f", v)
}

func maskAadhaar(raw string) string {
	digits := strings.ReplaceAll(strings.TrimSpace(raw), " ", "")
	if len(digits) == 12 {
		return "XXXX XXXX " + digits[8:]
	}
	return raw
}

func valueOrDash(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	return s
}

func joinNonEmpty(parts []string, sep string) string {
	filtered := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			filtered = append(filtered, p)
		}
	}
	return strings.Join(filtered, sep)
}
