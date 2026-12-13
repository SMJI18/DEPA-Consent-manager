#!/usr/bin/env sh
# Run the API and browser suites against a dedicated, initialized local database.
set -eu
: "${DEMO_DATABASE_URL:?Set the URL of a disposable local database}"
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d)
api_pid=
web_pid=
cleanup() {
  if [ -n "$api_pid" ]; then kill "$api_pid" 2>/dev/null || true; fi
  if [ -n "$web_pid" ]; then kill "$web_pid" 2>/dev/null || true; fi
  if [ -z "${KEEP_SMOKE_OUTPUT:-}" ]; then
    rm -f "$work/api" "$work/provider" "$work/api.log" "$work/web.log" "$work/fixture.json" "$work/mail/"*
    rmdir "$work/mail" "$work"
  else
    printf 'Smoke test logs and private fixtures: %s\n' "$work"
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
mkdir -m 700 "$work/mail"
export APP_ENV=development
export DEV_EMAIL_DIR="$work/mail"
export JWT_SECRET="$(openssl rand -hex 32)"
export DATABASE_URL="$DEMO_DATABASE_URL"
export PORT=18080 BIND_HOST=127.0.0.1
export DEMO_API_URL=http://127.0.0.1:18080
export E2E_FIXTURE_FILE="$work/fixture.json"
export DEMO_PROVIDER_BINARY="$work/provider"
export VITE_API_URL=http://127.0.0.1:18080
export E2E_FRONTEND_URL=http://127.0.0.1:5173
export CORS_ORIGINS=http://127.0.0.1:5173
(
  cd "$root/Backend"
  go build -o "$work/api" .
  go build -o "$work/provider" ./cmd/education-provider
)
(
  cd "$work"
  exec ./api
) > "$work/api.log" 2>&1 &
api_pid=$!
(
  cd "$root/frontend"
  exec node node_modules/vite/bin/vite.js --host 127.0.0.1 --strictPort
) > "$work/web.log" 2>&1 &
web_pid=$!
ready() {
  count=0
  until curl -fsS "$1" >/dev/null 2>&1; do
    count=$((count+1))
    if [ "$count" -ge 30 ]; then return 1; fi
    sleep 1
  done
}
if ! ready "$VITE_API_URL/health" || ! ready "$E2E_FRONTEND_URL" || ! kill -0 "$api_pid" "$web_pid" 2>/dev/null; then
  cat "$work/api.log" "$work/web.log"
  exit 1
fi
cd "$root"
node scripts/demo.mjs
if [ "${DEMO_SKIP_BROWSER:-0}" != 1 ]; then
  npm --prefix frontend run test:e2e
fi
