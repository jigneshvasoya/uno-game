# Code

The Go server, the React client, their Docker files and their tests. To run the game, see the [main README](../README.md#run-the-game-with-docker-compose).

## Contents

| Path | Purpose |
|---|---|
| [`cmd/server/`](cmd/server/) | Program entry point. `-healthcheck` checks a running server and exits. `admin` manages the [admins](#admins). |
| [`internal/server/`](internal/server/) | HTTP layer: Gin routes, event stream, serving the client. The only package that imports Gin. |
| [`internal/store/`](internal/store/) | PostgreSQL access and schema migrations (`migrations/*.sql`). The only package that uses the database. |
| [`internal/game/`](internal/game/README.md) | Game rules, with no HTTP or storage code |
| [`internal/table/`](internal/table/) | The site's one game: joining, starting, pausing, timers, times and each player's view |
| [`internal/password/`](internal/password/README.md) | Password rules, Argon2id hashes and temporary passwords |
| [`internal/feature/`](internal/feature/) | The feature flags that admins switch. Add a flag to the list in `feature.go`. |
| [`internal/theme/`](internal/theme/) | The list of card themes |
| [`web/`](web/README.md) | React client, built with Vite and embedded with the `client` build tag |
| [`docker/`](docker/README.md) | Dockerfiles and the Compose stack |
| [`tests/`](tests/README.md) | Smoke, UAT and regression suites |

## Admins

New players wait until an admin accepts them. The server creates the first admin when it starts, from two settings in `code/docker/.env`:

| Setting | Meaning |
|---|---|
| `ADMIN_NAME` | The admin's player name, `Admin` if not set. A player who already has this name becomes the admin and keeps their history. |
| `ADMIN_PASSWORD` | At least 12 characters, not a common password, and without the admin's name. Put it in single quotes. |

To change the password, or if it is forgotten, edit the file and run `scripts/stack.sh up`. The password in the file replaces any other at each start. If it is refused, the game runs without the change, and `scripts/stack.sh` shows the reason.

For another admin, that person signs up on the site first. Then run this on the server computer. It asks for a new password twice:

```sh
docker compose -f code/docker/compose.yaml exec app uno-server admin set NAME
```

`admin remove NAME` makes an ordinary player again, and `admin list` shows the admins. An admin made this way who forgot their password gets a new one with `admin set`. For other players, use **Reset password** in the admin area at `/admin`.

### Sample users

To try the admin area, set `SAMPLE_USERS=true` in `code/docker/.env` and run `scripts/stack.sh up`. It adds three accepted and three waiting users, all named "Sample ...". Nobody can sign in as one of them until an admin resets its password.

Set it to `false` and run the script again to delete them. A sample account for which someone chose a password stays.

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
| `ADMIN_NAME`, `ADMIN_PASSWORD` | The [admin](#admins) to set up at start. Without a password, none is set up. |
| `SAMPLE_USERS` | `true` adds the [sample users](#sample-users); anything else deletes them |
| `GIN_MODE` | `release` in production |
| `TEST_DATABASE_URL` | A disposable database for the store tests, which are skipped without it |

## Related documents

- [System architecture](../design/architecture/DES-001-system-architecture.md) and [API reference](../design/api.md)
- [Traceability](../design/traceability.md), from each requirement to its code and tests
- [Scripts](../scripts/README.md) that build, run and test the code
