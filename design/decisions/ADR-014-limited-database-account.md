# ADR-014: Run the app with a limited database account

- **Status:** Accepted by the project owner, [2026-12-28](../../requirements/inbox/2026-12-28-low-findings-approval.md)
- **Date:** 2026-12-28
- **Requirements:** none; closes [SEC-014](../../security/risk-register.md). Adds to [ADR-006](ADR-006-postgres-storage.md)

## Context

The app signs in to PostgreSQL as `POSTGRES_USER`, which the official image makes a superuser. Someone who breaks into the app could then run programs in the database container, create accounts, drop tables, and rewrite the admin activity and security log that would show what they did.

The app also changes the tables itself when a new version starts, which needs more rights than playing does.

## Options considered

| Option | For | Against |
|---|---|---|
| A short `migrate` step with the owner's account, and a limited account for the app | The app never holds the owner's password. Works on databases that exist. | One more service, which runs for a moment at each start |
| The app gets both accounts and drops the strong one after start | No extra service | The strong password stays in the app's settings, where a break-in finds it |
| A script in the database image's `initdb.d` folder | Standard | Runs only for a new, empty database, so the owner's game would keep the superuser |

## Decision

A `migrate` service runs `uno-server migrate` before the app. It signs in as the owner, applies the migrations, and sets up the account `uno_app`, which the app uses:

| Table | `uno_app` may |
|---|---|
| Players, sessions, current game, feature flags | Read, add, change and delete |
| Finished games and results | Read and add |
| Admin activity | Read and add |
| Security log | Read, add, and delete entries that are at least 90 days old |
| `schema_migrations` | Read |

It is not a superuser, owns nothing, and cannot create tables, databases or accounts. PostgreSQL enforces the 90 days with a row-level rule.

`scripts/stack.sh` writes a random `APP_DB_PASSWORD` to `.env` when there is none, so the owner has nothing to do.

## Consequences

- Someone who breaks into the app can still change what a game needs, such as players and the current game. They can no longer remove finished games, or change what the logs say.
- A server started with an account that may change tables, as in development and tests, still applies the migrations itself. One that may not, and finds an old database, stops with an error.
- `docker compose up` without the script needs `APP_DB_PASSWORD` in `.env`.
- A new table needs its rights added in the same change; a test fails when a table has none.
- The backups still use the owner's account, because a copy must hold everything. That container has no published port and runs only the backup script.
