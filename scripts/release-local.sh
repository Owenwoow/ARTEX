#!/usr/bin/env bash
# Release the current Linux ARTEX checkout directly to the production systemd service.
#
# Runs entirely on the Linux host (no Windows pre-rendering):
#   1. Optional unit tests (SKIP_TEST=1 to skip)
#   2. Optional frontend static export (SKIP_FRONTEND=1 to reuse server/webui/dist)
#   3. Single-binary Go build (-tags embedui) with git version/revision stamps
#   4. Atomic binary replacement + skills/wordlists permission-safe rsync
#   5. Restart systemd service + verify /api/health & isolation self-test
#
# Usage:
#   ./scripts/release-local.sh
#   SKIP_FRONTEND=1 ./scripts/release-local.sh
#   CONTENT_ONLY=1 ./scripts/release-local.sh
set -euo pipefail

REPO_DIR="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/go/bin:/usr/local/go/bin:${PATH}"

SERVICE="${SERVICE:-artex-v2}"
INSTALL_DIR="${INSTALL_DIR:-/opt/${SERVICE}}"
SERVICE_PORT="${SERVICE_PORT:-8790}"
SKIP_FRONTEND="${SKIP_FRONTEND:-0}"
SKIP_TEST="${SKIP_TEST:-0}"
CONTENT_ONLY="${CONTENT_ONLY:-0}"

info() { printf '\033[36m[release]\033[0m %s\n' "$*"; }
ok()   { printf '\033[32m[ok]\033[0m      %s\n' "$*"; }
die()  { printf '\033[31m[x]\033[0m       %s\n' "$*" >&2; exit 1; }

cd "${REPO_DIR}"
[ -d "${INSTALL_DIR}" ] || die "Production directory ${INSTALL_DIR} does not exist"

if [ "${CONTENT_ONLY}" = "1" ]; then
  info "Syncing skills/ and wordlists/ to ${INSTALL_DIR} (content-only)..."
  sudo rsync -a --delete --chown=root:root --chmod=Du=rwx,Dg=rx,Do=rx,Fu=rw,Fg=r,Fo=r "${REPO_DIR}/skills/" "${INSTALL_DIR}/skills/"
  sudo rsync -a --delete --chown=root:root --chmod=Du=rwx,Dg=rx,Do=rx,Fu=rw,Fg=r,Fo=r "${REPO_DIR}/wordlists/" "${INSTALL_DIR}/wordlists/"
  curl -fsS -m 5 "http://127.0.0.1:${SERVICE_PORT}/api/health"
  echo ""
  ok "Content sync finished."
  exit 0
fi

if [ "${SKIP_TEST}" != "1" ]; then
  info "Running core Go verification tests..."
  go test ./cmd/artex ./report ./sidequestion ./intercept
  go test ./server -run 'TestServerLocale'
  if [ "${SKIP_FRONTEND}" != "1" ] && [ -d "${REPO_DIR}/web/node_modules" ]; then
    info "Running frontend i18n tests..."
    (cd web && npm run test:i18n)
  fi
fi

if [ "${SKIP_FRONTEND}" != "1" ]; then
  command -v npm >/dev/null 2>&1 || die "npm not found"
  info "Building frontend static export on Linux..."
  if [ ! -d "${REPO_DIR}/web/node_modules" ]; then
    (cd web && npm ci --ignore-scripts)
  fi
  (cd web && npm run build:static)
  mkdir -p server/webui/dist
  rsync -a --delete web/out/ server/webui/dist/
else
  [ -d server/webui/dist ] || die "SKIP_FRONTEND=1 but server/webui/dist does not exist"
  info "Skipping frontend build; reusing server/webui/dist"
fi

VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
VERSION="${VERSION#v}"
REVISION="$(git rev-parse HEAD 2>/dev/null || true)"
LDFLAGS="-s -w -buildid= -X main.version=${VERSION}"
[ -n "${REVISION}" ] && LDFLAGS="${LDFLAGS} -X main.revision=${REVISION}"

mkdir -p "${REPO_DIR}/tmp"
OUT_BIN="${REPO_DIR}/tmp/artex.release"
info "Compiling single binary (${VERSION}${REVISION:+ / ${REVISION:0:12}})..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -tags embedui \
  -trimpath \
  -ldflags "${LDFLAGS}" \
  -o "${OUT_BIN}" \
  ./cmd/artex

info "Deploying atomically to ${INSTALL_DIR}..."
sudo install -m 0755 -o root -g root "${OUT_BIN}" "${INSTALL_DIR}/artex.new"
sudo mv -f "${INSTALL_DIR}/artex.new" "${INSTALL_DIR}/artex"
rm -f "${OUT_BIN}"
sudo install -m 0755 -o root -g root "${REPO_DIR}/start.sh" "${INSTALL_DIR}/start.sh"
sudo rsync -a --delete --chown=root:root --chmod=Du=rwx,Dg=rx,Do=rx,Fu=rw,Fg=r,Fo=r "${REPO_DIR}/skills/" "${INSTALL_DIR}/skills/"
sudo rsync -a --delete --chown=root:root --chmod=Du=rwx,Dg=rx,Do=rx,Fu=rw,Fg=r,Fo=r "${REPO_DIR}/wordlists/" "${INSTALL_DIR}/wordlists/"

info "Restarting ${SERVICE}..."
rm -f /tmp/artex-release-health.json
sudo systemctl restart "${SERVICE}"
sleep 2
HEALTH_OK=0
for _ in $(seq 1 15); do
  if resp="$(curl -fsS -m 2 "http://127.0.0.1:${SERVICE_PORT}/api/health" 2>/dev/null)" && printf '%s' "$resp" | grep -q '"ok":true'; then
    printf '%s\n' "$resp"
    HEALTH_OK=1
    break
  fi
  sleep 1
done

[ "${HEALTH_OK}" = "1" ] || die "${SERVICE} health check failed on :${SERVICE_PORT} (check ${INSTALL_DIR}/${SERVICE}.log)"

# Confirm the process stays up and is not crash-looping under start.sh
sleep 2
curl -fsS -m 2 "http://127.0.0.1:${SERVICE_PORT}/api/health" | grep -q '"ok":true' \
  || die "${SERVICE} failed stability re-check on :${SERVICE_PORT} (check ${INSTALL_DIR}/${SERVICE}.log)"

systemctl is-active "${SERVICE}" >/dev/null || die "${SERVICE} is not active"
sudo tail -n 25 "${INSTALL_DIR}/${SERVICE}.log" | grep -E 'version|isolation|listening' | tail -n 4 || true
ok "Release complete! Production service active on :${SERVICE_PORT}"
