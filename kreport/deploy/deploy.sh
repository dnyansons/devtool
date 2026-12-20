#!/usr/bin/env bash
set -euo pipefail

# KReport (and optional root app) Linux server build & deploy script.
# Usage:
#   ./deploy.sh                # git pull + build & restart kreport
#   ./deploy.sh --no-pull      # skip git pull (deploy current checkout)
#   ./deploy.sh --with-root    # also rebuild root frontend & backend binary

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
KREPORT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
REPO_DIR="$(cd "${KREPORT_DIR}/.." && pwd)"

DO_PULL=1
DEPLOY_ROOT=0
INSTALL_BIN="${KREPORT_BIN:-/usr/local/bin/kreport-server}"
SERVICE_NAME="${KREPORT_SERVICE:-kreport}"
ENV_FILE="${KREPORT_ENV_FILE:-/etc/kreport/kreport.env}"

for arg in "$@"; do
  case "$arg" in
    --no-pull) DO_PULL=0 ;;
    --with-root) DEPLOY_ROOT=1 ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 1
      ;;
  esac
done

cd "$REPO_DIR"

if [ "$DO_PULL" -eq 1 ]; then
  echo "[1/5] Pulling latest code from origin/main..."
  git pull --ff-only origin main
else
  echo "[1/5] Skipping git pull (--no-pull)."
fi

echo "[2/5] Building KReport frontend..."
cd "${KREPORT_DIR}/frontend"
npm ci --no-audit --no-fund
npm run build

echo "[3/5] Running KReport Go tests..."
cd "${KREPORT_DIR}/backend"
go test -count=1 ./...

echo "[4/5] Building KReport Go binary..."
TMP_BIN="${KREPORT_DIR}/backend/kreport-server.new"
go build -ldflags="-s -w" -o "$TMP_BIN" ./cmd/server
chmod +x "$TMP_BIN"

if [ -w "$(dirname "$INSTALL_BIN")" ] || [ "$(id -u)" -eq 0 ]; then
  mv -f "$TMP_BIN" "$INSTALL_BIN"
  echo "Installed binary to $INSTALL_BIN"
elif command -v sudo >/dev/null 2>&1; then
  sudo mv -f "$TMP_BIN" "$INSTALL_BIN"
  echo "Installed binary to $INSTALL_BIN via sudo"
else
  mv -f "$TMP_BIN" "${KREPORT_DIR}/backend/kreport-server"
  echo "Built binary at ${KREPORT_DIR}/backend/kreport-server (no write access to $INSTALL_BIN)"
fi

if [ "$DEPLOY_ROOT" -eq 1 ]; then
  echo "[4b/5] Rebuilding root Dnyansons frontend & Go binary..."
  cd "${REPO_DIR}/frontend"
  npm ci --no-audit --no-fund
  npm run build
  cd "${REPO_DIR}/backend"
  go test -count=1 ./...
  go build -ldflags="-s -w" -o "${REPO_DIR}/backend/server.new" ./cmd/server
  chmod +x "${REPO_DIR}/backend/server.new"
  mv -f "${REPO_DIR}/backend/server.new" "${REPO_DIR}/backend/server"
  echo "Built root binary at ${REPO_DIR}/backend/server (restart your root service if managed separately)."
fi

echo "[5/5] Restarting systemd service (${SERVICE_NAME})..."
if command -v systemctl >/dev/null 2>&1 && systemctl list-unit-files | grep -q "^${SERVICE_NAME}\.service"; then
  if [ "$(id -u)" -eq 0 ]; then
    systemctl restart "$SERVICE_NAME"
  else
    sudo systemctl restart "$SERVICE_NAME"
  fi
  sleep 1
  PORT_VAL="8091"
  if [ -f "$ENV_FILE" ]; then
    ENV_PORT="$(grep -E '^PORT=' "$ENV_FILE" | tail -n1 | cut -d= -f2- || true)"
    [ -n "$ENV_PORT" ] && PORT_VAL="$ENV_PORT"
  fi
  curl -sf "http://127.0.0.1:${PORT_VAL}/api/health" && echo ""
  echo "Deploy complete: ${SERVICE_NAME} is healthy on port ${PORT_VAL}."
else
  echo "Systemd service '${SERVICE_NAME}.service' not installed yet."
  echo "Copy ${SCRIPT_DIR}/kreport.service and ${SCRIPT_DIR}/.env.production.example first (see kreport/deploy/README.md)."
fi
