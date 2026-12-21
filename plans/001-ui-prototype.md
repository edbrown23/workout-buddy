# 001 · Mobile workout prototype

**Status** Draft

**Dependencies** None

## Objective

Validate one-handed logging with the four planned routines and synthetic history.

## Requirements and design decisions

Use dark collapsible cards, large buttons, lime accents and Workout, History and Progress navigation. Keep several cards open for supersets. Show previous sets, notes and next planned weight.

## Data model

Use disposable state for sessions, ordered sets and exercise summaries. No server persistence.

## Implementation checklist

- [ ] Build the daily picker, resume flow and optional exercise picker
- [ ] Add target-centered rep buttons, custom input, timed holds and editable working weight
- [ ] Model top sets, corrections, skips, early finish and extra sets
- [ ] Show single RIR, notes, manual next weight and collapsed summaries

## Acceptance criteria and edge cases

On a phone, log 225 × 3 as a top set and 205 × 5 as working sets with one tap per normal set. Finish after two or three working sets. The top set never changes the working default.

## Testing strategy

Walk through Monday, a Friday superset, Thursday holds and an unscheduled day. Verify advancing cards preserves other open exercises.

## Out of scope

Real data, backend and functioning analytics

## Open questions

Review the mobile flow with Eric before porting it.
