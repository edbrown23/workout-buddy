# Workout Buddy

A single-user lifting log for a home gym. Record reps as you finish each set, review the previous session and choose your next weight yourself.

**Workout logging.** The Go app saves sets in PostgreSQL. The standalone prototype remains separate.

See the [home server setup and one-time spreadsheet import guide](DEPLOYMENT.md). The Go and HTMX app can run in Docker on a home server with local PostgreSQL, a YAML routine and a one-way Google Sheets backup. Restrict access to the trusted home network or an authenticated reverse proxy.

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

## Install on a phone

Open the app over HTTPS with a certificate the phone trusts. Browsers do not offer the full install over plain HTTP, except on localhost.

- **iPhone:** in Safari, tap Share, then Add to Home Screen.
- **Android:** in Chrome, open the menu, then tap Install app or Add to Home screen.

The installed app still needs the home server. If it is unreachable, the app shows a Retry page. Sets are never queued or cached on the phone. Use Reload in the header to refresh. New deployments appear on the next load.

The icons are PNG exports of web/icon.svg. Regenerate all three sizes if it changes.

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

The server reads routine.yaml from the working directory at startup. Set ROUTINE_PATH to use a different file. The Docker image includes this repository's routine.yaml at /config/routine.yaml. Mounting a directory over /config replaces it, so that directory must contain its own routine.yaml. Restart after editing. Expand an exercise on the Workout tab to see its instructions.

- Under days, list exercise keys in workout order under full weekday names. Keep keys stable when renaming exercises. Use distinct keys for variations that progress independently.
- Define each key under exercises. Use [minimum, maximum] for sets and target, repeating the same number for fixed prescriptions. Only optional exercises can have a zero set minimum.
- Units are reps, reps_per_leg, reps_per_side, seconds and seconds_per_side. Load is lb, per_dumbbell or bodyweight. Increments are positive choices in pounds. Use an empty list for unweighted exercises.
- Omit rir when there is no target. Keep personal weights and notes out of the configuration.

The server validates configuration before connecting to PostgreSQL.

Tuesday's third exercise is Incline Barbell Bench (3 × 10 reps, total barbell pounds). Friday's second is Incline DB Bench (3 × 10 reps, weight per dumbbell). The dumbbell exercise retains its existing key for history and weight continuity; the barbell variation uses a separate key. Existing sessions retain their saved prescriptions.

## Log a workout

Choose a weekday to view its routine. Viewing never creates a workout. Your first saved set does, and dates the workout that day. The server uses its local timezone for the date and suggested routine. Set TZ=America/New_York in the server environment for Eastern time. The unfinished session you last changed opens on return. Switch routine keeps separate sessions. Selecting a day opens its unfinished session, or a preview marked Not started. A resumed session keeps its date unless you delete all its sets, in which case the next set dates it again.

Enter pounds (zero means bodyweight), then tap the completed reps or seconds. Set weight saves the default without recording a set. Custom count or top set supports other amounts and separate top weights. Tap an existing set to edit or delete it. Add exercise offers configured lifts that are absent from the session.

A save refreshes only its exercise. If the response is lost, reload to check the saved sets. A stale card cannot submit a second write with the same token. Started exercises keep their original configuration after YAML edits.

The integration tests write sample sessions to TEST_DATABASE_URL. Use a disposable database only.


## Finish an exercise or workout

After at least one set, expand **Finish exercise**. Enter optional RIR and notes, then choose the next weight using Hold, a configured step or a custom value. The starting value comes from the working weight. If you recorded only a top set without a working weight, enter the next weight yourself.

**Save & finish exercise** saves the summary and opens the next active card. Reopen a finished or skipped exercise to change it before saving the workout.

**Finish workout** lists any logged lifts that still need review and lets you explicitly skip untouched exercises. After saving, opening a routine loads the latest completed decision for each exercise. Skips preserve the previous decision.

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

## Google Sheets backup

