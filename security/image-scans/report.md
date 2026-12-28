# Image scan report

- **Scanned:** 2026-12-28, app image built from the code of PR 26 on amd64. The owner's arm64 images of PR 24 passed the same scan.
- **Tools:** Trivy 0.77.0, hadolint 2.18.0
- **Kept by:** `image-scan-agent`, with `scripts/security.sh image`

## Result

The scan passes, because its one open flaw is tracked in the [risk register](../risk-register.md).

| Checked | High or Critical, with a fix | Notes |
|---|---|---|
| Dockerfile | none | hadolint: one informational note, `USER` by name instead of number |
| App image, Debian 13.8 base | none | No secrets, no failed image settings |
| App image, Go program | none | 23 before the module update (SEC-013) |
| `postgres:18-alpine`, Alpine 3.25.1 | 1 High | SEC-017 |
| `traefik:v3`, Alpine and Go program | 1 High | SEC-017, the same busybox flaw |
| `postgres:18-alpine`, `gosu` | 30: 1 Critical, 29 High | Not usable here; skipped by the scan. See below. |

The bill of materials for the app image is written to `var/security/app.cdx.json` (CycloneDX) by each scan.

| Image | Digest |
|---|---|
| `gcr.io/distroless/static-debian13:nonroot` | Base of the app image; pulled by tag at build time |
| `postgres:18-alpine` | `sha256:8b91ad9fee480dd9c050dd82285299bd6922db2a7cf19afb00fdb936ec561ce5` |

## Triage

- **busybox (SEC-017), CVE-2026-124747:** a flaw in resuming FTP downloads with `wget`. Neither the database nor the proxy container runs it. It clears when the official image is rebuilt on a newer Alpine package.
- **`gosu`:** the flaws are in the Go library built into it, mostly in TLS, certificates and HTTP. `gosu` only switches from root to the `postgres` user at start-up and uses none of these.

## Settings, checked by reading

| Setting | State |
|---|---|
| Non-root user, no shell or package manager in the app image | Good |
| No `.env` or source in the final image | Good |
| Database port not published | Good |
| No privileged mode, host network or Docker socket | Good |
| Ports published on `127.0.0.1` only | Good |
| Proxy: no root, no capabilities, `no-new-privileges`, read-only file system, no Docker socket | Good |
| Dropped capabilities, `no-new-privileges` and read-only file system for `app` and `db`; memory limits | Missing, SEC-014 |
| Base images pinned by digest | Missing, SEC-018 |
