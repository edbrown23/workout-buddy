# 004 · Workout and set logging

**Status** Draft

**Dependencies** 002, 003

## Objective

Resume workouts and persist each set immediately.

## Requirements and design decisions

Prioritize unfinished sessions, otherwise suggest the local weekday or show a picker. Allow switching routines, adding configured exercises and keeping multiple cards open.

## Data model

Store session date, routine and timestamps. Snapshot each exercise prescription and working default. Store position, type, actual load and reps or seconds per set. Distinguish bodyweight from an unknown load.

## Implementation checklist

- [ ] Create and resume sessions
- [ ] Persist one-tap and custom counts with retry-safe request IDs
- [ ] Add inline top sets without changing the working default
- [ ] Support weight changes, edits, deletion and extra sets

## Acceptance criteria and edge cases

Reloading preserves every saved set. Changing weight affects only later entries. Any mix of top and working sets is allowed. Failed saves remain visibly unconfirmed.

## Testing strategy

Test repeated submissions, interrupted requests, two open cards, per-side holds and mid-session YAML edits against Postgres.

## Out of scope

Timers, offline queue and enforcing prescribed set counts

## Open questions

None currently.
