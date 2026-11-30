-- +goose Up
CREATE TABLE application_meta (
    key text PRIMARY KEY,
    value text NOT NULL
);
INSERT INTO application_meta (key, value) VALUES ('foundation', '1');

-- +goose Down
DROP TABLE application_meta;
