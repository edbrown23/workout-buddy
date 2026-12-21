# Workout Buddy

A single-user lifting log for a home gym. Record reps as you finish each set, review the previous session and choose your next weight yourself.

**Workout logging.** The Go app saves sets in PostgreSQL. The standalone prototype remains separate.

The planned Go and HTMX app will run in Docker on a home server with local PostgreSQL, a mounted YAML routine and a one-way Google Sheets backup. Restrict access to the trusted home network or an authenticated reverse proxy.

Keep workout history and Google credentials outside version control.

## Try the prototype

Open prototype/index.html in a browser. The demo uses synthetic examples and saves sessions in local storage when available. Change day replaces the current unfinished workout. History shows completed demo sessions. Progress is a placeholder.

## Run locally

Run Go 1.24+ on the host with PostgreSQL already running in Docker and port 5432 published locally. The default connection is `postgres://postgres@localhost:5432/workout_buddy`. The database must exist and the role needs permission to create tables.

Install the PostgreSQL client tools (`psql` and `createdb`). Use an existing `~/.pgpass` entry or set the password once in your current zsh session so setup and the app both inherit it.

```zsh
read -rs "PGPASSWORD?Postgres password: " && export PGPASSWORD
./scripts/setup-db
go run .
```

The setup script uses the local postgres role to create missing workout_buddy and workout_buddy_test databases. It requires permission to create databases and leaves existing ones intact. It ignores DATABASE_URL. If prompted by the script itself, the password lasts only for that invocation.

The server applies embedded migrations on startup. Set `DATABASE_URL` to override the entire connection string, or unset it to return to the local default.

Open http://127.0.0.1:8080/ or set HTTP_ADDR to another trusted address. GET /healthz returns 200 when the database responds and 503 when unavailable. There is no authentication. The binary embeds the templates, CSS and HTMX 2.0.8. No frontend build is required.

## Verify changes

```sh
go test ./...
go vet ./...
./scripts/setup-db
TEST_DATABASE_URL='postgres://postgres@localhost:5432/workout_buddy_test' go test -count=1 -v ./...
```

Use a dedicated disposable database for the integration test. It applies migrations twice and checks the baseline and health response. Without TEST_DATABASE_URL this test skips.

After editing SQL in migrations/ or queries/, run `go generate ./...` with sqlc v1.29.0 on PATH. Include regenerated internal/db files in the same change. Use new numbered migrations for schema changes.

## Routine configuration

The server reads routine.yaml from the working directory at startup. Set ROUTINE_PATH to override it with a mounted file. Restart after editing. Expand an exercise on the Workout tab to see its instructions.

- Under days, list exercise keys in workout order under full weekday names. Keep keys stable when renaming exercises. Use distinct keys for variations that progress independently.
- Define each key under exercises. Use [minimum, maximum] for sets and target, repeating the same number for fixed prescriptions. Only optional exercises can have a zero set minimum.
- Units are reps, reps_per_leg, reps_per_side, seconds and seconds_per_side. Load is lb, per_dumbbell or bodyweight. Increments are positive choices in pounds. Use an empty list for unweighted exercises.
- Omit rir when there is no target. Keep personal weights and notes out of the configuration.

The server validates configuration before connecting to PostgreSQL.

## Log a workout

Choose a weekday to start. The server uses its local timezone for the date and suggested routine. Set TZ=America/New_York in the server environment for Eastern time. The most recently used unfinished session opens on return. Switch routine keeps separate sessions. Selecting the same day resumes its unfinished session or starts a fresh one after completion.

Enter pounds (zero means bodyweight), then tap the completed reps or seconds. Set weight saves the default without recording a set. Custom count or top set supports other amounts and separate top weights. Tap an existing set to edit or delete it. Add exercise offers configured lifts that are absent from the session.

A save refreshes only its exercise. If the response is lost, reload to check the saved sets. A stale card cannot submit a second write with the same token. Started exercises keep their original configuration after YAML edits.

The integration tests write sample sessions to TEST_DATABASE_URL. Use a disposable database only.


## Finish an exercise or workout

After at least one set, expand **Finish exercise**. Enter optional RIR and notes, then choose the next weight using Hold, a configured step or a custom value. The starting value comes from the working weight. If you recorded only a top set without a working weight, enter the next weight yourself.

**Save & finish exercise** saves the summary and opens the next active card. Reopen a finished or skipped exercise to change it before saving the workout.

**Finish workout** lists any logged lifts that still need review and lets you explicitly skip untouched exercises. After saving, starting a new workout loads the latest completed decision for each exercise. Skips preserve the previous decision.

## Review workout history

History lists completed sessions by workout date, newest first, with ten sessions per page. Expand one to see the original exercise labels, prescriptions, actual sets, top sets, RIR, notes, next weights and skipped lifts. Unfinished sessions remain on Workout.

Choose **Edit sets or notes** and save a set or the exercise summary separately. Save one change before starting another. Corrections refresh the displayed exercise and advance the session revision for future backups. The most recent completed decision for each lift supplies the default for new sessions. An already-started session retains its working weight.

Open **Recent sessions** in an active exercise to review the last five completed performances without navigating away.

## Historical import

Keep private input outside the repository. Export Training Log.csv and Lift Controls.csv with their original three introductory rows and column headers. Previous Log is excluded. Preview with the following command.

```sh
go run . import-history -dir /path/to/private/exports
```

The preview reads files only. It checks duplicates within the input. When approved, append `-apply` to run migrations and import in one data transaction. Existing workouts on the same date, changed imports and conflicting seed weights stop the import. Identical imports are skipped. An existing manual next-weight decision takes precedence over Lift Controls. Already-started workouts keep their working defaults.

Optional review.json in the same directory accepts CarryDay (reuse the preceding resolved date when both fields are blank), TrainingSHA256 (hex digest of the reviewed CSV), and maps keyed by sheet row such as "Training Log:12". Dates supplies ISO dates for blank cells, Counts supplies reviewed comma-separated counts (empty for a zero-only attempt), Tops marks additional singles and UnknownWeight preserves an uncertain weight as text. Regenerate and recheck overrides if rows change. Review metadata and CSV files must stay private.

Dates come from explicit values and Monday-relative weekdays. Blank weights remain unknown. Only explicit completed counts produce sets. The importer retains original rows and source references in PostgreSQL, with free-form RIR, rest, decisions and exceptions in the exercise notes. Imported timestamps represent dates only.
