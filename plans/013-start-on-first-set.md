# 013 · Start workouts on the first saved set

**Status** Complete — accepted by Eric December 23, 2026

**Dependencies** 004, 005

## Objective

Let the lifter look at any routine without creating a workout. A workout exists, and gets its date, only once its first set is saved.

## Background

Every routine button posts `op=start`, which inserts a workout dated today and snapshots its exercises. Picking the same routine later resumes that unfinished row with its original date. Looking at tomorrow's routine the night before therefore records tomorrow's workout under the wrong date.

## Requirements and design decisions

- Picking a routine is a read-only page, `/?day=Tuesday`. It shows the usual cards, weights and last-time results, marked "Not started".
- If the routine already has an unfinished workout, picking it opens that workout. Looking at it changes nothing.
- The first saved set (quick tap, custom count or top set) creates the workout, snapshots the exercises and records the set in one transaction, dated that day.
- The Workout tab opens the unfinished workout that was last changed, so previewing another day does not lose your place.
- Before the first set, hide Set weight, Skip, Add exercise and Finish workout. A weight typed beforehand is saved with the first set.

## Implementation checklist

- [x] Add the preview page and change the routine buttons from POST to GET
- [x] Create the workout on the first set, then refresh the screen with the tapped exercise still open
- [x] Reset the date when logging into a workout with no sets, and add the cleanup migration
- [x] Update tests that rely on `op=start`, plus the README

## Acceptance criteria and edge cases

- Previewing writes nothing. Previewing on Monday and logging on Tuesday produces a workout dated Tuesday.
- Repeated first tap: if the workout already exists, return the current "Reload" 409 instead of logging the set twice.
- A failed first save leaves no workout behind.
- All sets deleted: the next set logged resets the workout date to that day.
- Leftover empty workouts: a one-time migration deletes unfinished workouts with no sets. This drops any weights or skips saved in them.
- Resuming a workout that has sets keeps its date and its original prescriptions.

## Testing strategy

Integration tests against disposable PostgreSQL for each criterion above. Check the preview and first set in a mobile-sized browser using synthetic data.

## Out of scope

- An unfinished workout that has sets still resumes with its original date, even a week later.
- Editing workout dates in History.

## Verification — December 23, 2026

- Integration tests against disposable PostgreSQL cover previews that write nothing, rejected first saves, two racing first taps, dating, resuming with changed YAML, emptied workouts and the cleanup migration.
- In desktop Chrome at 390px with touch emulation and synthetic data, checked preview, first and second sets, switching routines without losing the current workout, a stale second tab and finishing a workout.
- That check found the tapped card jumping off screen after the first set. It now stays in place.
- The migration has not run against real data, and no physical phone was used.
- Eric accepted the implementation and authorized committing and pushing it December 23, 2026.
