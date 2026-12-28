# Code

| Path | Purpose |
|---|---|
| `cmd/server/` | Program entry point. `-healthcheck` checks a running server and exits. |
| `internal/server/` | HTTP layer: Gin routes, event stream, serving the client. The only package that imports Gin. |
| `internal/store/` | PostgreSQL access and schema migrations (`migrations/*.sql`). The only package that uses the database. |
| `internal/game/` | Game rules, with no HTTP or storage code |
| `internal/table/` | The site's one game: joining, starting, pausing, timers, times and each player's view |
| `web/` | React client, built with Vite and embedded with the `client` build tag |
| `docker/` | Dockerfiles and compose files |
| `tests/` | Smoke, UAT and regression suites |

Every route from DES-001 and DES-003 works. The owner's command to reset a forgotten PIN (REQ-004-AC6) is not built yet.

## Checks before a pull request

Run `scripts/test.sh`, `scripts/security.sh code` and `scripts/security.sh deps`. The Go linter settings and the reviewed exceptions are in [`security/static-analysis/`](../security/static-analysis/report.md), and open security findings are in the [risk register](../security/risk-register.md).

## Configuration

| Variable | Purpose |
|---|---|
| `PORT` | Port to listen on, default 8080 |
| `DATABASE_URL` | PostgreSQL connection string. Required. The server retries for 30 seconds at start-up, then applies migrations. |
| `TRUSTED_PROXIES` | Comma-separated proxy addresses or CIDRs whose forwarding headers are trusted. Default none. |
| `GIN_MODE` | `release` in production |
| `TEST_DATABASE_URL` | A disposable database for the store tests, which are skipped without it |
