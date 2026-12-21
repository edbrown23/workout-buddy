-- name: PreviousExercise :one
SELECT e.* FROM exercise_logs e JOIN workouts w ON w.id=e.workout_id
WHERE e.exercise_key=$1 AND e.state='done' AND w.completed_at IS NOT NULL
ORDER BY w.workout_date DESC, w.completed_at DESC, w.id DESC LIMIT 1;

-- name: LastDecision :one
SELECT e.next_lb FROM exercise_logs e JOIN workouts w ON w.id=e.workout_id
WHERE e.exercise_key=$1 AND e.state='done' AND w.completed_at IS NOT NULL AND e.next_lb IS NOT NULL
ORDER BY w.workout_date DESC, w.completed_at DESC, w.id DESC LIMIT 1;

-- name: SaveSummary :one
UPDATE exercise_logs SET state=$2, rir=$3, notes=$4, next_lb=$5
WHERE id=$1 RETURNING *;

-- name: SkipRemaining :exec
UPDATE exercise_logs SET state='skipped', next_lb=NULL, notes='', rir=NULL
WHERE workout_id=$1 AND state='active';

-- name: FinishWorkout :exec
UPDATE workouts SET completed_at=clock_timestamp() WHERE id=$1;
