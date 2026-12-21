# 009 · Progress tracking

**Status** Complete

**Dependencies** 008

## Objective

Review performance per exercise over time.

## Requirements and design decisions

Show working and top loads separately alongside reps, RIR and notes. Keep timed exercises and main versus easy squats distinct.

## Data model

Compute series from completed sets using stable keys. Show the actual rep count for each load. Exclude unknown values from numeric comparisons.

## Implementation checklist

- [x] Show session bests separately for working and top sets
- [x] Build mobile charts and accessible tabular history
- [x] Handle missing values and empty states

## Acceptance criteria and edge cases

A heavier top triple appears separately from working fives. Corrections update charts and session history. Missing RIR never becomes zero.

## Testing strategy

Compare plotted points with hand-calculated fixtures including ties, mixed loads and timed holds.

## Out of scope

All-time personal records (deferred in the [roadmap](000-project-overview.md)), estimated 1RM and coaching.

## Verification — accepted December 21, 2026

Tested session peaks, mixed weights, ties, missing loads, separate same-day workouts and timed holds. The disposable database and HTMX checks covered corrections, top-only data and switching metrics.
