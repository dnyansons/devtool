# DnyansonsDesk — Multi-Tenant Salon Management SaaS

A multi-tenant salon management product inside `salon/` where **each salon has its own separate login, isolated workspace, dedicated portal URL (`/s/<salon-id>/login`), 7-day free trial, and subscription plan gating**.

## MVP Modules
- **Dashboard**: Daily sales summary & today's appointment queue with quick status actions.
- **Booking**: Appointment calendar (Day / Week / Month views), multi-service selection, inline walk-in customer creation, and staff overlap validation.
- **Customers**: Contact directory, service notes, and full appointment & invoice history.
- **Services**: Haircut, Facial, and Grooming menu with durations and INR (`₹`) pricing.
- **Billing** *(Standard & Premium)*: Itemized invoice creation from appointments or standalone, discounts/GST, UPI/Cash/Card payment status tracking, and printable receipts.
- **Staff** *(Premium)*: Staff directory, role management, commission percentages, and automatic commission earnings calculation from paid invoices.
- **Reports** *(Standard & Premium)*: Daily and monthly sales charts, top services, payment method split, and CSV export.

> Deliberately excluded from MVP: complex inventory, payroll, mobile apps, and AI features.

## Subscription Pricing & Trial Rules
| Plan | Monthly | Included Features |
|---|---|---|
| **Basic** | ₹499 | Booking + customers (+ services & daily appointments dashboard) |
| **Standard** | ₹749 | Booking + billing + reports (+ customers & services) |
| **Premium** | ₹1,499 | All modules + staff details & commissions |

- Every new salon receives a **7-day free trial**.
- There is **no unlimited free usage**: once the 7-day trial or 30-day billing period expires, API access and workspace modules lock (`402 SUBSCRIPTION_REQUIRED`) until a plan is activated.

## Running Locally

### Quick Start (Both Servers)
```powershell
.\salon\start-local.ps1
```

### 1. Backend (Go + Pure-Go SQLite)
```powershell
cd salon/backend
go run ./cmd/server
```
- Runs on `http://localhost:8090` (override with `PORT`).
- Auto-creates `salon/backend/data/salon.db`, runs migrations, and seeds 4 demo salons.

### 2. Frontend (React + Vite)
```powershell
cd salon/frontend
npm install
npm run dev
```
- Open `http://localhost:5174` (proxies `/api` to `http://localhost:8090`).
- Or build `npm run build` in `salon/frontend` and serve directly from the Go backend at `http://localhost:8090`.

## Seeded Demo Salons (Password for all: `salon123`)
| Salon ID | Email | Plan / State |
|---|---|---|
| `luxe-aura` | `owner@luxeaura.in` | Premium (₹1,499/mo • Active) |
| `urban-trim` | `owner@urbantrim.in` | Standard (₹749/mo • 7-Day Trial, 5 days left) |
| `glow-grace` | `owner@glowgrace.in` | Basic (₹499/mo • Active) |
| `heritage-blades` | `owner@heritage.in` | Trial Expired (Demonstrates 7-day trial paywall) |

## DnyansonsDesk Platform Admin Panel (`/admin`)
- Open `/admin` (or click **Platform Admin** on the login page) to view MRR & platform metrics, onboard salons, switch plans, extend 7-day trials, activate/suspend salons, reset owner passwords, or delete salons.
- Default local admin login (override via `ADMIN_EMAIL` / `ADMIN_PASSWORD`):
  - Email: `admin@dnyansonsdesk.in`
  - Password: `admin123`
