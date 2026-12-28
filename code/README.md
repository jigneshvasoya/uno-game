# Code

| Path | Purpose |
|---|---|
| `cmd/server/` | Program entry point. `-healthcheck` checks a running server and exits. `admin` manages the admins, below. |
| `internal/server/` | HTTP layer: Gin routes, event stream, serving the client. The only package that imports Gin. |
| `internal/store/` | PostgreSQL access and schema migrations (`migrations/*.sql`). The only package that uses the database. |
| `internal/game/` | Game rules, with no HTTP or storage code |
| `internal/table/` | The site's one game: joining, starting, pausing, timers, times and each player's view |
| `internal/password/` | Password rules, Argon2id hashes and temporary passwords ([sources of its word lists](internal/password/README.md)) |
| `internal/feature/` | The feature flags that admins switch. Add a flag to the list in `feature.go`. |
| `web/` | React client, built with Vite and embedded with the `client` build tag |
| `docker/` | Dockerfiles and compose files |
| `tests/` | Smoke, UAT and regression suites |

## Admins

New players wait until an admin accepts them, so make the first admin right after installing or updating. Sign up on the site, then run this on the server computer. It asks for a new password twice, of at least 12 characters:

```sh
docker compose -f code/docker/compose.yaml exec app uno-server admin set NAME
```

`admin remove NAME` makes an ordinary player again, and `admin list` shows the admins. An admin who forgot their password gets a new one with `admin set`. For other players, use **Reset password** in the admin area at `/admin`.

## Updating from a version with PINs

Migration 003 signs everyone out. Players sign in once with their PIN and then choose a password; their seats, games and ranking stay. Migration 004 gives the PINs that nobody replaces 30 days. After that they are deleted, and those players ask an admin for a new password. The older program refuses to start on the updated database, so **back up the database first**: going back means restoring that copy.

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
