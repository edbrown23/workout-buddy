# Workout Buddy roadmap

**Status** Approved for review

Make recording a normal set a single tap. Keep the lifter in control of progression. The first milestone is a disposable interactive prototype. Review it before building persistence.

## Feature sequence

- [001 · Mobile workout prototype](001-ui-prototype.md) — Validate one-handed logging with the four planned routines and synthetic history.
- [002 · Application foundation](002-application-foundation.md) — Serve the approved layout and establish durable local storage.
- [003 · Routine configuration](003-routine-configuration.md) — Load all four training days from mounted YAML.
- [004 · Workout and set logging](004-workout-logging.md) — Resume workouts and persist each set immediately.
- [005 · Exercise and workout completion](005-exercise-completion.md) — Capture one summary per exercise and carry forward the chosen weight.
- [008 · Workout history](008-workout-history.md) — Browse and correct past sessions on mobile.
- [006 · Historical import](006-historical-import.md) — Bring both Training Log and Previous Log into Postgres without altering the source.
- [007 · Google Sheets backup](007-google-sheets-backup.md) — Mirror completed sessions and corrections into a new private workbook.
- [009 · Progress tracking](009-progress-tracking.md) — Review performance per exercise over time.
- [010 · Home server deployment](010-deployment.md) — Ship a reproducible Dockerfile and home-server runbook.
- [011 · Installable app](011-installable-app.md) — Install on a phone home screen and open full screen. Still requires the home server.
- [012 · Per-set rep progression](012-per-set-rep-progression.md) — Complete: per-working-set reps with labeled load segments; Weight and timed views retained.
- [013 · Start workouts on the first saved set](013-start-on-first-set.md) — Preview any routine without creating a workout. Date it when the first set is saved.
- [014 · Routine update](014-routine-update.md) — Revise Tuesday, Thursday and Friday, and add two catalog exercises.
- [015 · Ship the routine in the image](015-routine-in-image.md) — Deploy routine changes from this repository alone, without a second copy in the home lab.

## Deferred features

**Personal records (PRs) — deferred December 21, 2026.** Plan 009 charts the best working and top sets within each session. All-time PR tracking is a future feature and does not block deployment. Decide how to score records when that feature is planned.

## Shared constraints

- Keep prescriptions separate from actual performance. Each set owns its load. A top set can replace a working set or be extra. Finishing is explicit.
- Use local calendar dates and preserve historical context. Never overwrite the source routine spreadsheet.
- PostgreSQL is authoritative. Google Sheets is a readable secondary copy. Keep private data out of Git.
- Single user, reliable home network, external rest clock. No account system, offline mode, automatic increases or structured recovery tracking.

## Review checkpoints

Follow [the working agreement](../AGENTS.md). Approve the roadmap and 001 before coding. Review each subsequent plan independently. Verify the complete loop from selecting a day through logging, resuming, choosing the next weight and checking history after a restart. Reconcile imported records and both backup tabs before release.
