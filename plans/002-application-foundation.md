# 002 · Application foundation

**Status** Complete

**Dependencies** 001

## Objective

Serve the approved layout and establish durable local storage.

## Requirements and design decisions

Use Go HTTP handlers, html/template, embedded CSS and HTMX, pgx, sqlc and Goose. Keep JavaScript minimal. Return actionable validation and save errors.

## Data model

Version PostgreSQL migrations. Use transactions for related writes and stable record IDs. Domain tables arrive with their features.

## Implementation checklist

- [x] Configure environment loading and database connection
- [x] Set up migrations and query generation
- [x] Render the shared mobile shell and health endpoint
- [x] Document local development and test commands

## Acceptance criteria and edge cases

A clean database migrates successfully twice without duplicate changes. A disconnected database produces a clear failure without leaking secrets.

## Testing strategy

Run integration tests against disposable Postgres and exercise full-page and HTMX responses.

## Out of scope

User accounts, offline operation and deployment

## Open questions

None currently.

## Verification — accepted December 21, 2026

Go build, vet, sqlc generation and tests passed. A disposable PGlite instance served the PostgreSQL protocol for the double migration test and HTTP smoke test against the compiled binary. Native PostgreSQL initialization was blocked by sandbox shared-memory permissions. Repeat with TEST_DATABASE_URL against standard PostgreSQL before deployment.

The Go shell has empty states. The interactive prototype remains separate until the logging features are implemented.

## Local development adjustment requested December 21, 2026

Default the host-run Go process to an existing Docker PostgreSQL instance published at localhost:5432. Assume database workout_buddy and role postgres. Keep passwords outside Git and preserve explicit DATABASE_URL overrides. Document TCP setup and verify default and override selection without writing to the local database. Integration tests must continue to require TEST_DATABASE_URL.

Local setup follow-up: scripts/setup-db runs createdb only for missing local development and test databases. Verified first and repeat runs using disposable PGlite on a separate port.
