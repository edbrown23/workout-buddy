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

All 20 entries appear on the correct days, including Tuesday triceps extensions. A zero minimum for optional RDLs is valid. Invalid definitions identify the offending field.

## Testing strategy

Compare against the source tabs and test duplicate IDs, missing exercises, timed holds and reordered templates.

## Out of scope

In-app routine editor and automatic progression

## Open questions

None currently.

## Verification — accepted December 21, 2026

Compared all 20 prescriptions and day assignments with Weekly Plan and Lift Controls. Verified ordering, duplicate and missing keys, ranges, hold units, increments and schedule rendering. Go tests, vet and build passed. Reconnecting the smoke test to a reused PGlite instance failed at migration with default pgx settings and passed with simple protocol. Standard PostgreSQL verification remains outstanding. The schedule is read-only until Plan 004.
