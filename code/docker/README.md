# Docker

Dockerfiles and compose files, maintained by `build-agent`.

| File | Purpose |
|---|---|
| `Dockerfile` | Builds the React client with Node, then the Go server with the client embedded, into a small non-root image. The build context is `code/`. |
| `Dockerfile.dockerignore` | Files kept out of that build context |
| `compose.yaml` | Runs the whole game: the server and PostgreSQL |
| `.env.example` | Settings for `compose.yaml`. Copy it to `.env`. |

## Run the game

From the repository root:

```sh
cp code/docker/.env.example code/docker/.env   # set POSTGRES_PASSWORD
docker compose -f code/docker/compose.yaml up --build
```

Open <http://localhost:8080>. `GET /healthz` answers when the server is up.

Stop with `docker compose -f code/docker/compose.yaml down`. Add `-v` only to delete the database too.

## Services

| Service | Image | Notes |
|---|---|---|
| `app` | Built from `Dockerfile` | Gets `PORT`, `GIN_MODE=release` and `DATABASE_URL`. Published on `PORT` (default 8080). Healthy when `uno-server -healthcheck` gets 200 from `/healthz`. |
| `db` | `postgres:18-alpine` | Data in the `pgdata` volume. Not published to the host. The app starts once it is healthy. |

## Build the image alone

```sh
docker build -f code/docker/Dockerfile -t uno-game code
docker run --rm -p 8080:8080 -e DATABASE_URL=postgres://... uno-game
```

## Scan the images

`scripts/security.sh image` checks the Dockerfile, the app image and the PostgreSQL image. Build the stack first, or set `IMAGE` to the image to scan. The latest result is in the [image scan report](../../security/image-scans/report.md).

## Not covered yet

- **HTTPS:** DES-001 puts the server behind HTTPS. That proxy depends on where the game is hosted, so it is not in this stack.
- **Backups:** back up the `pgdata` volume, for example with `pg_dump`.
- **Hardening:** container limits, a limited database account and images pinned by digest are open in the [risk register](../../security/risk-register.md) (SEC-014, SEC-018).
