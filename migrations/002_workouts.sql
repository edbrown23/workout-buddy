-- +goose Up
CREATE TABLE workouts (
 id bigserial PRIMARY KEY,
 routine_day text NOT NULL,
 workout_date date NOT NULL,
 started_at timestamptz NOT NULL DEFAULT now(),
 touched_at timestamptz NOT NULL DEFAULT now(),
 completed_at timestamptz
);
CREATE UNIQUE INDEX active_routine ON workouts (routine_day) WHERE completed_at IS NULL;

CREATE TABLE exercise_logs (
 id bigserial PRIMARY KEY,
 workout_id bigint NOT NULL REFERENCES workouts,
 exercise_key text NOT NULL,
 prescription jsonb NOT NULL,
 working_lb double precision CHECK (working_lb >= 0),
 request_id text NOT NULL,
 UNIQUE(workout_id, exercise_key)
);

CREATE TABLE workout_sets (
 id bigserial PRIMARY KEY,
 exercise_id bigint NOT NULL REFERENCES exercise_logs,
 position_no integer NOT NULL CHECK (position_no > 0),
 is_top boolean NOT NULL,
 weight_lb double precision CHECK (weight_lb >= 0),
 amount integer NOT NULL CHECK (amount > 0),
 recorded_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(exercise_id, position_no)
);

-- +goose Down
DROP TABLE workout_sets, exercise_logs, workouts;
