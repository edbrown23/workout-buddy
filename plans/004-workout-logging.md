# 004 · Workout and set logging

**Status** Complete

**Dependencies** 002, 003

## Objective

Resume workouts and persist each set immediately.

## Requirements and design decisions

Prioritize unfinished sessions, otherwise suggest the local weekday or show a picker. Allow switching routines, adding configured exercises and keeping multiple cards open.

## Data model

Store session date, routine and timestamps. Snapshot each exercise prescription and working default. Store position, type, actual load and reps or seconds per set. Distinguish bodyweight from an unknown load.

## Implementation checklist

- [x] Create and resume sessions
- [x] Persist one-tap and custom counts with retry-safe request IDs
- [x] Add inline top sets without changing the working default
- [x] Support weight changes, edits, deletion and extra sets

## Acceptance criteria and edge cases

Reloading preserves every saved set. Changing weight affects only later entries. Any mix of top and working sets is allowed. Failed saves remain visibly unconfirmed.

## Testing strategy

Test repeated submissions, interrupted requests, two open cards, per-side holds and mid-session YAML edits against Postgres.

## Out of scope

Timers, offline queue and enforcing prescribed set counts

## Open questions

None currently.

## Verification — accepted December 21, 2026

One unfinished workout per routine. Each exercise card has a single-use request ID rotated atomically with its write. A stale submission returns 409 and prompts a reload. Stored amounts use the snapshotted exercise unit. Zero pounds denotes bodyweight and NULL denotes unknown.

Go build, vet and integration tests passed with disposable PGlite. Tested lost-response replay, invalid-write rollback, per-side seconds, corrections, mixed loads, session switching and changed YAML. A jsdom smoke test exercised HTMX against the compiled server, including preserving an open second card and showing a failed-save warning. Native PostgreSQL and physical phone testing remain unverified. Completion belongs to 005.
