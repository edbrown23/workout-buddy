-- +goose Up
-- Opening a routine used to create a workout. Those never logged into carry a stale date.
DELETE FROM exercise_logs WHERE workout_id IN (
  SELECT w.id FROM workouts w WHERE w.completed_at IS NULL AND NOT EXISTS (
    SELECT 1 FROM workout_sets s JOIN exercise_logs e ON e.id=s.exercise_id WHERE e.workout_id=w.id
  )
);
DELETE FROM workouts w WHERE w.completed_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM exercise_logs e WHERE e.workout_id=w.id);

-- +goose Down
