# Workout Buddy

A single-user lifting log for a home gym. Record reps as you finish each set, review the previous session and choose your next weight yourself.

**Foundation stage.** The Go server provides the shared shell. The interactive workout remains a separate prototype. Start with the [roadmap](plans/000-project-overview.md) and [working agreement](AGENTS.md).

The planned Go and HTMX app will run in Docker on a home server with local PostgreSQL, a mounted YAML routine and a one-way Google Sheets backup. Restrict access to the trusted home network or an authenticated reverse proxy.

Keep workout history and Google credentials outside version control.

## Try the prototype

Open prototype/index.html in a browser. The demo uses synthetic examples and saves sessions in local storage when available. Change day replaces the current unfinished workout. History shows completed demo sessions. Progress is a placeholder.

## Run locally

Use Go 1.24+ and a running PostgreSQL server. With a local role that can create databases and authenticate over a local socket, run the following once to create the development database.

```sh
createdb workout_buddy
```

Start the server from the repository root.

```sh
export DATABASE_URL='dbname=workout_buddy host=/tmp'
go run .
```

Adjust the socket directory for your PostgreSQL installation or supply a PostgreSQL URL through the environment. The role must be able to create tables. Startup checks connectivity and runs embedded Goose migrations. The baseline establishes version history only.

Open http://127.0.0.1:8080/ or set HTTP_ADDR to another trusted address. GET /healthz returns 200 when the database responds and 503 when unavailable. There is no authentication. The binary embeds the templates, CSS and HTMX 2.0.8. No frontend build is required.

## Verify changes

```sh
go test ./...
go vet ./...
createdb workout_buddy_test
TEST_DATABASE_URL='dbname=workout_buddy_test host=/tmp' go test -count=1 -v ./...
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
