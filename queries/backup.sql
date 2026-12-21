-- name: BackupVersion :one
SELECT coalesce(string_agg(w.id::text || ':' || w.revision::text, ',' ORDER BY w.id),'')::text AS version
FROM workouts w WHERE w.completed_at IS NOT NULL;

-- name: BackupState :one
SELECT * FROM sheet_backups WHERE workbook=$1;

-- name: BeginBackup :exec
INSERT INTO sheet_backups (workbook) VALUES ($1)
ON CONFLICT (workbook) DO UPDATE SET synced_version=NULL;

-- name: FinishBackup :exec
UPDATE sheet_backups SET synced_version=$2, synced_at=clock_timestamp() WHERE workbook=$1;

-- name: BackupRows :many
SELECT w.id AS workout_id, w.workout_date, w.routine_day,
       e.id AS exercise_id,e.exercise_key,e.prescription,e.state,e.rir,e.notes,e.next_lb,
       s.id AS set_id, s.position_no,s.is_top,s.weight_lb,s.amount
FROM workouts w JOIN exercise_logs e ON e.workout_id=w.id
LEFT JOIN workout_sets s ON s.exercise_id=e.id
WHERE w.completed_at IS NOT NULL
ORDER BY w.workout_date,w.completed_at,w.id,e.id,s.position_no;
