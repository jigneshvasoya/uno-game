# Image scan report

- **Scanned:** 2026-12-28, the three images built at commit [`3805f73`](https://github.com/jigneshvasoya/uno-game/commit/3805f73) on amd64, by the [Security workflow](https://github.com/jigneshvasoya/uno-game/actions/runs/52400523503). The owner's arm64 images were last scanned from PR 26, and passed.
- **Tools:** Trivy 0.77.0, hadolint 2.18.0
- **Kept by:** `image-scan-agent`, with `scripts/security.sh image`

## Result

The scan passes with no exceptions: no image has a High or Critical flaw that has a fix.

| Checked | High or Critical, with a fix | Before PR 28 |
|---|---|---|
| Three Dockerfiles | hadolint: informational notes only, `USER` by name instead of number | the same |
| `uno-game:local`, the app | none, no secrets | none; 23 before PR 23 (SEC-013) |
| `uno-game-db:local`, PostgreSQL | none, no secrets | 1 High in busybox; 1 Critical and 29 High in `gosu` |
| `uno-game-proxy:local`, Traefik | none, no secrets | 1 High in busybox |

The bill of materials for the app image is written to `var/security/app.cdx.json` (CycloneDX) by each scan.

| Base image | Digest |
|---|---|
| `node:24-alpine` | `sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f`; only builds the client |
| `golang:1.27-alpine` | `sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa`; only builds the server |
| `gcr.io/distroless/static-debian13:nonroot` | `sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`; base of the app and the proxy |
| `postgres:18-alpine` | `sha256:8b91ad9fee480dd9c050dd82285299bd6922db2a7cf19afb00fdb936ec561ce5` |
| `traefik:v3` | `sha256:1b619d8d1a5b81c0669c88bb131d09e8fbf578f5105e6d4bc516121ef7db0a09`, version 3.8.3; only its program is used |

## How SEC-017 was fixed

The official images did not have these fixes yet, so the stack builds its own from them:

- **busybox in the database image, CVE-2026-124747:** updated from Alpine's package server.
- **`gosu` in the database image:** removed. It only switched from root to the `postgres` user at start-up, and the container now starts as `postgres`. Earlier scans skipped it.
- **busybox in the proxy image:** gone. Only the Traefik program is copied, onto the same base as the app.

## Settings, checked by reading

| Setting | State |
|---|---|
| Non-root user in all three images; no shell or package manager in the app and proxy | Good |
| No `.env` or source in the final image | Good |
| Database port not published | Good |
| No privileged mode, host network or Docker socket | Good |
| Ports published on `127.0.0.1` only | Good |
| Every service: no root, no capabilities, `no-new-privileges`, read-only file system, limits on memory and processes, no Docker socket | Good |
| Base images pinned by digest. Alpine's fixed busybox is installed at build time without a fixed version. | Good |
