-- +goose Up
CREATE TABLE account (
    id uuid PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE provider_installation (
    provider text NOT NULL CHECK (provider = 'ekd'),
    external_uuid uuid NOT NULL,
    account_id uuid NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    PRIMARY KEY (provider, external_uuid),
    UNIQUE (provider, external_uuid, account_id)
);
CREATE TABLE installation (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    provider text NOT NULL DEFAULT 'ekd',
    external_uuid uuid NOT NULL,
    timezone text NOT NULL DEFAULT 'Europe/Berlin' CHECK (timezone = 'Europe/Berlin'),
    display_name text CHECK (length(display_name) BETWEEN 1 AND 200),
    UNIQUE (account_id, id),
    UNIQUE (provider, external_uuid),
    FOREIGN KEY (provider, external_uuid, account_id) REFERENCES provider_installation(provider, external_uuid, account_id) ON DELETE CASCADE
);
CREATE TABLE credential_verifier (
    account_id uuid NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    version integer NOT NULL CHECK (version > 0),
    verifier bytea NOT NULL CHECK (octet_length(verifier) = 32),
    PRIMARY KEY (account_id, version, verifier)
);
CREATE TABLE session (
    id_hash bytea PRIMARY KEY CHECK (octet_length(id_hash) = 32),
    account_id uuid REFERENCES account(id) ON DELETE CASCADE,
    authorized boolean NOT NULL,
    scope_installations jsonb NOT NULL CHECK (jsonb_typeof(scope_installations) = 'array' AND jsonb_array_length(scope_installations) > 0),
    created_at timestamptz NOT NULL,
    rotated_at timestamptz NOT NULL,
    last_seen timestamptz NOT NULL,
    expires_abs timestamptz NOT NULL,
    expires_idle timestamptz NOT NULL,
    scope_checked_at timestamptz NOT NULL,
    valid_until timestamptz,
    CHECK (NOT authorized OR account_id IS NOT NULL),
    CHECK (expires_idle <= expires_abs)
);
CREATE TABLE preferences (
    account_id uuid PRIMARY KEY REFERENCES account(id) ON DELETE CASCADE,
    value jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(value) = 'object')
);
CREATE TABLE installation_settings (
    account_id uuid NOT NULL,
    installation_id uuid PRIMARY KEY,
    value jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(value) = 'object'),
    FOREIGN KEY (account_id, installation_id) REFERENCES installation(account_id, id) ON DELETE CASCADE
);
CREATE TABLE audit_event (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    event_type text NOT NULL CHECK (event_type IN ('login', 'account_conflict', 'key_change', 'logout')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX session_expiry ON session(expires_idle);

-- +goose Down
DROP TABLE audit_event, installation_settings, preferences, session, credential_verifier, installation, provider_installation, account;
