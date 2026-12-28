# ADR-010: Keep feature flags in the game's own database

- **Status:** Accepted by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-admin-design-approval.md)
- **Date:** 2026-12-28
- **Requirements:** REQ-013

## Context

Admins turn features on and off in the admin area, and the owner asked for flags built in, using the database. There is one server program and one database.

## Options considered

| Option | For | Against |
|---|---|---|
| Our own table and a small Go package | What was asked for. Nothing new to run. A flag change and its activity record are saved together. | We write it ourselves; on or off only |
| A flag service, such as Unleash or Flagsmith | Percentages, groups and schedules | Another service, database and sign-in to run. REQ-013 leaves those features out. |
| Settings in `.env` | Simplest | Needs a restart and someone at the server |

## Decision

The flags are listed in Go code, in `internal/feature`. The table `feature_flags` holds only the ones an admin has changed. The server reads them at start and keeps them in memory; a change is saved first and then takes effect.

## Consequences

- Adding a flag means adding it to the list and checking it in the code, in the same release.
- Editing the table by hand has no effect until the server restarts.
- Running two copies of the server would need a way to tell the other one about a change. The game itself already allows only one (DES-001).
