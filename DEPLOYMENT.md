# Workout Buddy home server handoff

> The live install runs on the home lab Kubernetes cluster, not Compose. Pushes to main are tested, published to `ghcr.io/edbrown23/workout-buddy` by `.github/workflows/test.yml` and deployed by Flux. The image includes routine.yaml from this repository, so pushing a routine change deploys it too. The manifests are in the separate home lab repository. The steps below cover a standalone Docker Compose install.

Run these steps on the home server unless marked **Mac**. The example assumes Linux, Bash, Docker with Compose v2, normal rootful UID mapping, and a new dedicated PostgreSQL instance. Use a checkout containing Dockerfile, .dockerignore and compose.yaml. If the deployment changes are still under review, use the local working tree or transfer the reviewed source files explicitly. A clone of the previous commit will lack these files.

**Keep Google backup off until the final data check.** The worker replaces both managed tabs with a snapshot of completed workouts. Two servers syncing different databases to the same workbook can overwrite each other.

## 1. Choose the source of truth

- **Existing app database available (preferred).** Preserve app-only workouts, active sessions, corrections, next weights and import receipts by restoring it first. If the imported history is already present, skip the CSV import.
- **Original routine workbook only.** Import its Training Log and Lift Controls once into the fresh database. This cannot reconstruct later app-only changes.
- **Both sources, historical import still missing.** Restore the app database, take a dump, then run the CSV preview and apply. The importer stops on conflicting dates.

The app-generated backup workbook has Training Log and Sets tabs with a different schema. Do not feed it to the original workbook importer. If it is the only surviving copy of app-only sessions, stop before enabling backup and plan a recovery from those tabs.

**Mac:** Stop logging and stop the old app before the final dump. Leave PostgreSQL running. With your usual credentials and PostgreSQL client tools, run the following outside the repository.

```bash
umask 077
mkdir -p "$HOME/workout-transfer"
cd "$HOME/workout-transfer"
export PGHOST=localhost PGPORT=5432 PGUSER=postgres PGDATABASE=workout_buddy
psql -X -c 'SELECT count(*) AS sessions, min(workout_date), max(workout_date) FROM workouts;'
psql -X -c "SELECT to_regclass('public.imported_sessions');"
pg_dump -Fc --no-owner --no-acl -f local.dump
pg_restore -l local.dump >/dev/null
```

If the table exists, check its row count. Use a pg_dump matching the source major version. Use a target PostgreSQL version at least as new as the source. The supplied Compose file uses PostgreSQL 17 and its version-specific volume path. Adjust the image and mount before first start if a newer version is needed.

Transfer local.dump, any needed reviewed inputs, and the existing private OAuth file separately over SSH or another private channel to a user-only staging directory on the server. Keep them outside Git and the image. Leave the Mac database intact for rollback. Do not transfer the entire developer .env.

## 2. Prepare the server

From the project root, run as a user with Docker access. Check that an existing Compose project or volume named workout-buddy is not already serving another installation. Do not replace an existing server.env or rotate its password during an upgrade.

```bash
set -eu
umask 077
export WB="$HOME/.config/workout-buddy-server"
mkdir -p "$WB" "$WB/backups" "$WB/staging"
if [ ! -e "$WB/server.env" ]; then
  password=$(openssl rand -hex 32)
  printf 'DB_PASSWORD=%s\nCONFIG_DIR=%s/config\nTZ=America/New_York\nBIND_IP=127.0.0.1\nBACKUP_CONFIG=\nAPP_TAG=initial\n' \
    "$password" "$WB" > "$WB/server.env"
  unset password
fi
sudo install -d -m 0700 -o 10001 -g 10001 "$WB/config"
sudo install -m 0400 -o 10001 -g 10001 routine.yaml "$WB/config/routine.yaml"
dc() { docker compose --env-file "$WB/server.env" "$@"; }
dc config -q
dc build --pull app
dc up -d --wait db
```

Keep the shell function and WB variable for later steps. In a new shell, return to the repository root and define both again. Shell environment variables override the env file. Avoid printing the expanded configuration because it contains database credentials.

