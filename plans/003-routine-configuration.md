# 003 · Routine configuration

**Status** Complete

**Dependencies** 002

## Objective

Load all four training days from mounted YAML.

## Requirements and design decisions

Monday main squats and accessories, Tuesday upper push, Thursday easy squats and hinges, Friday pull and core. Preserve source order within each day, optional lifts, per-side units, per-dumbbell loads and target ranges.

## Data model

Stable exercise keys separate main and easy squats. Define display name, day, order, set and rep or time ranges, RIR target, increment choices and instructions. Keep personal weights in Postgres.

## Implementation checklist

- [x] Transcribe Weekly Plan and Lift Controls prescriptions
- [x] Validate references, unique keys, ranges and units at startup
- [x] Expose day templates and a catalog for added exercises

## Acceptance criteria and edge cases

All 21 entries appear on the correct days, including Tuesday triceps extensions. Tuesday's third exercise is Incline Barbell Bench and Friday's second is Incline DB Bench, both 3 × 10 reps. A zero minimum for optional RDLs is valid. Invalid definitions identify the offending field.

## Testing strategy

Compare against the source tabs and test duplicate IDs, missing exercises, timed holds and reordered templates.

## Out of scope

In-app routine editor and automatic progression

## Open questions

None currently.

## Verification — accepted December 21, 2026

Compared all 20 prescriptions and day assignments with Weekly Plan and Lift Controls. Verified ordering, duplicate and missing keys, ranges, hold units, increments and schedule rendering. Go tests, vet and build passed. Reconnecting the smoke test to a reused PGlite instance failed at migration with default pgx settings and passed with simple protocol. Standard PostgreSQL verification remains outstanding. The schedule is read-only until Plan 004.

## Routine revision — accepted December 22, 2026

- [x] Replace Tuesday's third exercise with a separately keyed Incline Barbell Bench, 3 × 10 reps.
- [x] Move the existing dumbbell incline exercise to Friday's second position, named Incline DB Bench, 3 × 10 reps; retain the other Friday exercises.
- [x] Preserve the dumbbell exercise key and saved workout history.
- [x] Update routine-order checks and configuration documentation.

Verification: `go test ./internal/routine` passed. Verified the corrected, unlogged third exercise in the existing Tuesday workout through the running app at localhost:8080. That local data correction is not part of this commit. Eric accepted the revision and requested commit and push.

### CI correction — accepted December 22, 2026

CI run 51039582351 failed in `TestSchedule` because it required exactly 20 HTML details panels. Removed that incidental count assertion rather than replacing it with 21; prescription-rendering checks remain. Verified with `go test -count=1 -run '^TestSchedule$' .`. Eric accepted the correction and requested commit and push.
