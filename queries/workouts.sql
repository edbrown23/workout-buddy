-- name: CurrentWorkout :one
SELECT * FROM workouts WHERE completed_at IS NULL ORDER BY touched_at DESC, id DESC LIMIT 1;

-- name: OpenWorkout :one
SELECT * FROM workouts WHERE routine_day=$1 AND completed_at IS NULL;

-- name: StartWorkout :one
INSERT INTO workouts(routine_day,workout_date) VALUES ($1,$2)
ON CONFLICT (routine_day) WHERE completed_at IS NULL DO NOTHING
RETURNING id;

-- name: DateEmptyWorkout :exec
UPDATE workouts SET workout_date=$2, started_at=clock_timestamp()
WHERE workouts.id=$1 AND NOT EXISTS (
  SELECT 1 FROM workout_sets s JOIN exercise_logs e ON e.id=s.exercise_id WHERE e.workout_id=workouts.id
);

-- name: TouchWorkout :one
UPDATE workouts SET touched_at=clock_timestamp() WHERE id=$1 AND completed_at IS NULL RETURNING id;

-- name: AddExercise :exec
INSERT INTO exercise_logs(workout_id,exercise_key,prescription,working_lb,request_id)
VALUES ($1,$2,sqlc.arg(prescription)::text::jsonb,$3,$4) ON CONFLICT (workout_id,exercise_key) DO NOTHING;

-- name: ListExercises :many
SELECT * FROM exercise_logs WHERE workout_id=$1 ORDER BY id;

-- name: ListSets :many
SELECT * FROM workout_sets WHERE exercise_id=$1 ORDER BY position_no;

-- name: ClaimCard :one
UPDATE exercise_logs SET request_id=sqlc.arg(next_token)
WHERE id=$1 AND workout_id=$2 AND request_id=sqlc.arg(token) RETURNING *;

-- name: WorkingWeight :exec
UPDATE exercise_logs SET working_lb=$2 WHERE id=$1;

-- name: RecordSet :exec
INSERT INTO workout_sets(exercise_id,position_no,is_top,weight_lb,amount)
VALUES ($1,(SELECT coalesce(max(s.position_no),0)+1 FROM workout_sets s WHERE s.exercise_id=$1),$2,$3,$4);

-- name: EditSet :execrows
UPDATE workout_sets SET is_top=$3,weight_lb=$4,amount=$5 WHERE id=$1 AND exercise_id=$2;

-- name: DeleteSet :execrows
DELETE FROM workout_sets WHERE id=$1 AND exercise_id=$2;
