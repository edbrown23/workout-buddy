-- name: MatchingImport :one
SELECT source_data=sqlc.arg(payload)::text::jsonb AS identical
FROM imported_sessions WHERE source_date=$1;

-- name: DateOccupied :one
SELECT EXISTS(SELECT 1 FROM workouts WHERE workout_date=$1);

-- name: InsertHistoricalWorkout :one
INSERT INTO workouts(routine_day,workout_date,started_at,completed_at)
VALUES ($1,$2,$3,$3) RETURNING id;

-- name: RememberImport :exec
INSERT INTO imported_sessions(workout_id,source_date,source_data)
VALUES ($1,$2,sqlc.arg(payload)::text::jsonb);

-- name: InsertHistoricalLift :one
INSERT INTO exercise_logs(workout_id,exercise_key,working_lb,request_id,state,rir,notes,prescription)
VALUES ($1,$2,$3,$4,'done',$5,$6,sqlc.arg(snapshot)::text::jsonb) RETURNING id;

-- name: InsertSeed :exec
INSERT INTO imported_loads(exercise_key,weight_lb) VALUES ($1,$2)
ON CONFLICT (exercise_key) DO NOTHING;
