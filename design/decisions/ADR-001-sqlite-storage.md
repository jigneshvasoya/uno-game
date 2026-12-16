# ADR-001: Store games in SQLite

- **Status:** Accepted by the project owner, 2026-12-15. To be superseded by [ADR-006](ADR-006-postgres-storage.md) once that is accepted.
- **Date:** 2026-12-15
- **Requirements:** REQ-003, REQ-007, REQ-008

## Context

Games must survive a server restart, and results must be kept for good (REQ-003, REQ-007). The site runs one game at a time, so there is little traffic.

## Options considered

| Option | For | Against |
|---|---|---|
| SQLite | One file and no extra service; easy to back up | One server only |
| PostgreSQL | Allows several servers | Another service to run and secure; not needed for one game |
| Memory only | Simplest | Loses games and history |

## Decision

Use SQLite, through `internal/store` only. Save the current game as one JSON record after every move, and finished results in tables. Choose a driver written in Go, so that builds need no C compiler.

## Consequences

- The container needs a volume, and the file needs backups.
- Only one copy of the server can run.
- If the saved format changes between versions, the new version must be able to read a game saved by the old one.
- Moving to PostgreSQL later changes only `internal/store`.
