# 010 · Home server deployment

**Status** Draft

**Dependencies** 002–009 for full release

## Objective

Ship a reproducible Dockerfile and home-server runbook.

## Requirements and design decisions

Use a multi-stage build, non-root runtime, embedded assets, read-only routine mount and external database and Google credentials. Restrict access to trusted LAN or authenticated proxy.

## Data model

Persist Postgres outside the app container. Configure local timezone, migration order, scheduled database dumps and recovery.

## Implementation checklist

- [ ] Build and smoke-test the image
- [ ] Document environment, mounts, network and health checks
- [ ] Document upgrade, rollback and restore
- [ ] Verify restart and backup recovery

## Acceptance criteria and edge cases

A clean server can run the image against local Postgres. Container replacement preserves history. No credentials or private fixtures enter image layers.

## Testing strategy

Rebuild from clean checkout, restart during a session, simulate unavailable Sheets and restore a dump into a disposable database.

## Out of scope

Public hosting and application-managed accounts

## Open questions

Confirm home server architecture and network setup before rollout.
