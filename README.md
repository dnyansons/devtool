# Dnyansons — Free Developer Tools & Programming Interview Platform

Built with **Go**, **MySQL**, and **React JS**.

## Features

### 1. Free Developer Tools (Highest Priority)
- **JSON Formatter & Validator**: Beautify (2/4 spaces, tabs), minify, sort keys, tree inspector, and line/column error diagnostics.
- **Base64 Encoder/Decoder**: Bidirectional UTF-8 & URL-safe Base64, padding toggle, hex byte preview, and file-to-Base64 upload.
- **JWT Decoder**: Color-coded header/payload/signature breakdown, standard claims table, live expiration status, and HMAC (`HS256`/`HS384`/`HS512`) signature verification.
- **SQL Formatter**: Dialect-aware keyword casing, clause indentation, subquery handling, and single-line minify mode.
- **URL Encoder/Decoder**: Component vs full-URI encode/decode plus an interactive query parameter table builder.
- **Cron Expression Generator**: Visual 5-field schedule builder, presets, plain-English translation, and next 10 run timestamps.
- **Regex Tester**: Live highlighted matches, capture group inspector table, replace preview, and pattern presets.
- **MySQL Preset Persistence**: Save and reload favorite inputs/configurations per tool.

### 2. Programming Interview Platform
- **Go Interview Questions**
- **PHP Interview Questions**
- **SQL Interview Questions**
- **Coding Challenges** (live Go & PHP execution & verification)
- **Output Prediction Questions** (interactive MCQ with step-by-step execution traces)
- **Practical Programming Exercises** (including live read-only MySQL sandbox queries + Go/PHP tasks)
- Includes bookmarking, solved status tracking, personal notes saved to MySQL, `Ctrl+K` command palette, and Dark/Light themes.

## Running Locally

### Prerequisites
- Go 1.22+
- MySQL / MariaDB (e.g. XAMPP MySQL on `127.0.0.1:3306`, user `root`)
- Node.js & npm
- PHP CLI (optional, for running PHP coding/practical challenges)

### 1. Backend (Go + MySQL)
```powershell
cd backend
go run ./cmd/server
```
Environment variables (optional; defaults shown):
- `PORT=8080`
- `DB_HOST=127.0.0.1`
- `DB_PORT=3306`
- `DB_USER=root`
- `DB_PASSWORD=`
- `DB_NAME=Dnyansons`
- `SANDBOX_DB_NAME=Dnyansons_sandbox`
- `SANDBOX_DB_USER=` (defaults to `DB_USER` locally; in production configure a dedicated MySQL user with `SELECT` only on `Dnyansons_sandbox.*`)
- `SANDBOX_DB_PASSWORD=`
- `CODE_RUNNER_MODE=disabled` (defaults to `disabled` for fail-closed safety; set `local` for local dev testing or `docker` for isolated production containers)
- `ADMIN_TOKEN=` / `ANALYTICS_TOKEN=` (independent secrets required to unlock `/admin` and `/api/analytics/summary`)

The backend auto-creates `Dnyansons` and `Dnyansons_sandbox` in MySQL, runs migrations, and seeds all 25 interview items on startup.

### 2. Frontend (React + Vite)
```powershell
cd frontend
npm install
npm run dev
```
Open `http://localhost:5173` (or build `npm run build` in `frontend/` and access directly from `http://localhost:8080`).
