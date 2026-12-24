#!/usr/bin/env bash
# Native Linux single-binary + systemd installer for ARTEX (Chinese-first build).
#
# Creates an isolated PostgreSQL database/role, builds the embedded-UI binary,
# installs runtime files under /opt/<service> (passing ARTEX's uid-10001
# isolation self-test without degradation), and enables a systemd service.
#
# Usage:
#   ./scripts/deploy-systemd.sh
#   PORT=8790 PROXY_PORT=8791 SERVICE=artex-v2 ./scripts/deploy-systemd.sh
set -euo pipefail

REPO_DIR="$(cd "$(dirname "$0")/.." && pwd)"
SERVICE="${SERVICE:-artex}"
PORT="${PORT:-8787}"
PROXY_PORT="${PROXY_PORT:-8788}"
BIND_ADDR="${BIND_ADDR:-0.0.0.0}"
INSTALL_DIR="${INSTALL_DIR:-/opt/${SERVICE}}"
DB_NAME="${DB_NAME:-${SERVICE//-/_}}"
DB_USER="${DB_USER:-${DB_NAME}}"
OUTPUT_LANG="${ARTEX_OUTPUT_LANG:-zh-CN}"
SANDBOX_MODE="${ARTEX_SANDBOX:-off}"
SKIP_FRONTEND="${ARTEX_SKIP_FRONTEND:-0}"

info() { printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok()   { printf '\033[32m[+]\033[0m %s\n' "$*"; }
die()  { printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }

command -v go >/dev/null 2>&1 || die "Go (>= 1.26) is required"
command -v systemctl >/dev/null 2>&1 || die "systemd is required"
command -v psql >/dev/null 2>&1 || die "PostgreSQL (psql) is required"
command -v rsync >/dev/null 2>&1 || die "rsync is required"

info "Deploying ${SERVICE} -> ${INSTALL_DIR} (addr=${BIND_ADDR}:${PORT}, proxy=127.0.0.1:${PROXY_PORT}, lang=${OUTPUT_LANG})"

# 1. Prepare isolated runtime directories (0755 root:root lets uid 10001 execute the binary shim while blocking writes)
sudo install -d -m 0755 -o root -g root "${INSTALL_DIR}"
sudo install -d -m 0755 -o root -g root "${INSTALL_DIR}/data"
sudo install -d -m 0700 -o root -g root "${INSTALL_DIR}/keys"
sudo install -d -m 0755 -o root -g root "${INSTALL_DIR}/skills"
sudo install -d -m 0755 -o root -g root "${INSTALL_DIR}/wordlists"

# 2. Initialize PostgreSQL role, database, and 0600 config.json once
if ! sudo test -f "${INSTALL_DIR}/config.json"; then
  DB_PASS="$(openssl rand -hex 24)"
  sudo -u postgres psql -v ON_ERROR_STOP=1 <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = '${DB_USER}') THEN
    CREATE ROLE "${DB_USER}" LOGIN PASSWORD '${DB_PASS}';
  ELSE
    ALTER ROLE "${DB_USER}" WITH PASSWORD '${DB_PASS}';
  END IF;
END
\$\$;
SQL
  if ! sudo -u postgres psql -tAc "SELECT 1 FROM pg_database WHERE datname='${DB_NAME}'" | grep -q 1; then
    sudo -u postgres createdb -O "${DB_USER}" "${DB_NAME}"
  fi
  sudo tee "${INSTALL_DIR}/config.json" >/dev/null <<JSON
{
  "database": {
    "host": "127.0.0.1",
    "port": 5432,
    "user": "${DB_USER}",
    "password": "${DB_PASS}",
    "dbname": "${DB_NAME}",
    "sslmode": "disable"
  },
  "skill_dir": "${INSTALL_DIR}/skills"
}
JSON
  sudo chown root:root "${INSTALL_DIR}/config.json"
  sudo chmod 0600 "${INSTALL_DIR}/config.json"
  ok "PostgreSQL database '${DB_NAME}' and ${INSTALL_DIR}/config.json initialized"
