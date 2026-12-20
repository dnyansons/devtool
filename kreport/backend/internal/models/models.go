package models

import "time"

type CenterProfile struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Tagline       string `json:"tagline"`
	OwnerName     string `json:"owner_name"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Address       string `json:"address"`
	City          string `json:"city"`
	State         string `json:"state"`
	Pincode       string `json:"pincode"`
	GSTNumber     string `json:"gst_number"`
	UPIID         string `json:"upi_id"`
	ReceiptFooter string `json:"receipt_footer"`
	UpdatedAt     string `json:"updated_at"`
}

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Mobile    string    `json:"mobile"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type Client struct {
	ID           int64     `json:"id"`
	ClientCode   string    `json:"client_code"`
	Name         string    `json:"name"`
	Mobile       string    `json:"mobile"`
	AltMobile    string    `json:"alt_mobile"`
	Email        string    `json:"email"`
	AadharNumber string    `json:"aadhar_number"`
	PANNumber    string    `json:"pan_number"`
	DOB          string    `json:"dob"`
	Gender       string    `json:"gender"`
	GuardianName string    `json:"guardian_name"`
	Occupation   string    `json:"occupation"`
	Address      string    `json:"address"`
	City         string    `json:"city"`
	State        string    `json:"state"`
	Pincode      string    `json:"pincode"`
	ReferenceBy  string    `json:"reference_by"`
	Notes        string    `json:"notes"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	EntryCount   int       `json:"entry_count,omitempty"`
	BillCount    int       `json:"bill_count,omitempty"`
	TotalBilled  float64   `json:"total_billed,omitempty"`
	TotalPaid    float64   `json:"total_paid,omitempty"`
}

type Service struct {
	ID             int64     `json:"id"`
	ServiceCode    string    `json:"service_code"`
	Name           string    `json:"name"`
	Category       string    `json:"category"`
	Charges        float64   `json:"charges"`
	GSTPct         float64   `json:"gst_pct"`
	TurnaroundDays string    `json:"turnaround_days"`
	Description    string    `json:"description"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type DataEntry struct {
	ID            int64     `json:"id"`
	EntryNumber   string    `json:"entry_number"`
	EntryDate     string    `json:"entry_date"`
	ClientID      int64     `json:"client_id"`
	ClientCode    string    `json:"client_code,omitempty"`
	ClientName    string    `json:"client_name,omitempty"`
	ClientMobile  string    `json:"client_mobile,omitempty"`
	ClientAadhar  string    `json:"client_aadhar,omitempty"`
	ServiceID     *int64    `json:"service_id,omitempty"`
	ServiceName   string    `json:"service_name"`
	Quantity      int       `json:"quantity"`
	UnitCharges   float64   `json:"unit_charges"`
	ExtraCharges  float64   `json:"extra_charges"`
	TotalCharges  float64   `json:"total_charges"`
	ReferenceNo   string    `json:"reference_no"`
	Status        string    `json:"status"`
	Remarks       string    `json:"remarks"`
	BillID        *int64    `json:"bill_id,omitempty"`
	BillNumber    string    `json:"bill_number,omitempty"`
	PaymentStatus string    `json:"payment_status,omitempty"`
	FeedbackToken string    `json:"feedback_token,omitempty"`
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type BillItem struct {
	ID          int64   `json:"id"`
	BillID      int64   `json:"bill_id"`
	EntryID     *int64  `json:"entry_id,omitempty"`
	ServiceID   *int64  `json:"service_id,omitempty"`
	Description string  `json:"description"`
	ReferenceNo string  `json:"reference_no"`
	Qty         int     `json:"qty"`
	UnitPrice   float64 `json:"unit_price"`
	ExtraCharge float64 `json:"extra_charge"`
	LineTotal   float64 `json:"line_total"`
}

type Bill struct {
	ID                int64      `json:"id"`
	BillNumber        string     `json:"bill_number"`
	ClientID          int64      `json:"client_id"`
	ClientCode        string     `json:"client_code,omitempty"`
	ClientName        string     `json:"client_name"`
	ClientMobile      string     `json:"client_mobile"`
	ClientEmail       string     `json:"client_email,omitempty"`
	ClientAadhar      string     `json:"client_aadhar,omitempty"`
	ClientAddress     string     `json:"client_address,omitempty"`
	BillDate          string     `json:"bill_date"`
	Subtotal          float64    `json:"subtotal"`
	DiscountAmount    float64    `json:"discount_amount"`
	TaxPct            float64    `json:"tax_pct"`
	TaxAmount         float64    `json:"tax_amount"`
	TotalAmount       float64    `json:"total_amount"`
	PaidAmount        float64    `json:"paid_amount"`
	PaymentStatus     string     `json:"payment_status"`
	PaymentMethod     string     `json:"payment_method"`
	FeedbackToken     string     `json:"feedback_token"`
	FeedbackSubmitted bool       `json:"feedback_submitted"`
	Notes             string     `json:"notes"`
	CreatedBy         string     `json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	Items             []BillItem `json:"items,omitempty"`
}

type Feedback struct {
	ID             int64     `json:"id"`
	ClientID       *int64    `json:"client_id,omitempty"`
	BillID         *int64    `json:"bill_id,omitempty"`
	BillNumber     string    `json:"bill_number,omitempty"`
	FeedbackToken  string    `json:"feedback_token,omitempty"`
	ClientName     string    `json:"client_name"`
	ClientMobile   string    `json:"client_mobile"`
	ServiceName    string    `json:"service_name"`
	Rating         int       `json:"rating"`
	SpeedRating    int       `json:"speed_rating"`
	StaffRating    int       `json:"staff_rating"`
	WouldRecommend bool      `json:"would_recommend"`
	Comments       string    `json:"comments"`
	Source         string    `json:"source"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}
