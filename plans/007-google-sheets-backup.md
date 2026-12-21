# 007 · Google Sheets backup

**Status** Draft

**Dependencies** 005, 006, 008

## Objective

Mirror completed sessions and corrections into a new private workbook.

## Requirements and design decisions

Write a readable Training Log summary per exercise and a Sets tab with every ordered load, count, unit and type. Include mixed loads, top sets, notes, RIR and next weight.

## Data model

Use stable IDs and a durable pending revision in Postgres. Retry in the Go process and reconcile deletions. Keep credentials external.

## Implementation checklist

- [ ] Configure destination and bootstrap imported history
- [ ] Queue completion and edit events
- [ ] Implement idempotent updates and last-sync status

## Acceptance criteria and edge cases

A Sheets outage cannot block logging. Retrying a partial write or restarting produces exactly one current copy of each record.

## Testing strategy

Simulate timeouts, concurrent edits and deleted sets. Compare both tabs with a disposable test database.

## Out of scope

Two-way sync and external worker services

## Open questions

Choose Google credentials and workbook ownership before integration.
