-- name: LockInstallation :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(anchor)::text, 0));

-- name: FindAccounts :many
SELECT DISTINCT account_id FROM provider_installation WHERE provider = 'ekd' AND external_uuid = ANY(string_to_array(sqlc.arg(scope)::text, ',')::uuid[]) ORDER BY account_id;

-- name: CreateAccount :exec
INSERT INTO account(id) VALUES ($1);

-- name: BindInstallation :exec
INSERT INTO provider_installation(provider, external_uuid, account_id) VALUES ('ekd', $1, $2) ON CONFLICT DO NOTHING;

-- name: CreateInstallation :exec
INSERT INTO installation(id, account_id, external_uuid) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: CreatePreferences :exec
INSERT INTO preferences(account_id) VALUES ($1) ON CONFLICT DO NOTHING;

-- name: CreateSettings :exec
INSERT INTO installation_settings(account_id, installation_id) SELECT i.account_id, i.id FROM installation i WHERE i.account_id = $1 AND i.external_uuid = ANY(string_to_array(sqlc.arg(scope)::text, ',')::uuid[]) ON CONFLICT DO NOTHING;

-- name: VerifierKnown :one
SELECT EXISTS(SELECT 1 FROM credential_verifier WHERE account_id = $1 AND version = $2 AND verifier = $3);

-- name: BindVerifier :exec
INSERT INTO credential_verifier(account_id, version, verifier) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: Audit :exec
INSERT INTO audit_event(account_id, event_type) VALUES ($1, $2);

-- name: CreateSession :exec
INSERT INTO session(id_hash, account_id, authorized, scope_installations, created_at, rotated_at, last_seen, expires_abs, expires_idle, scope_checked_at, valid_until)
VALUES ($1, $2, $3, $4, $5, $5, $5, $6, $7, $5, $8);

-- name: LoadSession :one
SELECT * FROM session WHERE id_hash = $1 FOR UPDATE;

-- name: DeleteSession :exec
DELETE FROM session WHERE id_hash = $1;

-- name: TouchSession :exec
UPDATE session SET last_seen = $2, expires_idle = $3 WHERE id_hash = $1;

-- name: RotateSession :exec
UPDATE session SET id_hash = $2, rotated_at = $3 WHERE id_hash = $1;

-- name: RefreshScope :exec
UPDATE session SET scope_installations = $2, scope_checked_at = $3 WHERE id_hash = $1;

-- name: ListScopedInstallations :many
SELECT id, external_uuid FROM installation WHERE account_id = $1 AND external_uuid = ANY(string_to_array(sqlc.arg(scope)::text, ',')::uuid[]) ORDER BY id;

-- name: BudgetAccountsForVerifier :many
SELECT account_id FROM credential_verifier WHERE version = $1 AND verifier = $2 ORDER BY account_id;

-- name: RecoveryUntil :one
SELECT recovery_until FROM provider_budget_guard WHERE singleton = true;

-- name: GetPreferences :one
SELECT value FROM preferences WHERE account_id = $1;

-- name: SavePreferences :exec
UPDATE preferences SET value = sqlc.arg(value)::jsonb || jsonb_build_object('loginCount', COALESCE((preferences.value->>'loginCount')::bigint, 0), 'arrivalDismissed', COALESCE((preferences.value->>'arrivalDismissed')::boolean, false) OR COALESCE((sqlc.arg(value)::jsonb->>'arrivalDismissed')::boolean, false)) WHERE account_id = $1;

-- name: GetSettings :one
SELECT value FROM installation_settings WHERE account_id = $1 AND installation_id = $2;

-- name: SaveSettings :exec
UPDATE installation_settings SET value = $3 WHERE account_id = $1 AND installation_id = $2;

-- name: RenameInstallation :exec
UPDATE installation SET display_name = $3 WHERE account_id = $1 AND id = $2;

-- name: ScopedNames :many
SELECT id, COALESCE(display_name, '')::text AS name FROM installation WHERE account_id = $1 AND external_uuid = ANY(string_to_array(sqlc.arg(scope)::text, ',')::uuid[]);

-- name: GetTariffs :many
SELECT * FROM tariff WHERE account_id = $1 AND installation_id = $2 ORDER BY valid_from;

-- name: DeleteTariffs :exec
DELETE FROM tariff WHERE account_id = $1 AND installation_id = $2;

-- name: InsertTariff :exec
INSERT INTO tariff(account_id, installation_id, valid_from, valid_until, import_ct_per_kwh, export_ct_per_kwh) VALUES ($1, $2, $3, $4, $5, $6);

-- name: LockAccountSettings :exec
SELECT id FROM account WHERE id = $1 FOR UPDATE;
