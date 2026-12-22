# 012 · Remove the Progress reps view

**Status** Draft — awaiting Eric's explicit approval

**Dependencies** 009

## Objective

Remove the reps chart from Progress without losing recorded rep counts.

## Requirements and design decisions

- Remove the Weight/Reps switch and the reps chart mode.
- Keep working and top-set weight charts for loaded exercises and seconds charts for timed exercises.
- For exercises whose only chart metric would be reps, show session history without a chart.
- Keep actual reps in set labels, session history, workout logging, storage, imports and backups.
- Old `view=reps` URLs show the normal Progress page; the parameter no longer selects a metric.
- Remove obsolete toggle state, parameter plumbing and toggle-only styles. No data migration.

## Implementation checklist

- [ ] Remove reps-view controls and handler plumbing.
- [ ] Suppress reps-only charts while retaining session history.
- [ ] Update affected tests and user documentation.
- [ ] Demonstrate Progress with synthetic loaded, bodyweight and timed history.

## Acceptance criteria and edge cases

- Progress offers no Reps toggle or reps chart, including through old URLs.
- Loaded exercises retain separate working/top weight series; timed exercises retain seconds charts.
- Bodyweight-only and unknown-load rep exercises retain readable sets, actual reps, RIR and notes without a reps chart.
- Empty history and exercise selection still work, including HTMX navigation.
- No recorded data is changed or deleted.

## Testing strategy

Run the narrow affected progress tests and verify the rendered mobile Progress page with synthetic fixtures, including an old `view=reps` URL and exercise switching. Leave implementation uncommitted for Eric's review.
