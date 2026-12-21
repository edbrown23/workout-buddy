# 005 · Exercise and workout completion

**Status** Complete

**Dependencies** 004

## Objective

Capture one summary per exercise and carry forward the chosen weight.

## Requirements and design decisions

Display prior performance and notes. Offer hold, configurable increments and custom absolute weight. Show the resulting load before saving. Allow early finish, skips and reopening.

## Data model

Store a single numeric RIR, notes, explicit next load and completion state. Use the latest dated completed decision for that exercise key. Preserve zero separately from missing values.

## Implementation checklist

- [x] Build completion form and next-card advance
- [x] Handle skipped and optional exercises
- [x] Finalize sessions with unfinished work clearly identified
- [x] Restore last decision on the next session

## Acceptance criteria and edge cases

A top set never determines next weight. Skipping does not erase a prior choice. Easy and main squat decisions stay independent.

## Testing strategy

Test mixed weights, hold, fractional increments, bodyweight, backdated sessions and finishing with optional cards untouched.

## Out of scope

Recommendations, per-set RIR and separate recovery fields

## Open questions

None currently.

## Verification — accepted December 21, 2026

The completion form appears after any set. Saving a workout requires explicit confirmation for untouched exercises and blocks unfinished logged exercises. Only finalized sessions contribute previous notes and next loads.

Disposable PGlite tests covered mixed sets, fractional and zero weights, skipped lifts, backdated decisions, separate squat variations, reopening and early completion. A jsdom check against the compiled Go server covered increment selection, saving notes and zero RIR, automatic advancement and reopening. Native PostgreSQL and phone verification remain outstanding.
