# Workout Buddy

A single-user lifting log for a home gym. Record reps as you finish each set, review the previous session and choose your next weight yourself.

**Planning stage.** There is no runnable app yet. Start with the [roadmap](plans/000-project-overview.md) and [working agreement](AGENTS.md).

The planned Go and HTMX app will run in Docker on a home server with local PostgreSQL, a mounted YAML routine and a one-way Google Sheets backup. Restrict access to the trusted home network or an authenticated reverse proxy.

Keep workout history and Google credentials outside version control.
