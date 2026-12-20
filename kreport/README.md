# KReport — Client Desk, Data Entry, Billing & Reports (Subdomain Application)

A standalone, self-contained subdomain application inside `kreport/` (isolated from the root platform and `salon/`), built with **Go + Pure-Go SQLite** (`modernc.org/sqlite`) and **React + Vite**.

## Implemented Modules
1. **Login & Registration (`/`)**
   - Operator/admin login and new operator registration (`HS256` JWT + bcrypt password hashing).
   - Seeded demo credentials (Password for both: `kreport123`):
     - Admin: `admin@kreport.in`
     - Operator: `operator@kreport.in`
2. **Data Entry Desk (Primary Landing Page)**
   - Keyboard-friendly (`Ctrl+Enter`) rapid data-entry sheet: search existing client or enter new client inline, add one or multiple service rows with editable charges/extra fees/reference numbers/work status, and optionally generate a bill immediately with one click.
   - Live Data Entry Register below with instant search, status dropdown updates, one-click PDF receipt download, print preview, and bill creation for unbilled entries.
3. **Client Detail Create & Directory**
   - Captures **Name**, **Mobile**, **Email**, **Aadhaar** (12-digit validation + masked/full toggle), **Address**, plus related KYC details (**PAN**, **Alternate Mobile**, **Date of Birth**, **Gender**, **Guardian / C/o Name**, **Occupation**, **City**, **State**, **Pincode**, **Reference**, **Notes**), plus full client visit/entry/billing history.
4. **Services**
   - Manage service catalog with **Name**, **Charges (₹)**, category, service code, GST %, turnaround time, and active toggle, including a quick inline service add bar.
5. **Reports**
   - **Client & Service Register Report** (filter by date range, status, client/mobile/Aadhaar/reference + CSV export).
   - **Daily & Monthly Revenue Reports** with bar trend visualization, payment mode split, top services, top clients, print view, and CSV export.
6. **Billing + Download Receipt**
   - Create itemized bills, apply discounts/GST, track Paid / Partial / Unpaid / Void status, scan UPI QR for dues, print receipts, and **download standalone A4 PDF receipts** (`GET /api/bills/{id}/receipt.pdf`).
7. **Get Feedback**
   - Record counter feedback directly or generate/share public feedback URLs (`/feedback/<token>` or `/feedback/center`) via copy link or WhatsApp so clients can submit 1–5 star ratings without logging in.

## Running Locally

### Quick Start (Both Servers)
```powershell
.\kreport\start-local.ps1
```

### 1. Backend (Go + SQLite)
```powershell
cd kreport/backend
go run ./cmd/server
```
- Listens on `http://localhost:8091` by default (override via `PORT` or `UNIX_SOCKET` for subdomain reverse proxy like `kreport.dnyansons.com`).
- Auto-creates `kreport/backend/data/kreport.db`, runs migrations, and seeds initial demo records if empty.

### 2. Frontend (React + Vite)
```powershell
cd kreport/frontend
npm install
npm run dev
```
- Open `http://localhost:5175` (proxies `/api` to `http://127.0.0.1:8091`).
- Or build `npm run build` inside `kreport/frontend` and serve directly from the Go backend at `http://localhost:8091`.
