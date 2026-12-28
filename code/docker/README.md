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
| `app` | Built from `Dockerfile` | Gets `PORT`, `GIN_MODE=release`, `DATABASE_URL` and `TRUSTED_PROXIES`. Published on `PORT` (default 8080). Healthy when `uno-server -healthcheck` gets 200 from `/healthz`. |
| `db` | `postgres:18-alpine` | Data in the `pgdata` volume. Not published to the host. The app starts once it is healthy. |

## Behind a proxy

The server refuses an address for 15 minutes after 20 wrong PINs. Behind a proxy, every player has the proxy's address until you set `TRUSTED_PROXIES` in `code/docker/.env`, so one person could block sign-in for everyone. Start the stack again after changing it.

| Where the proxy runs | Value |
|---|---|
| On the Docker host, forwarding to the published port | The gateway of the stack's network: `docker network inspect uno-game_default --format '{{(index .IPAM.Config 0).Gateway}}'` |
| In a container on the stack's network | That container's address. Give it a fixed one. |

The proxy must send three headers. For nginx:

```nginx
proxy_set_header Host $http_host;                              # or sign-in is refused as cross-site
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;   # the player's address
proxy_set_header X-Forwarded-Proto $scheme;                    # marks the session cookie Secure
```

- Let players reach only the proxy, and close the game's own port to them at the router or hosting firewall. Docker can pass on direct connections from the gateway's address, and those could then claim any address. Docker's published ports bypass `ufw`.
- Check the gateway again after `down`, because Docker can choose another one.
- Never use a wide range such as `0.0.0.0/0`. Anyone in a trusted range can claim any address and avoid the limit.
- Leave it empty without a proxy.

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
