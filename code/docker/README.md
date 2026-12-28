# Docker

The Docker images and the Compose stack that run the game: an HTTPS proxy, the server, PostgreSQL and a daily backup. Maintained by `build-agent`.

## Contents

| File | Purpose |
|---|---|
| [`Dockerfile`](Dockerfile) | Builds the React client with Node, then the Go server with the client embedded, into a small non-root image. The build context is `code/`. |
| [`db/Dockerfile`](db/Dockerfile) | The official PostgreSQL image with a fixed busybox and without `gosu`, and the backup script |
| [`db/backup.sh`](db/backup.sh) | Makes the [daily backups](#backups) |
| [`proxy/Dockerfile`](proxy/Dockerfile) | Traefik from its official image, on a base without a shell |
| [`Dockerfile.dockerignore`](Dockerfile.dockerignore) | Files kept out of that build context |
| [`compose.yaml`](compose.yaml) | Runs the whole game: the HTTPS proxy, the server, PostgreSQL and the backups |
| [`proxy/traefik.yaml`](proxy/traefik.yaml) | Sends the proxy's requests to the server, and names the certificate |
| [`.env.example`](.env.example) | Settings for `compose.yaml`. Copy it to `.env`. |

## Run the game

From the repository root:

```sh
cp code/docker/.env.example code/docker/.env   # set POSTGRES_PASSWORD and ADMIN_PASSWORD
scripts/stack.sh up
```

Open <https://localhost:8443>. The script makes the certificate, starts the stack and waits until it answers. Without the certificate, `docker compose up` refuses to start the proxy.

The script replaces the admin password in `.env` with a hash of it. The server creates the [admin](../README.md#admins) with the password from `.env`. An admin has to accept each new player.

Stop with `scripts/stack.sh down`. The database is kept.

Use one address to play. `http://localhost:8080` also answers, for checks and tests, but a sign-in at the HTTPS address does not carry over to it.

## Services

| Service | Image | Notes |
|---|---|---|
| `proxy` | Built from `proxy/Dockerfile` | Ends HTTPS, on `HTTPS_PORT` (default 8443). Runs as you, without extra rights, and cannot reach the database. |
| `migrate` | The image of `app` | Updates the database before the app starts, sets up the account `uno_app`, and ends. It alone, `db` and `backup` get the password of the database's owner ([ADR-014](../../design/decisions/ADR-014-limited-database-account.md)). |
| `app` | Built from `Dockerfile` | Signs in to the database as `uno_app`, which can play the game but not change tables or the logs. Gets `PORT`, `GIN_MODE=release`, `DATABASE_URL`, `TRUSTED_PROXIES`, and the [admin and sample user settings](../README.md#admins). Published on `PORT` (default 8080), without HTTPS. Healthy when `uno-server -healthcheck` gets 200 from `/healthz`. |
| `db` | Built from `db/Dockerfile` | Runs as the `postgres` user. Data in the `pgdata` volume. Not published to the host. `migrate` and the app start once it is healthy. |
| `backup` | The image of `db` | Makes the [daily backups](#backups). Runs as you, without extra rights. |

`admin-hash` runs only for a moment, when `scripts/stack.sh` finds a new admin password in `.env`.

Every service runs without root, Linux capabilities or a way to gain rights, on a read-only file system, and with a limit on its memory and processes. `docker stats` shows what each one uses.

`scripts/stack.sh` writes a random `APP_DB_PASSWORD` for `uno_app` to `.env` when there is none. To change it, delete that line and run `scripts/stack.sh rebuild`. Without the script, `docker compose` refuses to start until you set one, of letters and digits only.

## Backups

The `backup` service saves the database in `var/backups/` once a day, and at the first start. It checks that the copy can be read, and keeps the newest three, together with the copies made at each release. Only your account can read them. Other files in the folder are left alone.

When the database holds fewer finished games than the last copy, something was lost, and the service makes no copy and deletes none. Copy the folder elsewhere before playing on: once as many new games are finished, the daily copies start again. If the games were removed on purpose, move the old copies to another folder.

A copy made at a release goes after three daily ones. To be able to go back to an older version later than that, copy it elsewhere.

`docker compose -f code/docker/compose.yaml logs backup` shows what it did. `scripts/stack.sh status` shows it as unhealthy when the last copy is more than a day old. The copies are on this computer only, so copy the folder elsewhere if losing the computer must not lose the games. They hold password hashes: keep them encrypted there.

A copy names the account `uno_app`. Restoring one with `pg_restore --no-privileges` works on a server that does not have that account yet, and the `migrate` step then gives it its rights.

## The certificate

`scripts/stack.sh` makes a self-signed certificate for `localhost` in `var/certs/`, which Git ignores. It lasts a year, and `up` or `rebuild` replaces it in its last 30 days. The browser warns about it until you do one of these:

- **Accept it:** choose Advanced, then continue to `localhost`. The browser may ask again later.
- **Trust it, in Chrome or Chromium on Linux:** install `libnss3-tools`, run the command below and restart the browser. Run it again when the certificate is replaced.

  ```sh
  certutil -d sql:$HOME/.pki/nssdb -A -t "P,," -n uno-game -i var/certs/cert.pem
  ```

The certificate covers only `localhost` and cannot vouch for any other site.

Never share `var/certs/key.pem`.

## Who can reach the game

Only this computer, because both ports are published on `127.0.0.1`. Going on the internet needs a design change first: a domain name, a public certificate, and the High findings in the [risk register](../../security/risk-register.md) closed.

The server refuses an address for 15 minutes after 20 wrong passwords, and believes the player address that the proxy sends. `TRUSTED_PROXIES` in `compose.yaml` must stay the proxy's own address, because whoever is trusted there can claim any address and avoid the limit.

The proxy and the app share the network `172.31.250.0/29`. If Docker reports that the range is in use, change it in all four places in `compose.yaml`.

## Build the image alone

```sh
docker build -f code/docker/Dockerfile -t uno-game code
docker run --rm -p 8080:8080 -e DATABASE_URL=postgres://... uno-game
```

## Scan the images

`scripts/security.sh image` checks the three Dockerfiles and their images. Build the stack first. The latest result is in the [image scan report](../../security/image-scans/report.md).

## Move to newer base images

The Dockerfiles name each base image by tag and by digest, its exact contents. A build therefore never changes by itself, and gets no fixes by itself either. When the weekly scan reports a flaw in one, or before a release:

1. Print the digest that the tag has now, for example for `node:24-alpine`:

   ```sh
   docker buildx imagetools inspect node:24-alpine --format '{{.Manifest.Digest}}'
   ```

2. Replace the digest after the `@` in the Dockerfile. `static-debian13` is in two of them. The digest covers all processor types, so it also fits the owner's arm64 computer.
3. Run `scripts/stack.sh rebuild` on a throwaway stack, the tests and `scripts/security.sh image`, and open a pull request.

Only the fixed busybox in `db/Dockerfile` still comes from Alpine's package server at build time. Remove that step once the official image has the fix.

## Not covered yet

- **The internet:** see [Who can reach the game](#who-can-reach-the-game).
