# ADR-001: Keep game state in memory

- **Status:** Proposed
- **Date:** 2026-12-15
- **Requirements:** none yet

## Context

Games are short and private, and the assumed scope has no history or rankings.

## Options considered

| Option | For | Against |
|---|---|---|
| Memory in one server | Simplest to build, run and test | Games are lost on restart; one server only |
| Redis | Survives restarts; allows several servers | Another service to run; locking between servers |
| PostgreSQL | Keeps history | Most work; not needed for the assumed scope |

## Decision

Keep rooms and games in memory. `internal/room` is the only package that stores them.

## Consequences

- Updating the server ends any running games.
- One server sets the limit on how many games can run.
- Adding storage later changes `internal/room`, not the rules or the client.
