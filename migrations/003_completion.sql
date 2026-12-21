-- +goose Up
ALTER TABLE exercise_logs
  ADD COLUMN state text NOT NULL DEFAULT 'active' CHECK (state IN ('active','done','skipped')),
  ADD COLUMN rir integer CHECK (rir >= 0),
  ADD COLUMN notes text NOT NULL DEFAULT '',
  ADD COLUMN next_lb double precision CHECK (next_lb >= 0);
CREATE INDEX exercise_history ON exercise_logs (exercise_key, workout_id) WHERE state='done';

-- +goose Down
DROP INDEX exercise_history;
ALTER TABLE exercise_logs DROP COLUMN state, DROP COLUMN rir, DROP COLUMN notes, DROP COLUMN next_lb;
