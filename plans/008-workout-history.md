# 008 · Workout history

**Status** Complete

**Dependencies** 005

## Objective

Browse and correct past sessions on mobile.

## Requirements and design decisions

Show dated summaries and details, with recent sessions accessible from a lift without losing workout position.

## Data model

Read historical snapshots and record corrections transactionally with pending backup revisions.

## Implementation checklist

- [x] Build history and exercise detail views
- [x] Reuse editing controls for sets and summaries
- [x] Refresh affected defaults and backup state

## Acceptance criteria and edge cases

Renamed exercises retain historical labels. Editing an older decision leaves newer choices intact. Imported unknowns remain visible.

## Testing strategy

Test same-day ordering, correction of a mixed session, navigation back to an active card and pending backup revisions. Verify Sheets reconciliation in Plan 007.

## Out of scope

Bulk history deletion

## Open questions

None currently.

## Verification — accepted December 21, 2026

Tested with disposable PGlite and jsdom against the compiled Go server. Checked same-day ordering, exclusion of active workouts, saved labels, missing values, mixed-set and summary corrections, stale-write rollback, revision changes, latest decision selection and inline recent history. Native PostgreSQL and phone layout verification remain outstanding. Plan 007 will compare workout revisions with the last synced revision and verify actual Sheets reconciliation.
