#!/usr/bin/env bash
# Disposable PostgreSQL only. Never accepts a deployment URL or backup file.
set -euo pipefail
cd "$(dirname "$0")/.."
container="energy-restore-$RANDOM"
work=$(mktemp -d)
pid=""
cleanup() { if test -n "$pid"; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi; docker rm -f "$container" >/dev/null 2>&1 || true; rm -rf "$work"; }
trap cleanup EXIT
umask 077
docker run --rm -d --name "$container" -e POSTGRES_USER=energy_test -e POSTGRES_PASSWORD=local_test_only -e POSTGRES_DB=source -p 127.0.0.1::5432 postgres:18.3-alpine3.23 >/dev/null
for attempt in {1..60}; do
 if docker exec "$container" pg_isready -U energy_test -d source >/dev/null 2>&1; then break; fi
 sleep 1
done
port=$(docker port "$container" 5432/tcp | cut -d: -f2)
go build -o "$work/server" ./cmd/server
migrate() { env -u SESSION_SECRET -u CREDENTIAL_MASTER_KEY -u METRICS_TOKEN APP_ENV=test PROVIDER=sim DATABASE_URL="postgres://energy_test:local_test_only@127.0.0.1:$port/$1?sslmode=disable" "$work/server" --migrate-only; }
migrate source
docker exec "$container" psql -X -v ON_ERROR_STOP=1 -U energy_test -d source -c "INSERT INTO application_meta VALUES ('restore_probe','synthetic restore evidence');" >/dev/null
# Custom dump includes Goose and River migration metadata, constraints and data.
docker exec "$container" pg_dump -U energy_test -d source --format=custom --no-owner --no-acl > "$work/backup.dump"
docker exec "$container" createdb -U energy_test restored
docker exec -i "$container" pg_restore -U energy_test -d restored --exit-on-error --no-owner --no-acl < "$work/backup.dump"
for name in source restored; do
 docker exec "$container" pg_dump -U energy_test -d "$name" --schema-only --no-owner --no-acl | sed '/^\\restrict /d; /^\\unrestrict /d' > "$work/$name.schema"
done
cmp "$work/source.schema" "$work/restored.schema"
migrate restored
migrate restored
test "$(docker exec "$container" psql -XAt -U energy_test -d restored -c "SELECT value FROM application_meta WHERE key='restore_probe'")" = 'synthetic restore evidence'
test "$(docker exec "$container" psql -XAt -U energy_test -d restored -c "SELECT max(version_id) FROM goose_db_version WHERE is_applied")" = 8
test "$(docker exec "$container" psql -XAt -U energy_test -d restored -c 'SELECT count(*)>0 FROM river_migration')" = t
http_port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')
env -u SESSION_SECRET -u CREDENTIAL_MASTER_KEY -u METRICS_TOKEN APP_ENV=test PROVIDER=sim PORT="$http_port" DATABASE_URL="postgres://energy_test:local_test_only@127.0.0.1:$port/restored?sslmode=disable" "$work/server" > "$work/server.log" 2>&1 &
pid=$!
for attempt in {1..60}; do
 if curl -fsS "http://127.0.0.1:$http_port/readyz" >/dev/null 2>&1; then break; fi
 sleep 1
done
curl -fsS "http://127.0.0.1:$http_port/healthz" >/dev/null
curl -fsS "http://127.0.0.1:$http_port/readyz" >/dev/null
printf 'Restore into fresh PostgreSQL 18 database, schema, data, migration idempotency and HTTP readiness verified\n'
