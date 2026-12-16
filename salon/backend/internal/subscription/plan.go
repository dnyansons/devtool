package subscription

import (
	"math"
	"time"

	"salon/internal/models"
)

const (
	PlanBasic    = "basic"
	PlanStandard = "standard"
	PlanPremium  = "premium"

	StatusTrialing = "trialing"
	StatusActive   = "active"
	StatusExpired  = "expired"

	ModuleDashboard = "dashboard"
	ModuleCustomers = "customers"
	ModuleBooking   = "booking"
	ModuleServices  = "services"
	ModuleBilling   = "billing"
	ModuleReports   = "reports"
	ModuleStaff     = "staff"

	TrialDuration        = 7 * 24 * time.Hour
	SubscriptionDuration = 30 * 24 * time.Hour
)

var Plans = map[string]models.PlanSpec{
	PlanBasic: {
		Code:            PlanBasic,
		Name:            "Basic",
		MonthlyPriceINR: 499,
		Summary:         "Booking + customers",
		Features: []string{
			"Appointment calendar & booking",
			"Customer directory & visit history",
			"Haircut, facial & grooming service menu",
			"Daily appointment dashboard",
			"Dedicated salon login portal",
		},
		Modules: []string{ModuleDashboard, ModuleCustomers, ModuleBooking, ModuleServices},
	},
	PlanStandard: {
		Code:            PlanStandard,
		Name:            "Standard",
		MonthlyPriceINR: 749,
		Summary:         "Booking + billing + reports",
		Popular:         true,
		Features: []string{
			"Everything in Basic (Booking + Customers)",
			"Invoices, UPI/Cash/Card payment tracking & receipts",
			"Daily & monthly sales reports + CSV export",
			"Dashboard daily revenue analytics",
		},
		Modules: []string{ModuleDashboard, ModuleCustomers, ModuleBooking, ModuleServices, ModuleBilling, ModuleReports},
	},
	PlanPremium: {
		Code:            PlanPremium,
		Name:            "Premium",
		MonthlyPriceINR: 1499,
		Summary:         "All modules + staff",
		Features: []string{
			"Everything in Standard (Booking + Billing + Reports)",
			"Staff directory & role management",
			"Automatic per-service staff commission calculation",
			"Staff conflict check & revenue attribution",
		},
		Modules: []string{ModuleDashboard, ModuleCustomers, ModuleBooking, ModuleServices, ModuleBilling, ModuleReports, ModuleStaff},
	},
}

func OrderedPlans() []models.PlanSpec {
	return []models.PlanSpec{
		Plans[PlanBasic],
		Plans[PlanStandard],
		Plans[PlanPremium],
	}
}

func IsValidPlan(code string) bool {
	_, ok := Plans[code]
	return ok
}

func EvaluateAccess(salon models.Salon, now time.Time) models.SubscriptionInfo {
	spec, ok := Plans[salon.PlanCode]
	if !ok {
		spec = Plans[PlanBasic]
	}

	info := models.SubscriptionInfo{
		PlanCode:           spec.Code,
		PlanName:           spec.Name,
		MonthlyPriceINR:    spec.MonthlyPriceINR,
		StoredStatus:       salon.SubscriptionStatus,
		TrialStartedAt:     salon.TrialStartedAt,
		TrialEndsAt:        salon.TrialEndsAt,
		CurrentPeriodStart: salon.CurrentPeriodStart,
		CurrentPeriodEnd:   salon.CurrentPeriodEnd,
		EnabledModules:     append([]string(nil), spec.Modules...),
	}

	if salon.SubscriptionStatus == StatusActive && salon.CurrentPeriodEnd != nil && now.Before(*salon.CurrentPeriodEnd) {
		info.EffectiveStatus = StatusActive
		info.IsAccessible = true
		return info
	}

	if salon.SubscriptionStatus == StatusTrialing && now.Before(salon.TrialEndsAt) {
		remaining := salon.TrialEndsAt.Sub(now)
		info.EffectiveStatus = StatusTrialing
		info.IsAccessible = true
		info.TrialDaysRemaining = int(math.Ceil(remaining.Hours() / 24.0))
		info.TrialHoursRemaining = int(math.Ceil(remaining.Hours()))
		return info
	}

	// No unlimited free usage: once the 7-day trial or paid period ends, access is locked.
	info.EffectiveStatus = StatusExpired
	info.IsAccessible = false
	info.TrialDaysRemaining = 0
	info.TrialHoursRemaining = 0
	return info
}

func HasModule(info models.SubscriptionInfo, module string) bool {
	if !info.IsAccessible {
		return false
	}
	for _, m := range info.EnabledModules {
		if m == module {
			return true
		}
	}
	return false
}

func RequiredPlanForModule(module string) string {
	switch module {
	case ModuleBilling, ModuleReports:
		return PlanStandard
	case ModuleStaff:
		return PlanPremium
	default:
		return PlanBasic
	}
}
