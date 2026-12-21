-- +goose Up
CREATE TABLE imported_sessions (
  workout_id bigint PRIMARY KEY REFERENCES workouts,
  source_date date UNIQUE NOT NULL,
  source_data jsonb NOT NULL
);
CREATE TABLE imported_loads (
  exercise_key text PRIMARY KEY,
  weight_lb double precision NOT NULL CHECK (weight_lb >= 0)
);
-- +goose Down
DROP TABLE imported_sessions, imported_loads;
