# 010 · Home server deployment

**Status** In Progress

**Dependencies** 002–009 for full release

## Objective

Ship a reproducible Dockerfile and home-server runbook.

## Requirements and design decisions

Use a multi-stage build, non-root runtime, embedded assets, read-only routine mount and external database and Google credentials. Restrict access to trusted LAN or authenticated proxy.

## Data model

Persist Postgres outside the app container. Configure local timezone, migration order, scheduled database dumps and recovery.

## Implementation checklist

- [x] Build and smoke-test the image
- [x] Publish the image to GHCR from CI after tests pass
- [x] Document environment, mounts, network and health checks
- [x] Document upgrade, rollback and restore
- [ ] Verify restart and backup recovery

## Acceptance criteria and edge cases

A clean server can run the image against local Postgres. Container replacement preserves history. No credentials or private fixtures enter image layers.

## Testing strategy

Rebuild from clean checkout, restart during a session, simulate unavailable Sheets and restore a dump into a disposable database.

## Out of scope

Public hosting and application-managed accounts

## Open questions

Confirm home server architecture and network setup before rollout.


## Handoff

Eric will use a separate agent for the actual setup. Follow [DEPLOYMENT.md](../DEPLOYMENT.md). Prefer a verified app database restore if it contains unique workouts. Use the reviewed original Training Log and Lift Controls exports for missing history. Enable only one Sheets writer after checking the server data.

Local verification covered Go tests, vet, Linux amd64 and arm64 cross-builds, Compose configuration and the read-only import preview. The Docker socket is inaccessible from this workspace. Leave image execution, server networking, restart and restore checks to the deployment agent.
