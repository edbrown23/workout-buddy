# 007 · Google Sheets backup

**Status** Complete

**Dependencies** 005, 006, 008

## Objective

Mirror completed sessions and corrections into a new private workbook.

## Requirements and design decisions

Write a readable Training Log summary per exercise and a Sets tab with every ordered load, count, unit and type. Include mixed loads, top sets, notes, RIR and next weight.

## Data model

Use stable IDs and a durable pending revision in Postgres. Retry in the Go process and reconcile deletions. Keep credentials external.

## Implementation checklist

- [x] Configure destination and bootstrap imported history
- [x] Queue completion and edit events
- [x] Implement idempotent updates and last-sync status

## Acceptance criteria and edge cases

A Sheets outage cannot block logging. Retrying a partial write or restarting produces exactly one current copy of each record.

## Testing strategy

Simulate timeouts, concurrent edits and deleted sets. Compare both tabs with a disposable test database.

## Out of scope

Two-way sync and external worker services

## Open questions

Eric chose personal Google ownership and desktop OAuth with offline refresh. Setup creates a dedicated workbook via the per-file scope.

## Verification — accepted December 21, 2026

The worker compares the completed workout revision list with the acknowledged version for this workbook. Successful writes replace the managed columns on both tabs in one Sheets batch. Failed attempts leave pending state in Postgres. The shared header displays the worker status and last successful sync on every tab. Open sheet links to the configured backup workbook in a new tab.

Go tests, vet, build, disposable PGlite and simulated OAuth and Sheets endpoints passed. Covered personal refresh, setup requests, typed cells, timeout, lost response, retry after restart, concurrent corrections, deleted sets and unchanged revisions. The local server reported a successful live sync after authorization. A separate workbook comparison remains pending.
