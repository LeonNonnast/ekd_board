-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public;
CREATE TABLE tariff (
    account_id uuid NOT NULL,
    installation_id uuid NOT NULL,
    valid_from timestamptz NOT NULL,
    valid_until timestamptz,
    import_ct_per_kwh bigint CHECK (import_ct_per_kwh BETWEEN 0 AND 100000000),
    export_ct_per_kwh bigint CHECK (export_ct_per_kwh BETWEEN 0 AND 100000000),
    PRIMARY KEY (account_id, installation_id, valid_from),
    FOREIGN KEY (account_id, installation_id) REFERENCES installation(account_id, id) ON DELETE CASCADE,
    CHECK (valid_until IS NULL OR valid_from < valid_until),
    EXCLUDE USING gist (installation_id public.gist_uuid_ops WITH =, tstzrange(valid_from, valid_until, '[)') WITH &&)
);
COMMENT ON COLUMN tariff.import_ct_per_kwh IS 'Hundredths of one cent per kWh; NULL means unknown';
COMMENT ON COLUMN tariff.export_ct_per_kwh IS 'Hundredths of one cent per kWh; NULL means unknown';
-- +goose Down
DROP TABLE tariff;
-- Shared PostgreSQL extension deliberately remains installed.
