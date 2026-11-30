-- +goose Up
-- Counters are independent of credentials and energy-data consent. Account UUIDs
-- will be supplied by the identity resolver; this migration creates no identity.
CREATE TABLE provider_budget_state (
    account_id uuid PRIMARY KEY,
    blocked_until timestamptz NOT NULL DEFAULT '1970-01-01T00:00:00Z',
    probe_until timestamptz NOT NULL DEFAULT '1970-01-01T00:00:00Z',
    revision bigint NOT NULL DEFAULT 0
);
CREATE TABLE provider_budget (
    account_id uuid NOT NULL REFERENCES provider_budget_state(account_id) ON DELETE CASCADE,
    bucket_start timestamptz NOT NULL,
    used bigint NOT NULL CHECK (used >= 0),
    PRIMARY KEY (account_id, bucket_start),
    CHECK (extract(epoch FROM bucket_start) % 900 = 0)
);
-- Empty/recreated counters cannot establish unused upstream capacity.
CREATE TABLE provider_budget_guard (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    recovery_until timestamptz NOT NULL
);
INSERT INTO provider_budget_guard (recovery_until) VALUES (CURRENT_TIMESTAMP + interval '1 hour');

-- +goose Down
DROP TABLE provider_budget;
DROP TABLE provider_budget_state;
DROP TABLE provider_budget_guard;
