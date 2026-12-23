# 014 · Routine update

**Status** Complete — accepted by Eric December 23, 2026

**Dependencies** 003

## Objective

Update the Tuesday, Thursday and Friday routines and add new exercises to the catalog.

## Requirements and design decisions

- Tuesday: remove DB Overhead Triceps Extension.
- Thursday: Romanian Deadlift, the third exercise, becomes required. Hanging Leg Raise replaces Side Plank as the fourth exercise and is also required.
- Friday: remove Plank and Lying Leg Raise. Hammer Curl stays last.
- Add DB Skullcrushers and Bicep 21s to the catalog only, not to a day.
- Exercises removed from a day stay in the catalog, so they can still be added to any workout.

Proposed prescriptions, not specified in the request:

- Romanian Deadlift: 3 × 8 reps, RIR 3. This was 0–3 sets; required exercises can't have a zero minimum. Instructions no longer call it optional.
- Hanging Leg Raise: 3 × 8–12 reps, bodyweight, RIR 2.
- DB Skullcrushers: 3 × 10–12 reps, weight per dumbbell, RIR 2, 2.5 lb increments.
- Bicep 21s: 3 × 21 reps, total bar weight, RIR 1, 2.5 lb increments. One set is 7 lower-half, 7 upper-half and 7 full reps, logged as 21.

## Implementation checklist

- [x] Update routine.yaml, including instructions that mention a removed day or pairing
- [x] Update the routine-order and schedule tests that expect the old exercises
- [x] After acceptance, copy routine.yaml to the home lab repository, which holds the live copy

## Acceptance criteria and edge cases

- Each day lists the exercises above in order, and both new exercises appear under Add exercise.
- Existing exercise keys are unchanged, so history, progress and carried-forward weights are preserved.
- A workout already in progress keeps its saved exercises and prescriptions. The new routine applies to the next one.

## Testing strategy

Go tests for order, required status and catalog entries. Check the three days and Add exercise in a mobile-sized browser using synthetic data.

## Out of scope

Changes to Monday, application code or the database.

## Verification — December 23, 2026

- Go tests, including the integration tests against disposable PostgreSQL, cover day order, required status, catalog entries and schedule rendering. Zero-minimum support for optional exercises now has its own test because Romanian Deadlift no longer exercises it.
- In the running app with synthetic data, checked Tuesday, Thursday and Friday, logged a Hanging Leg Raise set, and added DB Skullcrushers and Bicep 21s to that workout.
- The mobile check used a narrow desktop Chrome window. No physical phone was used.
- Eric accepted the implementation and authorized pushing it and the live routine December 23, 2026.
