-- name: EnsureAccount :exec
INSERT INTO provider_budget_state (account_id) VALUES ($1) ON CONFLICT DO NOTHING;

-- name: LockAccount :one
SELECT blocked_until, probe_until, revision FROM provider_budget_state WHERE account_id = $1 FOR UPDATE;

-- name: RecoveryUntil :one
SELECT recovery_until FROM provider_budget_guard WHERE singleton = true;

-- name: Buckets :many
SELECT bucket_start, used FROM provider_budget WHERE account_id = $1 AND bucket_start >= $2 ORDER BY bucket_start;

-- name: AddUsage :exec
INSERT INTO provider_budget (account_id, bucket_start, used) VALUES ($1, $2, $3)
ON CONFLICT (account_id, bucket_start) DO UPDATE SET used = provider_budget.used + EXCLUDED.used;

-- name: Prune :exec
DELETE FROM provider_budget WHERE account_id = $1 AND bucket_start < $2;

-- name: Block :one
UPDATE provider_budget_state SET blocked_until = greatest(blocked_until, $2::timestamptz), probe_until = '1970-01-01T00:00:00Z', revision = revision + 1 WHERE account_id = $1 RETURNING blocked_until;

-- name: StartProbe :one
UPDATE provider_budget_state SET probe_until = $2, revision = revision + 1 WHERE account_id = $1 RETURNING revision;

-- name: CompleteProbe :exec
UPDATE provider_budget_state SET blocked_until = '1970-01-01T00:00:00Z', probe_until = '1970-01-01T00:00:00Z' WHERE account_id = $1 AND revision = $2;
