-- +goose Up
CREATE TABLE credential_key_version (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    version integer NOT NULL CHECK (version > 0)
);
CREATE TABLE sync_consent (
    account_id uuid PRIMARY KEY REFERENCES account(id) ON DELETE CASCADE,
    version text NOT NULL,
    text_hash text NOT NULL CHECK (length(text_hash) = 64),
    terms jsonb NOT NULL,
    granted_at timestamptz NOT NULL,
    revoked_at timestamptz,
    deletion_due_at timestamptz,
    generation bigint NOT NULL CHECK (generation > 0)
);
CREATE TABLE stored_credential (
    account_id uuid PRIMARY KEY REFERENCES sync_consent(account_id) ON DELETE CASCADE,
    ciphertext bytea NOT NULL CHECK (octet_length(ciphertext) > 16),
    nonce bytea NOT NULL CHECK (octet_length(nonce) = 12),
    key_version integer NOT NULL CHECK (key_version > 0),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE energy_interval (
    account_id uuid NOT NULL,
    installation_id uuid NOT NULL,
    channel text NOT NULL CHECK (channel IN ('pv','house','total_load','grid_import','grid_export','battery_charge','battery_discharge','wallbox','heat_pump','heating_rod')),
    start_utc timestamptz NOT NULL,
    end_utc timestamptz NOT NULL CHECK (end_utc > start_utc),
    energy_wh double precision CHECK (energy_wh >= 0 AND energy_wh < 'Infinity'::float8),
    quality text NOT NULL CHECK (quality IN ('complete','partial','unavailable','invalid')),
    consent_generation bigint NOT NULL CHECK (consent_generation > 0),
    source_ref text NOT NULL,
    fetched_at timestamptz NOT NULL,
    PRIMARY KEY (account_id, installation_id, channel, start_utc, end_utc),
    FOREIGN KEY (account_id, installation_id) REFERENCES installation(account_id,id) ON DELETE CASCADE,
    CHECK (energy_wh IS NOT NULL OR quality IN ('unavailable','invalid'))
);
CREATE TABLE measurement (
    account_id uuid NOT NULL,
    installation_id uuid NOT NULL,
    channel text NOT NULL CHECK (channel = 'battery_soc'),
    timestamp_utc timestamptz NOT NULL,
    value double precision CHECK (value >= 0 AND value <= 100),
    unit text NOT NULL CHECK (unit = '%'),
    quality text NOT NULL CHECK (quality IN ('complete','partial','unavailable','invalid')),
    consent_generation bigint NOT NULL CHECK (consent_generation > 0),
    source_ref text NOT NULL,
    fetched_at timestamptz NOT NULL,
    PRIMARY KEY (account_id, installation_id, channel, timestamp_utc),
    FOREIGN KEY (account_id, installation_id) REFERENCES installation(account_id,id) ON DELETE CASCADE,
    CHECK (value IS NOT NULL OR quality IN ('unavailable','invalid'))
);
CREATE TABLE sync_state (
    account_id uuid NOT NULL REFERENCES sync_consent(account_id) ON DELETE CASCADE,
    installation_id uuid NOT NULL,
    stream text NOT NULL,
    generation bigint NOT NULL CHECK (generation > 0),
    watermark timestamptz,
    lease_owner uuid,
    lease_until timestamptz,
    PRIMARY KEY (account_id, installation_id, stream),
    FOREIGN KEY (account_id, installation_id) REFERENCES installation(account_id,id) ON DELETE CASCADE,
    CHECK ((lease_owner IS NULL) = (lease_until IS NULL))
);
CREATE TABLE sync_consent_event (
    account_id uuid NOT NULL REFERENCES account(id) ON DELETE CASCADE,
    generation bigint NOT NULL,
    version text NOT NULL,
    text_hash text NOT NULL,
    terms jsonb NOT NULL,
    granted_at timestamptz NOT NULL,
    revoked_at timestamptz,
    PRIMARY KEY (account_id,generation)
);
-- Database enforcement also protects future import adapters from omitting Fence.
-- +goose StatementBegin
CREATE FUNCTION enforce_sync_consent() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE consent sync_consent%ROWTYPE; incoming_generation bigint;
BEGIN
    IF TG_TABLE_NAME = 'sync_state' THEN incoming_generation := NEW.generation;
    ELSE incoming_generation := NEW.consent_generation; END IF;
    SELECT * INTO consent FROM sync_consent WHERE account_id=NEW.account_id FOR UPDATE;
    IF NOT FOUND OR consent.revoked_at IS NOT NULL OR consent.generation <> incoming_generation
       OR NOT (consent.terms->'installationIds' @> to_jsonb(NEW.installation_id::text)) THEN
        RAISE EXCEPTION 'sync consent revoked or changed' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER energy_consent BEFORE INSERT OR UPDATE ON energy_interval FOR EACH ROW EXECUTE FUNCTION enforce_sync_consent();
CREATE TRIGGER measurement_consent BEFORE INSERT OR UPDATE ON measurement FOR EACH ROW EXECUTE FUNCTION enforce_sync_consent();
CREATE TRIGGER state_consent BEFORE INSERT OR UPDATE ON sync_state FOR EACH ROW EXECUTE FUNCTION enforce_sync_consent();
-- +goose Down
DROP TABLE sync_consent_event, sync_state, measurement, energy_interval, stored_credential, sync_consent, credential_key_version;

DROP FUNCTION enforce_sync_consent();
