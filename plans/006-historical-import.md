# 006 · Historical import

**Status** Complete

**Dependencies** 005, 008

## Objective

Bring Training Log only into Postgres without altering the source.

## Requirements and design decisions

Exclude Previous Log at Eric’s request. Carry blank weekdays forward from the preceding lift within a session. Use a private review file for explicit corrections. Anchor blank dates to the latest explicit Monday plus weekday offset. Respect explicit dates. Flag missing anchors, mismatches and ambiguous weeks. Never infer sets from free text.

## Data model

Map aliases to stable keys, split comma-separated reps, retain raw RIR ranges, decisions, rest and notes. Track source references for safe reruns. Seed current Lift Controls separately from history.

## Implementation checklist

- [x] Read private input outside Git
- [x] Build a dry run reporting totals, overlaps and unresolved rows
- [x] Review exceptions before transactional import
- [x] Reconcile counts and next loads

## Acceptance criteria and edge cases

Monday Dec 7, 2026 yields Thursday Dec 10 and Friday Dec 11. An initial dated Thursday is retained and following unanchored rows are flagged. Reimport adds no duplicates.

## Testing strategy

Use synthetic multiweek fixtures with blanks, date-formatted RIR, duplicate rows and malformed counts. Test rollback.

## Out of scope

Writing to the original workbook or guessing missing data

## Open questions

Reviewed dates, extra top set, zero attempt, negative rep and uncertain load with Eric. Keep row-level overrides outside Git.

## Verification — importer accepted December 21, 2026

Training Log and Lift Controls preview completed with reviewed overrides. Previous Log excluded. No writes to the user database or source workbook. Synthetic PGlite checks covered reruns, conflict rollback, zero seed fallback, mixed sets and history retrieval. Compare the live database totals after an authorized apply. Native PostgreSQL application remains pending.