The app runs as UID/GID 10001 with a read-only filesystem. The dedicated config directory must be readable by that UID inside the container. Adjust ownership for rootless Docker or user namespaces. PostgreSQL data lives in a named volume. Its port is private to the Compose network. Only the app publishes a port. Loopback is the default for a host reverse proxy. For direct home Wi-Fi access, set BIND_IP to the server's trusted LAN address and restrict inbound traffic to the home network. No application authentication is present. Do not forward this port from the internet.

For an existing PostgreSQL service, omit the Compose db service and dependency, connect the app to the database network and set DATABASE_URL and PGPASSWORD accordingly. Use a dedicated database and a role that owns its schema. Inside the app container, localhost points back to the app. Adapt the dump and restore commands to that database host.

## 3. Restore existing app data if applicable

Only restore into an empty database. Confirm the table list first. Run this before starting the app or applying an import. If the database is already populated, stop and investigate.

```bash
dc exec -T db psql -U postgres -d workout_buddy -c '\dt'
dc exec -T db pg_restore -U postgres -d workout_buddy \
  --no-owner --no-acl --exit-on-error --single-transaction < "$WB/staging/local.dump"
dc exec -T db psql -U postgres -d workout_buddy -c 'SELECT count(*) FROM workouts;'
```

If imported_sessions exists, check `SELECT count(*) FROM imported_sessions;`. A restored database containing the reviewed 45 imported sessions already has the one-time sync. Do not re-export and merge it again.

## 4. One-time sync from the original Google Sheet

Skip this section if the reviewed data was restored. The importer is a manual snapshot. It never writes to the original sheet.

**Mac:** Use the privately staged files from the approved preview if available. The temporary directory is identified in the handoff message. Preserve all three files byte-for-byte. Copy them to the server staging directory under imports/ before temporary storage is cleaned up.

- Training Log.csv contains the original Training Log tab, including the three introductory rows and column headers.
- Lift Controls.csv contains the original Lift Controls tab with the same header layout. Only the exercise and next-load columns are used.
- review.json carries the approved date and set exceptions. It is specific to this exact CSV. Previous Log is intentionally excluded.

To stage the reviewed files on the Mac, substitute the private preview folder from the handoff. Transfer the resulting imports directory to the server under $WB/staging. Preserve exact filenames and line endings.

```bash
umask 077
preview=/absolute/path/to/reviewed-preview
mkdir -p "$HOME/workout-transfer/imports"
cp "$preview/Training Log.csv" "$preview/Lift Controls.csv" "$preview/review.json" "$HOME/workout-transfer/imports/"
```

