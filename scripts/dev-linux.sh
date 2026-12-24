#!/usr/bin/env bash
# Linux live-debug stack manager for ARTEX (no Windows pre-rendering, isolated from prod :8790).
#
# Modes:
#   Default                  : Go backend hot-reload via air (:8792 / proxy :8793) + Next.js HMR (:3000)
#   DEV_FRONTEND_ONLY=1      : Next.js HMR (:3000) proxying /api/* to prod backend (:8790 by default)
#   DEV_BACKEND_ONLY=1       : Go backend hot-reload via air (:8792 / proxy :8793) only
#
# Usage:
#   ./scripts/dev-linux.sh start
#   ./scripts/dev-linux.sh stop
#   ./scripts/dev-linux.sh restart
#   ./scripts/dev-linux.sh status
#   ./scripts/dev-linux.sh logs
#   ./scripts/dev-linux.sh fg
set -euo pipefail

REPO_DIR="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/go/bin:/usr/local/go/bin:${PATH}"

DEV_WEB_PORT="${DEV_WEB_PORT:-3000}"
DEV_API_PORT="${DEV_API_PORT:-8792}"
DEV_FRONTEND_ONLY="${DEV_FRONTEND_ONLY:-0}"
DEV_BACKEND_ONLY="${DEV_BACKEND_ONLY:-0}"

if [ "${DEV_FRONTEND_ONLY}" = "1" ]; then
  DEV_API_TARGET="${AUTOPENTEST_API:-http://127.0.0.1:8790}"
else
  DEV_API_TARGET="${AUTOPENTEST_API:-http://127.0.0.1:${DEV_API_PORT}}"
fi

STATE_DIR="${REPO_DIR}/tmp/dev-run"
BACK_PID_FILE="${STATE_DIR}/backend.pid"
WEB_PID_FILE="${STATE_DIR}/web.pid"
BACK_LOG="${STATE_DIR}/backend.log"
WEB_LOG="${STATE_DIR}/web.log"

info() { printf '\033[36m[dev]\033[0m %s\n' "$*"; }
ok()   { printf '\033[32m[ok]\033[0m  %s\n' "$*"; }
warn() { printf '\033[33m[!]\033[0m   %s\n' "$*" >&2; }
die()  { printf '\033[31m[x]\033[0m   %s\n' "$*" >&2; exit 1; }

is_alive() {
  local pidfile="$1"
  [ -f "$pidfile" ] || return 1
  local pid
  pid="$(cat "$pidfile" 2>/dev/null || true)"
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null
}

stop_group() {
  local pidfile="$1" name="$2"
  if [ ! -f "$pidfile" ]; then
    return 0
  fi
  local pid
  pid="$(cat "$pidfile" 2>/dev/null || true)"
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    info "Stopping ${name} (pid=${pid})..."
    kill -TERM -- "-${pid}" 2>/dev/null || kill -TERM "$pid" 2>/dev/null || true
    for _ in 1 2 3 4 5; do
      kill -0 "$pid" 2>/dev/null || break
      sleep 0.5
    done
    if kill -0 "$pid" 2>/dev/null; then
      kill -KILL -- "-${pid}" 2>/dev/null || kill -KILL "$pid" 2>/dev/null || true
    fi
  fi
  rm -f "$pidfile"
}

export_dev_env() {
  export ARTEX_CONFIG="${REPO_DIR}/config.json"
  export ARTEX_JWT_KEY_DIR="${REPO_DIR}/keys"
  export ARTEX_ALLOW_UNISOLATED=1
  export ARTEX_SANDBOX=off
  export ARTEX_OUTPUT_LANG="${ARTEX_OUTPUT_LANG:-zh-CN}"
  export AUTOPENTEST_API="${DEV_API_TARGET}"
}

check_prereqs() {
  mkdir -p "${STATE_DIR}" "${REPO_DIR}/data" "${REPO_DIR}/keys"
  chmod 700 "${REPO_DIR}/keys" 2>/dev/null || true
  if [ "${DEV_FRONTEND_ONLY}" != "1" ]; then
    [ -f "${REPO_DIR}/config.json" ] || die "Missing ${REPO_DIR}/config.json (dev database config)"
    command -v go >/dev/null 2>&1 || die "Go not found in PATH"
    command -v air >/dev/null 2>&1 || die "air not found (install via: go install github.com/air-verse/air@latest)"
  fi
  if [ "${DEV_BACKEND_ONLY}" != "1" ]; then
    command -v npm >/dev/null 2>&1 || die "npm not found in PATH"
    [ -d "${REPO_DIR}/web/node_modules" ] || die "Missing web/node_modules (run: cd ${REPO_DIR}/web && npm ci --ignore-scripts)"
  fi
}

cmd_stop() {
  stop_group "${WEB_PID_FILE}" "frontend (next dev)"
  stop_group "${BACK_PID_FILE}" "backend (air)"
  # Also clean up any leftover child binary from air
  pkill -f "${REPO_DIR}/tmp/artex-dev" 2>/dev/null || true
  ok "Dev stack stopped."
}

