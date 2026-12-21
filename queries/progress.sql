-- name: ProgressExercises :many
SELECT DISTINCT ON (e.exercise_key) e.exercise_key, e.prescription
FROM exercise_logs e JOIN workouts w ON w.id=e.workout_id
WHERE w.completed_at IS NOT NULL AND e.state='done'
ORDER BY e.exercise_key,w.workout_date DESC,w.completed_at DESC,w.id DESC;

-- name: ProgressSets :many
SELECT w.workout_date, e.id AS exercise_id, e.prescription, e.rir, e.notes,
       s.is_top, s.weight_lb, s.amount
FROM workouts w JOIN exercise_logs e ON e.workout_id=w.id
LEFT JOIN workout_sets s ON s.exercise_id=e.id
WHERE w.completed_at IS NOT NULL AND e.state='done' AND e.exercise_key=$1
ORDER BY w.workout_date,w.completed_at,w.id,s.position_no;
