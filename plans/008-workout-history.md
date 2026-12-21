# 008 · Workout history

**Status** Approved

**Dependencies** 005

## Objective

Browse and correct past sessions on mobile.

## Requirements and design decisions

Show dated summaries and details, with recent sessions accessible from a lift without losing workout position.

## Data model

Read historical snapshots and record corrections transactionally with pending backup revisions.

## Implementation checklist

- [ ] Build history and exercise detail views
- [ ] Reuse editing controls for sets and summaries
- [ ] Refresh affected defaults and backup state

## Acceptance criteria and edge cases

Renamed exercises retain historical labels. Editing an older decision leaves newer choices intact. Imported unknowns remain visible.

## Testing strategy

Test same-day ordering, correction of a mixed session, navigation back to an active card and pending backup revisions. Verify Sheets reconciliation in Plan 007.

## Out of scope

Bulk history deletion

## Open questions

None currently.
