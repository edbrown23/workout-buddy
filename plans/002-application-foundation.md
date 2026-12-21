# 002 · Application foundation

**Status** Draft

**Dependencies** 001

## Objective

Serve the approved layout and establish durable local storage.

## Requirements and design decisions

Use Go HTTP handlers, html/template, embedded CSS and HTMX, pgx, sqlc and Goose. Keep JavaScript minimal. Return actionable validation and save errors.

## Data model

Version PostgreSQL migrations. Use transactions for related writes and stable record IDs. Domain tables arrive with their features.

## Implementation checklist

- [ ] Configure environment loading and database connection
- [ ] Set up migrations and query generation
- [ ] Render the shared mobile shell and health endpoint
- [ ] Document local development and test commands

## Acceptance criteria and edge cases

A clean database migrates successfully twice without duplicate changes. A disconnected database produces a clear failure without leaking secrets.

## Testing strategy

Run integration tests against disposable Postgres and exercise full-page and HTMX responses.

## Out of scope

User accounts, offline operation and deployment

## Open questions

None currently.
