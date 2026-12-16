package models

import "time"

type Salon struct {
	ID                 int64      `json:"id"`
	Slug               string     `json:"slug"`
	Name               string     `json:"name"`
	OwnerName          string     `json:"owner_name"`
	Phone              string     `json:"phone"`
	Email              string     `json:"email"`
	Address            string     `json:"address"`
	City               string     `json:"city"`
	State              string     `json:"state"`
	Pincode            string     `json:"pincode"`
	Tagline            string     `json:"tagline"`
	GSTNumber          string     `json:"gst_number"`
	OpeningHours       string     `json:"opening_hours"`
	Website            string     `json:"website"`
	Instagram          string     `json:"instagram"`
	About              string     `json:"about"`
	LogoURL            string     `json:"logo_url"`
	UPIID              string     `json:"upi_id"`
	PlanCode           string     `json:"plan_code"`
	SubscriptionStatus string     `json:"subscription_status"`
	TrialStartedAt     time.Time  `json:"trial_started_at"`
	TrialEndsAt        time.Time  `json:"trial_ends_at"`
	CurrentPeriodStart *time.Time `json:"current_period_start,omitempty"`
	CurrentPeriodEnd   *time.Time `json:"current_period_end,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

type User struct {
	ID           int64     `json:"id"`
	SalonID      int64     `json:"salon_id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

type SubscriptionInfo struct {
	PlanCode            string     `json:"plan_code"`
	PlanName            string     `json:"plan_name"`
	MonthlyPriceINR     int        `json:"monthly_price_inr"`
	StoredStatus        string     `json:"stored_status"`
	EffectiveStatus     string     `json:"effective_status"` // trialing | active | expired
	IsAccessible        bool       `json:"is_accessible"`
	TrialStartedAt      time.Time  `json:"trial_started_at"`
	TrialEndsAt         time.Time  `json:"trial_ends_at"`
	TrialDaysRemaining  int        `json:"trial_days_remaining"`
	TrialHoursRemaining int        `json:"trial_hours_remaining"`
	CurrentPeriodStart  *time.Time `json:"current_period_start,omitempty"`
	CurrentPeriodEnd    *time.Time `json:"current_period_end,omitempty"`
	EnabledModules      []string   `json:"enabled_modules"`
}

type PlanSpec struct {
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	MonthlyPriceINR int      `json:"monthly_price_inr"`
	Summary         string   `json:"summary"`
	Features        []string `json:"features"`
	Modules         []string `json:"modules"`
	Popular         bool     `json:"popular"`
}

type SubscriptionPayment struct {
	ID            int64     `json:"id"`
	SalonID       int64     `json:"salon_id"`
	PlanCode      string    `json:"plan_code"`
	AmountINR     int       `json:"amount_inr"`
	PaymentMethod string    `json:"payment_method"`
	ReferenceID   string    `json:"reference_id"`
	PeriodStart   time.Time `json:"period_start"`
	PeriodEnd     time.Time `json:"period_end"`
	CreatedAt     time.Time `json:"created_at"`
}

type PlatformCollectionSettings struct {
	UPIID          string `json:"upi_id"`
	UPIName        string `json:"upi_name"`
	BankDetails    string `json:"bank_details"`
	WhatsAppNumber string `json:"whatsapp_number"`
}

type SubscriptionRequest struct {
	ID            int64      `json:"id"`
	SalonID       int64      `json:"salon_id"`
	SalonName     string     `json:"salon_name,omitempty"`
	SalonSlug     string     `json:"salon_slug,omitempty"`
	OwnerName     string     `json:"owner_name,omitempty"`
	OwnerPhone    string     `json:"owner_phone,omitempty"`
	PlanCode      string     `json:"plan_code"`
	AmountINR     int        `json:"amount_inr"`
	PaymentMethod string     `json:"payment_method"`
	ReferenceID   string     `json:"reference_id"`
	Note          string     `json:"note"`
	Status        string     `json:"status"` // pending | approved | rejected
	AdminNote     string     `json:"admin_note"`
	CreatedAt     time.Time  `json:"created_at"`
	ReviewedAt    *time.Time `json:"reviewed_at,omitempty"`
}

type Customer struct {
	ID           int64   `json:"id"`
	SalonID      int64   `json:"salon_id"`
	Name         string  `json:"name"`
	Phone        string  `json:"phone"`
	Email        string  `json:"email"`
	Gender       string  `json:"gender"`
	Notes        string  `json:"notes"`
	TotalVisits  int     `json:"total_visits"`
	TotalSpent   float64 `json:"total_spent"`
	LastVisit    string  `json:"last_visit"`
	CreatedAt    string  `json:"created_at"`
}

type ServiceCategory struct {
	ID           int64  `json:"id"`
	SalonID      int64  `json:"salon_id"`
	Name         string `json:"name"`
	ServiceCount int    `json:"service_count"`
	CreatedAt    string `json:"created_at"`
}

type Service struct {
	ID          int64   `json:"id"`
	SalonID     int64   `json:"salon_id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	DurationMin int     `json:"duration_min"`
	PriceINR    float64 `json:"price_inr"`
	Description string  `json:"description"`
	IsActive    bool    `json:"is_active"`
	CreatedAt   string  `json:"created_at"`
}

type Staff struct {
	ID            int64   `json:"id"`
	SalonID       int64   `json:"salon_id"`
	Name          string  `json:"name"`
	Phone         string  `json:"phone"`
	Email         string  `json:"email"`
	Role          string  `json:"role"`
	CommissionPct float64 `json:"commission_pct"`
	IsActive      bool    `json:"is_active"`
	CreatedAt     string  `json:"created_at"`
}

type StaffCommissionSummary struct {
	StaffID          int64   `json:"staff_id"`
	StaffName        string  `json:"staff_name"`
	Role             string  `json:"role"`
	CommissionPct    float64 `json:"commission_pct"`
	ServicesCount    int     `json:"services_count"`
	GrossSalesINR    float64 `json:"gross_sales_inr"`
	EarnedCommission float64 `json:"earned_commission_inr"`
	PendingSalesINR  float64 `json:"pending_sales_inr"`
}

type AppointmentServiceItem struct {
	ID          int64   `json:"id"`
	ServiceID   int64   `json:"service_id"`
	ServiceName string  `json:"service_name"`
	DurationMin int     `json:"duration_min"`
	PriceINR    float64 `json:"price_inr"`
}

type Appointment struct {
	ID               int64                    `json:"id"`
	SalonID          int64                    `json:"salon_id"`
	CustomerID       int64                    `json:"customer_id"`
	CustomerName     string                   `json:"customer_name"`
	CustomerPhone    string                   `json:"customer_phone"`
	StaffID          *int64                   `json:"staff_id,omitempty"`
	StaffName        string                   `json:"staff_name,omitempty"`
	AppointmentDate  string                   `json:"appointment_date"`
	StartTime        string                   `json:"start_time"`
	EndTime          string                   `json:"end_time"`
	TotalDurationMin int                      `json:"total_duration_min"`
	EstimatedAmount  float64                  `json:"estimated_amount"`
	Status           string                   `json:"status"` // scheduled | in_progress | completed | cancelled | no_show
	Notes            string                   `json:"notes"`
	InvoiceID        *int64                   `json:"invoice_id,omitempty"`
	InvoiceStatus    string                   `json:"invoice_status,omitempty"`
	Services         []AppointmentServiceItem `json:"services"`
	CreatedAt        string                   `json:"created_at"`
}

type InvoiceItem struct {
	ID               int64   `json:"id"`
	InvoiceID        int64   `json:"invoice_id"`
	ServiceID        *int64  `json:"service_id,omitempty"`
	StaffID          *int64  `json:"staff_id,omitempty"`
	StaffName        string  `json:"staff_name,omitempty"`
	Description      string  `json:"description"`
	Qty              int     `json:"qty"`
	UnitPrice        float64 `json:"unit_price"`
	LineTotal        float64 `json:"line_total"`
	CommissionPct    float64 `json:"commission_pct"`
	CommissionAmount float64 `json:"commission_amount"`
}

type Invoice struct {
	ID             int64         `json:"id"`
	SalonID        int64         `json:"salon_id"`
	InvoiceNumber  string        `json:"invoice_number"`
	CustomerID     int64         `json:"customer_id"`
	CustomerName   string        `json:"customer_name"`
	CustomerPhone  string        `json:"customer_phone"`
	AppointmentID  *int64        `json:"appointment_id,omitempty"`
	InvoiceDate    string        `json:"invoice_date"`
	Subtotal       float64       `json:"subtotal"`
	DiscountAmount float64       `json:"discount_amount"`
	TaxPct         float64       `json:"tax_pct"`
	TaxAmount      float64       `json:"tax_amount"`
	TotalAmount    float64       `json:"total_amount"`
	PaidAmount     float64       `json:"paid_amount"`
	PaymentStatus  string        `json:"payment_status"` // unpaid | partial | paid | void
	PaymentMethod  string        `json:"payment_method"` // cash | upi | card | ""
	Notes          string        `json:"notes"`
	Items          []InvoiceItem `json:"items"`
	CreatedAt      string        `json:"created_at"`
}
