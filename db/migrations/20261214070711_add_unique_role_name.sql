-- +goose Up
CREATE UNIQUE INDEX role_name_key ON role (name);

-- +goose Down
DROP INDEX IF EXISTS role_name_key;
