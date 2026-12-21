-- +goose Up
ALTER TABLE workouts ADD COLUMN revision bigint NOT NULL DEFAULT 1;
CREATE INDEX completed_sessions ON workouts (workout_date DESC, completed_at DESC, id DESC)
WHERE completed_at IS NOT NULL;

-- +goose Down
DROP INDEX completed_sessions;
ALTER TABLE workouts DROP COLUMN revision;