Backup is optional. Leave SHEETS_CONFIG unset to run locally without Google. One server process manages a dedicated workbook owned by the Google account that signs in. The server never needs the URL of the routine spreadsheet.

### One-time setup on your Mac

1. Create or select a personal project in [Google Cloud](https://console.cloud.google.com/). Enable the [Google Sheets API](https://console.cloud.google.com/apis/library/sheets.googleapis.com).
2. Configure Google Auth Platform branding and audience. For an external app in Testing, add your Google account as a test user. Select the drive.file scope under Data Access. This limits access to files used with the app.
3. Create an OAuth client of type **Desktop app** in [Clients](https://console.cloud.google.com/auth/clients). Download its JSON outside this repository. Adjust the client file path below.
4. From the project root, run the setup command and open the printed URL in a browser on this same Mac. Choose your personal account and approve the request. The terminal prints the link to the new **Workout Buddy Backup** workbook.

```sh
export SHEETS_CONFIG="$HOME/.config/workout-buddy/authorized.json"
go run . setup-sheets "$HOME/Downloads/client_secret.json"
go run .
```

The app and CLI automatically read an optional .env from the working directory. Existing environment variables take precedence. You can put SHEETS_CONFIG in .env using an absolute path instead of exporting it. Keep the downloaded desktop OAuth client separate from the generated authorized.json file. Keep SHEETS_CONFIG set when starting the app, and use the same database configuration as usual. The shared header checks /backup/status every 30 seconds. The timestamp shows the last successful upload in the server’s timezone and stays visible during retries. The initial sync includes completed and imported workouts. A new empty database waits for the first completed workout.

The private file at SHEETS_CONFIG contains the refresh token, client credentials and destination ID. Keep it outside Git with mode 0600. On the home server, mount this file read-only for the application user and set SHEETS_CONFIG to its mounted path. No browser is needed on the server. To reauthorize, rerun setup with the same file, client and account, then restart the server. Existing configuration reuses the workbook. A new configuration creates a new workbook.

Google's [refresh token expiration rules](https://developers.google.com/identity/protocols/oauth2#expiration) include a seven-day lifetime for an external project in Testing using this scope. For unattended use, move the OAuth app to production once ready.

### Sync behavior

The worker checks completed session revisions every 30 seconds. When changes are pending, it replaces the managed values in Training Log and Sets together from one database snapshot. Treat both tabs as read-only mirrors. Keep tab names unchanged. Do not point test databases at your real workbook.

Training Log contains one row per exercise including skips, with separate working and top set summaries. Sets keeps each recorded set in order. Zero pounds means bodyweight, a blank set load or ? in a summary means unknown. IDs are text. Notes are literal text.

Failures retry in the background with delays up to five minutes. Check connectivity and authorization if failures persist. Use one worker per destination. This is a full mirror of completed workout data. Keep independent PostgreSQL backups for database recovery.

## Progress

Choose an exercise from completed workouts. Each chart position represents a session, oldest to newest. The Weight view shows the best working set as a circle and top sets as diamonds, excluding unknown loads. Timed holds keep their seconds charts.

The Reps view tracks each working set in recorded order, ignoring top sets when numbering. Each set gets its own compact chart with the same rep scale and session positions, so matching counts stay visible. For example, 6/6/4 → 6/6/5 → 6/6/6 shows the third set catching up without hiding behind the first two.

Numbered markers identify load segments, with the actual weight and start date listed beneath each chart. Adding weight starts a new segment rather than connecting the expected rep drop to the previous load. Mixed-weight sessions use each set's actual load. Missing sets leave gaps; unknown loads remain isolated rather than implying a constant weight. Bodyweight is labeled BW, not unknown. Swipe charts horizontally to reach later sessions in longer histories or on narrow screens. Top sets remain in session history, not the numbered rep lines.

The table lists every set from newest session to oldest, including RIR and expandable notes. Corrections made in History appear when you revisit Progress.
