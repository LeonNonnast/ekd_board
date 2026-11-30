#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
container="energy-auth-e2e-$RANDOM"
docker run --rm -d --name "$container" -e POSTGRES_USER=energy_test -e POSTGRES_PASSWORD=local_test_only -e POSTGRES_DB=energy_test -p 127.0.0.1::5432 postgres:18.3-alpine3.23 >/dev/null
server_pid=''
(cd web && npm run build -- --mode test)
cleanup() { if test -n "$server_pid"; then kill "$server_pid" 2>/dev/null || true; wait "$server_pid" 2>/dev/null || true; fi; docker rm -f "$container" >/dev/null; }
trap cleanup EXIT
for attempt in {1..60}; do
  if docker exec "$container" pg_isready -U energy_test -d energy_test >/dev/null; then break; fi
  sleep 1
done
port=$(docker port "$container" 5432/tcp | cut -d: -f2)
go build -tags=e2e -o bin/authe2e ./cmd/authe2e
TEST_DATABASE_URL="postgres://energy_test:local_test_only@127.0.0.1:$port/energy_test?sslmode=disable" ./bin/authe2e &
server_pid=$!
wait "$server_pid"