If the files are gone, export those two tabs individually as CSV from the original Google Sheet. Follow the [review file format](README.md#historical-import). Repeat the preview and review the flagged rows with Eric. Do not reuse line numbers on changed exports or bypass the digest check. Do not infer extra sets from notes.

**Server:** Make a temporary read-only input directory accessible to the container. The app image defaults to server mode. The import command runs once without starting HTTP or the Sheets worker.

```bash
sudo install -d -o 10001 -g 10001 -m 0700 "$WB/imports"
for name in 'Training Log.csv' 'Lift Controls.csv' review.json; do
  sudo install -o 10001 -g 10001 -m 0400 "$WB/staging/imports/$name" "$WB/imports/$name"
done
import_workouts() {
  dc run --rm --no-deps -T -v "$WB/imports:/imports:ro" app import-history -dir /imports "$@"
}
import_workouts
```

Compare the preview to the approved totals in the handoff. This checks the input only. Stop on a mismatch or unresolved issues. If the target already contains app data, save a dump first.

```bash
dc exec -T db pg_dump -U postgres -Fc workout_buddy > "$WB/backups/before-import.dump"
import_workouts -apply
dc exec -T db psql -U postgres -d workout_buddy -v ON_ERROR_STOP=1 <<'SQL'
SELECT count(DISTINCT i.workout_id) AS workouts, min(i.source_date), max(i.source_date),
       count(DISTINCT e.id) AS lifts, count(s.id) AS sets,
       count(s.id) FILTER (WHERE s.is_top) AS top_sets
FROM imported_sessions i
JOIN exercise_logs e ON e.workout_id=i.workout_id
LEFT JOIN workout_sets s ON s.exercise_id=e.id;
SELECT count(*) AS seed_weights FROM imported_loads;
SQL
```

Apply runs Goose migrations, then writes all history and seed data in a single transaction. Identical sessions are safe to retry. Changed source data, occupied dates and conflicting seeds stop the transaction. Investigate conflicts without deleting existing records. Keep private exports secure until verification is complete.

## 5. Verify the application before enabling Google

```bash
dc up -d --wait app
dc ps
dc exec -T app wget -qO- http://127.0.0.1:8080/healthz
dc exec -T app wget -qO- http://127.0.0.1:8080/backup/status
```

Expect ok and Sheets backup off. The app applies pending migrations on startup. Compare History and Progress with the source, checking dates, set types, notes, next weights and app-only records. Confirm the routine is mounted and timestamps use Eastern time. Verify persisted state after `dc up -d --force-recreate --wait app`. Use a disposable project for synthetic workouts and outage testing. Never enable the real backup in that project.

## 6. Enable the existing Google backup

Confirm the Mac server and any other backup writers are stopped. Confirm the target database contains the full intended history. Copy the Mac's ~/.config/workout-buddy/authorized.json to the private staging directory. This is the existing authorization containing the workbook ID and refresh token. The downloaded desktop client sheets.json alone is insufficient. Do not run setup-sheets again to create another workbook.

```bash
sudo install -o 10001 -g 10001 -m 0400 "$WB/staging/authorized.json" "$WB/config/authorized.json"
sed -i 's|^BACKUP_CONFIG=.*|BACKUP_CONFIG=/config/authorized.json|' "$WB/server.env"
dc up -d --force-recreate --wait app
dc exec -T app wget -qO- http://127.0.0.1:8080/backup/status
```

Check the header again after 30 seconds. Use Open sheet to compare both tabs with Postgres. A restored, already synced database can show the existing last sync time until a workout changes. For OAuth recovery, follow the [README](README.md#google-sheets-backup) on the Mac and securely replace the server copy. Keep a single writer.

## 7. Backups and recovery

Schedule a daily custom-format dump as the deployment user. Save this script outside the repository, replace the checkout path, make it executable and test it once. Use cron or a systemd timer, for example `15 3 * * * /absolute/path/to/dump-workout-buddy`. Ensure Docker is on the scheduled user's PATH. Monitor failures and keep encrypted off-host copies with retention appropriate to the server.

```bash
#!/usr/bin/env bash
set -euo pipefail
umask 077
cd /absolute/path/to/workout-buddy
WB="$HOME/.config/workout-buddy-server"
dc() { docker compose --env-file "$WB/server.env" "$@"; }
dest="$WB/backups/$(date -u +%Y%m%dT%H%M%SZ).dump"
dc exec -T db pg_dump -U postgres -Fc workout_buddy > "$dest.partial"
dc exec -T db pg_restore --list < "$dest.partial" >/dev/null
mv "$dest.partial" "$dest"
```

Test a restore into a new disposable database before relying on the backup. Set dest to the absolute path of the dump being verified. Use a freshly created name and stop on any error. Do not attach the app or Google credentials to it.

```bash
set -eu
testdb="wb_verify_$(date +%s)"
dc exec -T db createdb -U postgres "$testdb"
dc exec -T db pg_restore -U postgres --no-owner --no-acl --single-transaction -d "$testdb" < "$dest"
dc exec -T db psql -U postgres -d "$testdb" -c 'SELECT count(*) FROM workouts; SELECT count(*) FROM workout_sets;'
dc exec -T db dropdb -U postgres "$testdb"
```

The restore check uses only the disposable database. Back up routine.yaml and configuration secrets separately. Google Sheets is a readable mirror and does not preserve the entire database.

## 8. Upgrade and rollback

1. Save a verified dump and the current image tag, routine and configuration. Retain the previous image. Never use `docker compose down -v` for an upgrade.
2. Update the checkout, assign a new APP_TAG in server.env, build the app and recreate only the app with `dc up -d --no-deps --wait app`. Check health, History and backup status. Keep PostgreSQL major upgrades separate.
3. For a compatible schema, return APP_TAG to the previous image and recreate the app without building. For incompatible schema changes, stop the writer, disable backup, restore the pre-upgrade dump to a fresh database and point the previous image at it. Keep the failed database until reconciliation. Verify history before re-enabling Google.
