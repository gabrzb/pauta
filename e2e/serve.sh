#!/usr/bin/env bash
# Serves the app for the e2e tests on its own database, rebuilt from scratch on every run.
set -euo pipefail
cd "$(dirname "$0")/.."

export DATABASE_URL="${E2E_DATABASE_URL:-postgres://pauta:pauta@127.0.0.1:5432/pauta_e2e?sslmode=disable}"
export APP_URL="http://127.0.0.1:${E2E_PORT:-8001}"
# Mail goes out on the request, so the tests read codes from Mailpit without a queue worker.
export QUEUE_CONNECTION=sync

docker compose exec -T postgres createdb -U pauta pauta_e2e 2>/dev/null || true
go run . migrate:fresh --force -n
npm run build
exec go run . serve --host 127.0.0.1 --port "${E2E_PORT:-8001}"
