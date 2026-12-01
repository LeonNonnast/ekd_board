#!/usr/bin/env bash
set -euo pipefail
container="energy-p1-test-$RANDOM"
# Disposable test credentials, unrelated to any deployment.
docker run --rm -d --name "$container" -e POSTGRES_USER=energy_test -e POSTGRES_PASSWORD=local_test_only -e POSTGRES_DB=energy_test -p 127.0.0.1::5432 postgres:18.3-alpine3.23 >/dev/null
trap 'docker rm -f "$container" >/dev/null' EXIT
for attempt in {1..60}; do
  if docker exec "$container" pg_isready -U energy_test -d energy_test >/dev/null; then break; fi
  sleep 1
done
port=$(docker port "$container" 5432/tcp | cut -d: -f2)
TEST_DATABASE_URL="postgres://energy_test:local_test_only@127.0.0.1:$port/energy_test?sslmode=disable" go test -race -v ./internal/telemetry ./internal/db ./internal/budget ./internal/migrations ./internal/auth ./internal/kpiregistry ./internal/syncer
