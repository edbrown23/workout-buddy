-- name: HistoryPage :many
SELECT w.id,w.routine_day,w.workout_date,w.completed_at, EXISTS(SELECT 1 FROM imported_sessions i WHERE i.workout_id=w.id) AS imported,
       count(DISTINCT e.id) FILTER (WHERE e.state='done') AS lifts,
       count(s.id) AS sets
FROM workouts w
LEFT JOIN exercise_logs e ON e.workout_id=w.id
LEFT JOIN workout_sets s ON s.exercise_id=e.id
WHERE w.completed_at IS NOT NULL
GROUP BY w.id
ORDER BY w.workout_date DESC,w.completed_at DESC,w.id DESC
LIMIT 11 OFFSET sqlc.arg(skip_rows);

-- name: RecentLifts :many
SELECT sqlc.embed(e),w.workout_date
FROM exercise_logs e JOIN workouts w ON w.id=e.workout_id
WHERE e.exercise_key=$1 AND e.state='done' AND w.completed_at IS NOT NULL
ORDER BY w.workout_date DESC,w.completed_at DESC,w.id DESC LIMIT 5;

-- name: CompletedWorkout :one
SELECT id FROM workouts WHERE id=$1 AND completed_at IS NOT NULL;

-- name: ReviseCompleted :one
UPDATE workouts SET revision=revision+1
WHERE id=$1 AND completed_at IS NOT NULL RETURNING revision;

-- name: SeedLoad :one
SELECT weight_lb FROM imported_loads WHERE exercise_key=$1;
