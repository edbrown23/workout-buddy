# 006 · Historical import

**Status** Draft

**Dependencies** 005, 008

## Objective

Bring both Training Log and Previous Log into Postgres without altering the source.

## Requirements and design decisions

Inspect each layout separately. Anchor blank dates to the latest explicit Monday plus weekday offset. Respect explicit dates. Flag missing anchors, mismatches and ambiguous weeks. Never infer sets from free text.

## Data model

Map aliases to stable keys, split comma-separated reps, retain raw RIR ranges, decisions, rest and notes. Track source references for safe reruns. Seed current Lift Controls separately from history.

## Implementation checklist

- [ ] Read private input outside Git
- [ ] Build a dry run reporting totals, overlaps and unresolved rows
- [ ] Review exceptions before transactional import
- [ ] Reconcile counts and next loads

## Acceptance criteria and edge cases

Monday Dec 7, 2026 yields Thursday Dec 10 and Friday Dec 11. An initial dated Thursday is retained and following unanchored rows are flagged. Reimport adds no duplicates.

## Testing strategy

Use synthetic multiweek fixtures with blanks, date-formatted RIR, duplicate tabs and malformed counts. Test rollback.

## Out of scope

Writing to the original workbook or guessing missing data

## Open questions

Resolve ambiguous source rows during dry run.
