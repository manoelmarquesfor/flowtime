-- +goose Up
ALTER TABLE usuario ADD COLUMN dt_login TIMESTAMP;
-- +goose Down
ALTER TABLE usuario DROP COLUMN dt_login;
