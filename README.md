# Workout Buddy

A single-user lifting log for a home gym. Record reps as you finish each set, review the previous session and choose your next weight yourself.

**Prototype stage.** The standalone workout demo is ready for review. Start with the [roadmap](plans/000-project-overview.md) and [working agreement](AGENTS.md).

The planned Go and HTMX app will run in Docker on a home server with local PostgreSQL, a mounted YAML routine and a one-way Google Sheets backup. Restrict access to the trusted home network or an authenticated reverse proxy.

Keep workout history and Google credentials outside version control.

## Try the prototype

Open prototype/index.html in a browser. The demo uses synthetic examples and saves sessions in local storage when available. Change day replaces the current unfinished workout. History shows completed demo sessions. Progress is a placeholder.