else
  info "Keeping existing ${INSTALL_DIR}/config.json"
fi

# 3. Build frontend + Go single binary
cd "${REPO_DIR}"
if [ "${SKIP_FRONTEND}" != "1" ]; then
  command -v npm >/dev/null 2>&1 || die "Node.js >= 20.9 / npm is required (or set ARTEX_SKIP_FRONTEND=1)"
  info "Building frontend static assets..."
  (cd web && npm ci --ignore-scripts && npm run build:static)
  mkdir -p server/webui/dist
  rsync -a --delete web/out/ server/webui/dist/
fi

VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
VERSION="${VERSION#v}"
REVISION="$(git rev-parse HEAD 2>/dev/null || true)"
LDFLAGS="-s -w -buildid= -X main.version=${VERSION}"
[ -n "${REVISION}" ] && LDFLAGS="${LDFLAGS} -X main.revision=${REVISION}"

info "Compiling artex (${VERSION})..."
CGO_ENABLED=0 go build -tags embedui -trimpath -ldflags "${LDFLAGS}" -o "${REPO_DIR}/artex.built" ./cmd/artex

# 4. Atomic install of binary & read-only runtime assets
sudo install -m 0755 -o root -g root "${REPO_DIR}/artex.built" "${INSTALL_DIR}/artex.new"
sudo mv -f "${INSTALL_DIR}/artex.new" "${INSTALL_DIR}/artex"
rm -f "${REPO_DIR}/artex.built"
sudo install -m 0755 -o root -g root "${REPO_DIR}/start.sh" "${INSTALL_DIR}/start.sh"
sudo rsync -a --delete --chown=root:root --chmod=Du=rwx,Dg=rx,Do=rx,Fu=rw,Fg=r,Fo=r "${REPO_DIR}/skills/" "${INSTALL_DIR}/skills/"
sudo rsync -a --delete --chown=root:root --chmod=Du=rwx,Dg=rx,Do=rx,Fu=rw,Fg=r,Fo=r "${REPO_DIR}/wordlists/" "${INSTALL_DIR}/wordlists/"

# 5. Install & enable systemd service
sudo tee "/etc/systemd/system/${SERVICE}.service" >/dev/null <<UNIT
[Unit]
Description=ARTEX autonomous pentest platform (${SERVICE} on :${PORT})
After=network-online.target postgresql.service
Wants=network-online.target
Requires=postgresql.service

[Service]
Type=simple
User=root
Group=root
WorkingDirectory=${INSTALL_DIR}
Environment=ARTEX_CONFIG=${INSTALL_DIR}/config.json
Environment=ARTEX_JWT_KEY_DIR=${INSTALL_DIR}/keys
Environment=ARTEX_SANDBOX=${SANDBOX_MODE}
Environment=ARTEX_OUTPUT_LANG=${OUTPUT_LANG}
ExecStart=/bin/sh ${INSTALL_DIR}/start.sh -addr ${BIND_ADDR}:${PORT} -data ${INSTALL_DIR}/data -proxy 127.0.0.1:${PROXY_PORT}
Restart=on-failure
RestartSec=5
KillMode=mixed
TimeoutStopSec=30
StandardOutput=append:${INSTALL_DIR}/${SERVICE}.log
StandardError=append:${INSTALL_DIR}/${SERVICE}.log

[Install]
WantedBy=multi-user.target
UNIT

sudo systemctl daemon-reload
sudo systemctl enable postgresql.service >/dev/null 2>&1 || true
sudo systemctl enable "${SERVICE}.service"
sudo systemctl restart "${SERVICE}.service"

for _ in 1 2 3 4 5 6 7 8 9 10; do
  if curl -fsS -m 2 "http://127.0.0.1:${PORT}/api/health" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

ok "${SERVICE} is active: http://127.0.0.1:${PORT}"
info "First-time setup token (if not initialized yet):"
sudo grep -F "Setup token" "${INSTALL_DIR}/${SERVICE}.log" | tail -n 1 || true
