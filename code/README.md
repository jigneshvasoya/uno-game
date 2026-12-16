# Code

| Path | Purpose |
|---|---|
| `cmd/server/` | Program entry point. `-healthcheck` checks a running server and exits. |
| `internal/server/` | HTTP layer: Gin routes, event stream, serving the client. The only package that imports Gin. |
| `internal/store/` | PostgreSQL access and schema migrations (`migrations/*.sql`). The only package that uses the database. |
| `internal/game/` | Game rules, with no HTTP or storage code |
| `web/` | React client, built with Vite and embedded with the `client` build tag |
| `docker/` | Dockerfiles and compose files |
| `tests/` | Smoke, UAT and regression suites |

The server is a skeleton so far: `/healthz` and the event stream work, and the other routes from DES-001 answer `501 not_implemented`.

## Configuration

| Variable | Purpose |
|---|---|
| `PORT` | Port to listen on, default 8080 |
| `DATABASE_URL` | PostgreSQL connection string. Required. The server retries for 30 seconds at start-up, then applies migrations. |
| `TRUSTED_PROXIES` | Comma-separated proxy addresses or CIDRs whose forwarding headers are trusted. Default none. |
| `GIN_MODE` | `release` in production |
| `TEST_DATABASE_URL` | A disposable database for the store tests, which are skipped without it |
