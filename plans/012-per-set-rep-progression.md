# 012 · Per-set rep progression

**Status** Complete — accepted by Eric December 22, 2026

**Dependencies** 009

## Objective

Show double progression: build reps across working sets at a fixed weight, increase weight, then rebuild reps. Replace the session-best reps chart rather than removing the Reps view.

## Requirements and design decisions

- Keep the Weight/Reps switch for loaded rep exercises and the existing Weight view.
- In the Reps view, draw one labeled trend line per working-set position in recorded order: Set 1, Set 2, Set 3, and so on. Do not rank sets by reps or collapse them to a session maximum or total.
- Render set lines as vertically stacked, labeled mini-charts with the same rep scale and session positions, so equal rep counts never hide another set's line. Numbered segment markers identify load labels beneath each chart.
- Mark weight changes and start a new labeled segment when weight changes, rather than connecting rep counts across different loads. Label the initial load too. Use actual recorded loads, not current routine prescriptions.
- The normal case is one weight across all working sets. For occasional mixed-weight sessions, retain each set's actual load and break the affected set-position line when its load changes; do not invent a shared session load.
- Keep top sets separate from working-set lines and clearly identified in session details.
- Keep exact weight × reps for every set in the existing accessible session history, including RIR and notes.
- Bodyweight rep exercises use the per-set Reps view. Distinguish bodyweight from unknown load; unknown values must not imply a known constant weight.
- Missing set positions are absent, not zero; do not connect a line across a session where that position is missing.
- Preserve timed-exercise seconds charts, exercise selection, empty states and existing `view=reps` URLs.
- No changes to recorded data, logging, imports or backups; no data migration.

## Implementation checklist

- [x] Replace session-best reps plotting with working-set-position series.
- [x] Add load labels and segment boundaries, including mixed and unknown loads.
- [x] Keep top sets separate and preserve exact session details and existing Weight/seconds views.
- [x] Update affected tests and user documentation.
- [x] Demonstrate mobile Progress with synthetic progression cycles and edge cases.

## Acceptance criteria and edge cases

- At a constant weight, sessions of 6/6/4, 6/6/5 and 6/6/6 show Set 1 and Set 2 holding at six and Set 3 rising from four to six. All series remain identifiable when values overlap.
- A subsequent weight increase with lower reps starts a labeled segment; rebuilding reps at that load remains connected within the segment.
- Mixed-weight sessions display exact per-set loads and do not falsely suggest a uniform session weight.
- Bodyweight and unknown-load records remain distinguishable; missing sets never appear as zero.
- Top sets never become numbered working sets. Top-only sessions retain their exact history without fabricating working-set points.
- Weight charts retain separate working/top series; timed exercises retain seconds charts.
- History corrections update rep points, load labels and segment boundaries.
- Exercise switching, direct `view=reps` URLs, empty history and HTMX navigation work.
- Labels and series are readable on mobile, with exact values available without hover or color-only identification.
- No recorded data is changed or deleted.

## Testing strategy

Run narrow affected progress tests using synthetic constant-load progression, weight increases, mixed loads, overlapping series, missing sets, bodyweight, unknown loads and top-only sessions. Verify actual mobile rendering and HTMX exercise/metric switching, including the existing Weight and seconds views. Demonstrate a full build-reps / add-weight / rebuild-reps cycle. Leave implementation uncommitted for Eric's review.

## Out of scope

Total-reps scores, estimated strength scores, coaching, automatic weight increases and changes to workout logging.

## Verification — December 22, 2026

- Six focused Go tests passed: page rendering, existing weight peaks and timed/bodyweight metrics, rep progression cycles, mixed loads/missing sets and unknown/bodyweight/top-only histories.
- Ran the real application against an isolated local PostgreSQL cluster containing only synthetic fixtures; Google Sheets backup was disabled.
- Verified mobile rendering at 390px and 320px, with no page-level horizontal overflow. Equal rep counts remain visible in separate panels; narrow charts scroll horizontally.
- Browser checks exercised a 6/6/4 → 6/6/5 → 6/6/6 cycle followed by a weight increase and rebuilding reps, direct `view=reps` navigation, HTMX metric/exercise switching, empty history, mixed weights, missing sets, unknown loads, bodyweight, top-only history and unchanged Weight/seconds charts.
- Saved a synthetic set correction through History and confirmed both the rep point and load-segment boundary changed on returning to Progress.
- Eric accepted the implementation and authorized committing and pushing it December 22, 2026. Desktop browser mobile emulation was used; no physical-phone verification.
