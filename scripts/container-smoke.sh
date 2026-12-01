#!/usr/bin/env bash
set -euo pipefail
trap 'printf "Container smoke failed at line %s\n" "$LINENO" >&2' ERR
cd "$(dirname "$0")/.."
suffix="$RANDOM"
work=$(mktemp -d)
umask 077
network="energy-smoke-$suffix"
postgres="energy-smoke-db-$suffix"
server="energy-smoke-web-$suffix"
cleanup() { rm -rf "$work"; docker rm -f "$server" "$postgres" >/dev/null 2>&1 || true; docker network rm "$network" >/dev/null 2>&1 || true; }
trap cleanup EXIT
docker network create "$network" >/dev/null
docker run --rm -d --name "$postgres" --network "$network" -e POSTGRES_USER=energy_test -e POSTGRES_PASSWORD=local_test_only -e POSTGRES_DB=energy_test postgres:18.3-alpine3.23 >/dev/null
for attempt in {1..60}; do
  if docker exec "$postgres" pg_isready -U energy_test -d energy_test >/dev/null; then break; fi
  sleep 1
done
# Disposable secrets, never deployment credentials.
secret=$(printf 'synthetic-only-32-byte-secret-00' | base64 | tr -d '\n')
subnet=$(docker network inspect -f '{{(index .IPAM.Config 0).Subnet}}' "$network")
docker run -d --name "$server" --network "$network" -p 127.0.0.1::8080 -e APP_ENV=test -e PROVIDER=sim -e SESSION_SECRET="$secret" -e CREDENTIAL_MASTER_KEY="$secret" -e METRICS_TOKEN="$secret" -e PUBLIC_BASE_URL=https://smoke.example.test -e TRUSTED_PROXY_CIDRS="$subnet" -e DATABASE_URL="postgres://energy_test:local_test_only@$postgres/energy_test?sslmode=disable" energy-dashboard:p1 >/dev/null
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
test "$(curl -sS -o /dev/null -w '%{http_code}' -H 'Host: smoke.example.test' -H 'X-Forwarded-Proto: https' "$base/v1/not-implemented")" = 401
# Fresh counters intentionally refuse login during recovery; never skip this in production.
test "$(curl -sS -o "$work/recovery.json" -w '%{http_code}' -H 'Host: smoke.example.test' -H 'X-Forwarded-Proto: https' -H 'Origin: https://smoke.example.test' -H 'X-CSRF-Protection: 1' -H 'Content-Type: application/json' --data '{"apiKey":"v1_1_synthetic_smoke"}' "$base/v1/auth/login")" = 429
python3 -c 'import json,sys; assert json.load(open(sys.argv[1]))["code"]=="service_starting"' "$work/recovery.json"
# Isolated synthetic database only. Exercise post-recovery login without waiting an hour.
docker exec "$postgres" psql -X -v ON_ERROR_STOP=1 -U energy_test -d energy_test -c "UPDATE provider_budget_guard SET recovery_until=now()-interval '1 hour'" >/dev/null
curl -fsS -D "$work/login.headers" -o /dev/null -H 'Host: smoke.example.test' -H 'X-Forwarded-Proto: https' -H 'Origin: https://smoke.example.test' -H 'X-CSRF-Protection: 1' -H 'Content-Type: application/json' --data '{"apiKey":"v1_1_synthetic_smoke"}' "$base/v1/auth/login"
python3 - "$work" <<'PYCOOKIE'
import pathlib,sys
p=pathlib.Path(sys.argv[1])
for line in (p/'login.headers').read_text().splitlines():
 if line.lower().startswith('set-cookie: __host-energy_session='):
  (p/'cookie.header').write_text('Cookie: '+line.split(': ',1)[1].split(';',1)[0]+'\n')
assert (p/'cookie.header').is_file()
PYCOOKIE
curl -fsS -H @"$work/cookie.header" -H 'Host: smoke.example.test' -H 'X-Forwarded-Proto: https' "$base/v1/installations" > "$work/installations.json"
id=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))[0]["id"])' "$work/installations.json")
stream_exit=0
curl -fsSN --max-time 24 -H @"$work/cookie.header" -H 'Host: smoke.example.test' -H 'X-Forwarded-Proto: https' "$base/v1/installations/$id/live/events" > "$work/events" 2> "$work/curl.log" || stream_exit=$?
test "$stream_exit" = 28
grep -q '^event: snapshot' "$work/events"
grep -q '^event: heartbeat' "$work/events"
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/metrics")" = 401
test "$(curl -sS -o /dev/null -w '%{http_code}' -H @"$work/cookie.header" "$base/metrics")" = 401
printf 'Authorization: Bearer %s\n' "$secret" > "$work/metrics.header"
curl -fsS -D "$work/metrics.headers" -H @"$work/metrics.header" "$base/metrics" > "$work/metrics"
grep -q 'energy_database_bytes [1-9]' "$work/metrics"
grep -qi 'content-security-policy:' "$work/metrics.headers"
grep -qi 'permissions-policy:' "$work/metrics.headers"
printf 'Simulator login, recovery error, SSE snapshot/heartbeat and protected metrics verified\n'
docker exec "$server" sh -c 'test "$(id -u)" = 10001 && ! command -v node && test -f /etc/ssl/certs/ca-certificates.crt && test -f /usr/share/zoneinfo/Europe/Berlin'
docker stop -t 15 "$postgres" >/dev/null
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/readyz")" = 503
test "$(curl -sS -o /dev/null -w '%{http_code}' "$base/healthz")" = 200
docker stop -t 15 "$server" >/dev/null
test "$(docker inspect -f '{{.State.ExitCode}}' "$server")" = 0
printf 'Non-root, no Node, CA/tzdata and graceful stop verified\n'
