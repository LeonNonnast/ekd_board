#!/usr/bin/env bash
set -euo pipefail
suffix="$RANDOM"
network="energy-smoke-$suffix"
postgres="energy-smoke-db-$suffix"
server="energy-smoke-web-$suffix"
cleanup() { docker rm -f "$server" "$postgres" >/dev/null 2>&1 || true; docker network rm "$network" >/dev/null 2>&1 || true; }
trap cleanup EXIT
docker network create "$network" >/dev/null
docker run --rm -d --name "$postgres" --network "$network" -e POSTGRES_USER=energy_test -e POSTGRES_PASSWORD=local_test_only -e POSTGRES_DB=energy_test postgres:18.3-alpine3.23 >/dev/null
for attempt in {1..60}; do
  if docker exec "$postgres" pg_isready -U energy_test -d energy_test >/dev/null; then break; fi
  sleep 1
done
docker run -d --name "$server" --network "$network" -p 127.0.0.1::8080 -e APP_ENV=test -e DATABASE_URL="postgres://energy_test:local_test_only@$postgres/energy_test?sslmode=disable" energy-dashboard:p1 >/dev/null
port=$(docker port "$server" 8080/tcp | cut -d: -f2)
base="http://127.0.0.1:$port"
for attempt in {1..60}; do
  if curl -fsS "$base/healthz" >/dev/null 2>&1; then break; fi
  sleep 1
done
for path in /healthz /readyz / /beispiel /hilfe /sw.js /manifest.webmanifest /app/login /app/anmelden /app/anlagen /app/jetzt /impressum /datenschutz; do
  code=$(curl -sS -o /dev/null -w '%{http_code}' "$base$path")
  test "$code" = 200
  printf '%s %s\n' "$path" "$code"
done
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/v1/not-implemented")" = 404
docker exec "$server" sh -c 'test "$(id -u)" = 10001 && ! command -v node && test -f /etc/ssl/certs/ca-certificates.crt && test -f /usr/share/zoneinfo/Europe/Berlin'
docker stop -t 15 "$postgres" >/dev/null
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/readyz")" = 503
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/healthz")" = 200
docker stop -t 15 "$server" >/dev/null
test "$(docker inspect -f '{{.State.ExitCode}}' "$server")" = 0
printf 'Non-root, no Node, CA/tzdata and graceful stop verified\n'
