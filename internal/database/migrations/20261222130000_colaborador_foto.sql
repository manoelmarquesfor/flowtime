-- +goose Up
ALTER TABLE colaboradores ADD COLUMN foto BLOB;
-- +goose Down
ALTER TABLE colaboradores DROP COLUMN foto;
