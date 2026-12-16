# ADR-006: Store games in PostgreSQL

- **Status:** Accepted by the project owner, 2026-12-16
- **Date:** 2026-12-16
- **Requirements:** REQ-003, REQ-007, REQ-008
- **Supersedes:** [ADR-001](ADR-001-sqlite-storage.md)

## Context

[ADR-001](ADR-001-sqlite-storage.md) chose SQLite. The project owner has since asked for PostgreSQL, and for a Docker Compose stack that starts the whole game, database included, with one command.

What the store must do is unchanged. Games must survive a server restart, and results must be kept for good (REQ-003, REQ-007). The site still runs one game at a time, so traffic stays low. No SQLite data exists yet, so nothing has to be moved.

## Options considered

| Option | For | Against |
|---|---|---|
| Keep SQLite | One file and no extra service | Not what the owner asked for |
| PostgreSQL with `pgx` | The owner's choice. Written in Go, so builds need no C compiler. Has `jsonb`, transactions and a connection pool. | Another service to run, secure and back up |
| PostgreSQL with `database/sql` and `lib/pq` | Standard interface | `lib/pq` is in maintenance mode; `pgx` is its recommended successor |

## Decision

Use PostgreSQL through the `pgx` driver (`github.com/jackc/pgx/v5`, with `pgxpool`), and only from `internal/store`.

- **Connection:** the server reads a standard PostgreSQL URL from `DATABASE_URL`. It refuses to start without one. At start-up it retries the connection for up to 30 seconds, then exits with an error.
- **Schema:** SQL migration files are embedded in the program and applied in order at start-up. A `schema_migrations` table records which have run. An advisory lock stops two copies migrating at once.
- **Current game:** saved as one `jsonb` record after every move, as before.
- **Results:** kept in tables. A finished game's results are added, and the current game cleared, in one transaction.

## Consequences

- The Compose stack runs two services: the game server and PostgreSQL. The database keeps its files on a named volume and is not published outside the stack. See [DES-001 Deployment](../architecture/DES-001-system-architecture.md#deployment).
- The database password is a secret. It is read from the environment, never committed, and never built into an image.
- Backups use `pg_dump` instead of copying a file.
- Only one copy of the server can still run, because the game lock lives in the server's memory. PostgreSQL would allow more copies later, but that needs a different lock and is not planned.
- If the saved format changes between versions, the new version must still read a game saved by the old one. Schema changes are new migration files; existing ones are never edited.
- Tests of `internal/store` need a real PostgreSQL, named by `TEST_DATABASE_URL`. Other packages test against an in-memory store with the same interface.
