# Deploying KReport Subdomain (`kreport.dnyansons.com`) & Server Updates

Live server detected for `dnyansons.com`: `103.159.65.81` running **LiteSpeed**.

## Step 1: Create DNS Record for Subdomain
In your domain registrar / DNS provider for `dnyansons.com`:
- **Type**: `A`
- **Host / Name**: `kreport`
- **Value / Points to**: `103.159.65.81`

Wait until `nslookup kreport.dnyansons.com` resolves to `103.159.65.81`.

---

## Step 2: Deploy on the Server (`103.159.65.81`)

### Option A — Build Directly on Linux Server (Recommended if Git, Go, and Node are installed)
1. Clone or pull your repo on the server (example path: `/opt/dnyansons`):
   ```bash
   cd /opt/dnyansons
   git pull origin main
   ```
2. Create the environment config and state directory once:
   ```bash
   sudo mkdir -p /etc/kreport /var/lib/kreport
   sudo cp /opt/dnyansons/kreport/deploy/.env.production.example /etc/kreport/kreport.env
   # Edit JWT_SECRET (use `openssl rand -hex 32`) and FRONTEND_DIR inside /etc/kreport/kreport.env
   sudo chown -R www-data:www-data /var/lib/kreport
   ```
3. Install & enable the systemd service once:
   ```bash
   sudo cp /opt/dnyansons/kreport/deploy/kreport.service /etc/systemd/system/kreport.service
   sudo systemctl daemon-reload
   sudo systemctl enable kreport
   ```
4. Build, test, and start/restart **KReport** (add `--with-root` to also rebuild the root `dnyansons.com` app):
   ```bash
   chmod +x /opt/dnyansons/kreport/deploy/deploy.sh
   /opt/dnyansons/kreport/deploy/deploy.sh --with-root
   ```

### Option B — Cross-Compile on Windows & Upload (If server lacks Go 1.26+)
Because KReport uses pure-Go SQLite (`modernc.org/sqlite`), no CGO is required:
1. Run on Windows PowerShell:
   ```powershell
   .\kreport\deploy\build-linux.ps1
   ```
   This outputs `kreport/deploy/build/kreport-server` and `kreport/deploy/build/frontend/dist`.
2. Upload them via `scp` / SFTP:
   - `kreport-server` -> `/usr/local/bin/kreport-server` (`chmod +x /usr/local/bin/kreport-server`)
   - `frontend/dist` -> `/opt/dnyansons/kreport/frontend/dist`
3. Start/restart via `sudo systemctl restart kreport`.

---

## Step 3: Create Subdomain & Reverse Proxy in LiteSpeed
1. Create website/subdomain **`kreport.dnyansons.com`** in your control panel (CyberPanel / cPanel / LiteSpeed WebAdmin) and issue **Let's Encrypt SSL**.
2. Proxy all requests from `kreport.dnyansons.com` to `http://127.0.0.1:8091` using the snippet in [litespeed-kreport.conf](./litespeed-kreport.conf).
3. Verify:
   - `curl https://kreport.dnyansons.com/api/health` -> `{"service":"KReport Subdomain API","status":"ok"}`
   - Open `https://kreport.dnyansons.com` in a browser and change the default admin password in **Settings** (`admin@kreport.in` / `kreport123` on first seed).
