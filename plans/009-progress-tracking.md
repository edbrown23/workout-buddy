# 009 · Progress tracking

**Status** Draft

**Dependencies** 008

## Objective

Review performance per exercise over time.

## Requirements and design decisions

Show working and top loads separately alongside reps, RIR, notes and personal records. Keep timed exercises and main versus easy squats distinct.

## Data model

Compute series from completed sets using stable keys. Show actual rep context for load records. Exclude unknown values from numeric comparisons.

## Implementation checklist

- [ ] Define record metrics
- [ ] Build mobile charts and accessible tabular history
- [ ] Handle missing values and empty states

## Acceptance criteria and edge cases

A heavier top triple appears separately from working fives. Corrections update charts and records. Missing RIR never becomes zero.

## Testing strategy

Compare plotted points with hand-calculated fixtures including ties, mixed loads and timed holds.

## Out of scope

Estimated 1RM and coaching

## Open questions

Confirm record definitions before implementation.
