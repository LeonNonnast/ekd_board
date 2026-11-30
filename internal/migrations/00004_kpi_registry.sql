-- +goose Up
CREATE TABLE kpi_definition (
    id text NOT NULL CHECK (id ~ '^[A-Z][A-Z0-9_]{1,39}$'),
    version bigint NOT NULL CHECK (version > 0),
    hash text NOT NULL CHECK (hash ~ '^[a-f0-9]{64}$'),
    yaml text NOT NULL CHECK (octet_length(yaml) <= 65536),
    status text NOT NULL CHECK (status IN ('imported','disabled','active','inactive')),
    activated_at timestamptz,
    PRIMARY KEY (id, version),
    UNIQUE (id, version, hash)
);
CREATE TABLE kpi_generation (
    generation bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    previous_generation bigint REFERENCES kpi_generation(generation),
    rollback_target bigint REFERENCES kpi_generation(generation),
    operation text NOT NULL CHECK (operation IN ('initialize','activate','rollback')),
    subject text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE kpi_manifest (
    generation bigint NOT NULL REFERENCES kpi_generation(generation),
    id text NOT NULL,
    version bigint NOT NULL,
    hash text NOT NULL,
    PRIMARY KEY (generation, id),
    FOREIGN KEY (id,version,hash) REFERENCES kpi_definition(id,version,hash)
);
CREATE TABLE kpi_registry (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    generation bigint NOT NULL REFERENCES kpi_generation(generation)
);
WITH initial AS (
    INSERT INTO kpi_generation(operation,subject) VALUES ('initialize','') RETURNING generation
) INSERT INTO kpi_registry(generation) SELECT generation FROM initial;
-- +goose StatementBegin
CREATE FUNCTION kpi_immutable_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_TABLE_NAME = 'kpi_definition' AND TG_OP = 'UPDATE' THEN
        IF ROW(NEW.id,NEW.version,NEW.hash,NEW.yaml) IS DISTINCT FROM ROW(OLD.id,OLD.version,OLD.hash,OLD.yaml)
            OR (OLD.status = 'disabled' AND NEW.status <> 'disabled') THEN
            RAISE EXCEPTION 'immutable KPI definition';
        END IF;
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'immutable KPI history';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER kpi_definition_immutable BEFORE UPDATE OR DELETE ON kpi_definition FOR EACH ROW EXECUTE FUNCTION kpi_immutable_history();
CREATE TRIGGER kpi_generation_immutable BEFORE UPDATE OR DELETE ON kpi_generation FOR EACH ROW EXECUTE FUNCTION kpi_immutable_history();
CREATE TRIGGER kpi_manifest_immutable BEFORE UPDATE OR DELETE ON kpi_manifest FOR EACH ROW EXECUTE FUNCTION kpi_immutable_history();

-- Published manifests cannot gain additional historical members either.
-- +goose StatementBegin
CREATE FUNCTION kpi_manifest_new_generation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.generation <= (SELECT generation FROM kpi_registry WHERE singleton) THEN
        RAISE EXCEPTION 'immutable published KPI manifest';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER kpi_manifest_insert BEFORE INSERT ON kpi_manifest FOR EACH ROW EXECUTE FUNCTION kpi_manifest_new_generation();

-- +goose Down
DROP TABLE kpi_registry;
DROP TABLE kpi_manifest;
DROP TABLE kpi_generation;
DROP TABLE kpi_definition;
DROP FUNCTION kpi_immutable_history();
DROP FUNCTION kpi_manifest_new_generation();
