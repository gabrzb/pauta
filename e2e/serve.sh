#!/usr/bin/env bash
# Serves the app for the e2e tests on its own database, rebuilt from scratch on every run.
set -euo pipefail
cd "$(dirname "$0")/.."

export DATABASE_URL="${E2E_DATABASE_URL:-postgres://pauta:pauta@127.0.0.1:5432/pauta_e2e?sslmode=disable}"
export APP_URL="http://127.0.0.1:${E2E_PORT:-8001}"
# Mail and broadcasts go out on the request, so the tests need no queue worker.
export QUEUE_CONNECTION=sync
export SETUP_TOKEN=token-e2e
# Its own Reverb, on a port apart from development's; the build bakes the key into the assets.
export BROADCAST_CONNECTION=reverb REVERB_APP_ID=pauta-e2e REVERB_APP_KEY=pauta-e2e-key REVERB_APP_SECRET=pauta-e2e-secret
export REVERB_HOST=127.0.0.1 REVERB_PORT="${E2E_REVERB_PORT:-8081}" REVERB_SCHEME=http
export VITE_REVERB_APP_KEY="$REVERB_APP_KEY" VITE_REVERB_HOST="$REVERB_HOST" VITE_REVERB_PORT="$REVERB_PORT" VITE_REVERB_SCHEME=http

docker compose exec -T postgres createdb -U pauta pauta_e2e 2>/dev/null || true
go run . migrate:fresh --force -n
npm run build
go build -o storage/framework/e2e-app .
[ -z "${E2E_SEED:-}" ] || storage/framework/e2e-app db:seed --force -n
storage/framework/e2e-app reverb:start --quiet --host 127.0.0.1 --port "$REVERB_PORT" &
trap 'kill $!' EXIT
storage/framework/e2e-app serve --host 127.0.0.1 --port "${E2E_LISTEN_PORT:-${E2E_PORT:-8001}}"
