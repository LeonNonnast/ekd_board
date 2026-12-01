-- +goose Up
ALTER TABLE sync_state ADD COLUMN paused_reason text CHECK (paused_reason IN ('key_invalid','scope_revoked','provider_unavailable'));
ALTER TABLE sync_state ADD COLUMN next_attempt_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE sync_state ADD COLUMN increment_due_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE sync_state ADD COLUMN last_success_at timestamptz;
ALTER TABLE measurement ADD COLUMN interval_end_utc timestamptz;
ALTER TABLE sync_state ADD COLUMN completed_requests bigint NOT NULL DEFAULT 0 CHECK(completed_requests>=0);
ALTER TABLE sync_state ADD COLUMN started_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE sync_state ADD COLUMN imported_days bigint NOT NULL DEFAULT 0 CHECK(imported_days>=0);
ALTER TABLE sync_state ADD COLUMN requests_per_day integer NOT NULL DEFAULT 5 CHECK(requests_per_day BETWEEN 3 AND 5);
ALTER TABLE sync_state ADD COLUMN failure_count integer NOT NULL DEFAULT 0 CHECK(failure_count>=0);
CREATE TABLE sync_month (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL,
    installation_id uuid NOT NULL,
    generation bigint NOT NULL,
    month_start date NOT NULL CHECK (extract(day FROM month_start)=1),
    next_day date NOT NULL,
    completed_at timestamptz,
    UNIQUE(account_id,installation_id,generation,month_start),
    FOREIGN KEY(account_id,installation_id) REFERENCES installation(account_id,id) ON DELETE CASCADE,
    CHECK (next_day>=month_start AND next_day<=month_start+interval '1 month')
);
CREATE INDEX sync_month_pending ON sync_month(account_id,installation_id,month_start DESC) WHERE completed_at IS NULL;
-- +goose Down
DROP TABLE sync_month;
ALTER TABLE measurement DROP COLUMN interval_end_utc;
ALTER TABLE sync_state DROP COLUMN paused_reason, DROP COLUMN next_attempt_at, DROP COLUMN increment_due_at, DROP COLUMN last_success_at, DROP COLUMN completed_requests, DROP COLUMN started_at, DROP COLUMN imported_days, DROP COLUMN requests_per_day, DROP COLUMN failure_count;
