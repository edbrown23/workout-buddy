-- +goose Up
-- Establish the version history before feature-specific tables arrive.
SELECT 1;

-- +goose Down
SELECT 1;
