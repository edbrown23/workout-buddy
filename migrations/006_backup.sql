-- +goose Up
CREATE TABLE sheet_backups (
    workbook text PRIMARY KEY,
    synced_version text,
    synced_at timestamptz
);
-- +goose Down
DROP TABLE sheet_backups;