cmd_start() {
  check_prereqs
  export_dev_env
  cd "${REPO_DIR}"

  if [ "${DEV_FRONTEND_ONLY}" != "1" ]; then
    if is_alive "${BACK_PID_FILE}"; then
      info "Backend (air) already running (pid=$(cat "${BACK_PID_FILE}"))"
    else
      info "Starting Go backend hot-reload via air on :${DEV_API_PORT}..."
      setsid air -c "${REPO_DIR}/scripts/air.toml" >"${BACK_LOG}" 2>&1 < /dev/null &
      echo $! > "${BACK_PID_FILE}"
      for _ in $(seq 1 30); do
        if curl -fsS -m 2 "http://127.0.0.1:${DEV_API_PORT}/api/health" >/dev/null 2>&1; then
          break
        fi
        sleep 1
      done
      if curl -fsS -m 2 "http://127.0.0.1:${DEV_API_PORT}/api/health" >/dev/null 2>&1; then
        ok "Backend ready: http://127.0.0.1:${DEV_API_PORT}/api/health"
      else
        warn "Backend did not respond within 30s; inspect ${BACK_LOG}"
      fi
    fi
  fi

  if [ "${DEV_BACKEND_ONLY}" != "1" ]; then
    if is_alive "${WEB_PID_FILE}"; then
      info "Frontend (next dev) already running (pid=$(cat "${WEB_PID_FILE}"))"
    else
      info "Starting Next.js HMR dev server on 0.0.0.0:${DEV_WEB_PORT} (AUTOPENTEST_API=${DEV_API_TARGET})..."
      (
        cd "${REPO_DIR}/web"
        exec setsid env AUTOPENTEST_API="${DEV_API_TARGET}" npx next dev -H 0.0.0.0 -p "${DEV_WEB_PORT}" >"${WEB_LOG}" 2>&1 < /dev/null
      ) &
      echo $! > "${WEB_PID_FILE}"
      for _ in $(seq 1 30); do
        if curl -fsS -m 2 -o /dev/null "http://127.0.0.1:${DEV_WEB_PORT}/" 2>/dev/null; then
          break
        fi
        sleep 1
      done
      if curl -fsS -m 2 -o /dev/null "http://127.0.0.1:${DEV_WEB_PORT}/" 2>/dev/null; then
        ok "Frontend ready: http://0.0.0.0:${DEV_WEB_PORT} (proxy -> ${DEV_API_TARGET})"
      else
        warn "Frontend did not respond within 30s; inspect ${WEB_LOG}"
      fi
    fi
  fi
}

cmd_fg() {
  check_prereqs
  export_dev_env
  cmd_stop >/dev/null 2>&1 || true
  cd "${REPO_DIR}"
  cleanup() { kill 0 2>/dev/null || true; }
  trap cleanup EXIT INT TERM

  if [ "${DEV_FRONTEND_ONLY}" != "1" ]; then
    info "Starting backend (air) on :${DEV_API_PORT}..."
    air -c "${REPO_DIR}/scripts/air.toml" &
  fi
  if [ "${DEV_BACKEND_ONLY}" != "1" ]; then
    info "Starting frontend (next dev) on :${DEV_WEB_PORT} -> ${DEV_API_TARGET}..."
    (cd "${REPO_DIR}/web" && AUTOPENTEST_API="${DEV_API_TARGET}" npx next dev -H 0.0.0.0 -p "${DEV_WEB_PORT}") &
  fi
  wait
}

cmd_status() {
  if is_alive "${BACK_PID_FILE}"; then
    printf "backend (air)      : RUNNING (pid=%s)\n" "$(cat "${BACK_PID_FILE}")"
  else
    printf "backend (air)      : STOPPED\n"
  fi
  if is_alive "${WEB_PID_FILE}"; then
    printf "frontend (next dev): RUNNING (pid=%s)\n" "$(cat "${WEB_PID_FILE}")"
  else
    printf "frontend (next dev): STOPPED\n"
  fi
  ss -tlnp 2>/dev/null | grep -E ":${DEV_WEB_PORT}|:${DEV_API_PORT}|:8793" || true
}

cmd_logs() {
  echo "=== Backend log (${BACK_LOG}) ==="
  tail -n 30 "${BACK_LOG}" 2>/dev/null || echo "(no backend log)"
  echo "=== Frontend log (${WEB_LOG}) ==="
  tail -n 30 "${WEB_LOG}" 2>/dev/null || echo "(no frontend log)"
}

case "${1:-status}" in
  start)   cmd_start ;;
  stop)    cmd_stop ;;
  restart) cmd_stop; cmd_start ;;
  status)  cmd_status ;;
  logs)    cmd_logs ;;
  fg)      cmd_fg ;;
  *)       die "Usage: $0 {start|stop|restart|status|logs|fg}" ;;
esac
