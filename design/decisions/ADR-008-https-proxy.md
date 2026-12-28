# ADR-008: Add HTTPS with Traefik in the Compose stack

- **Status:** Accepted by the project owner, 2026-12-28
- **Date:** 2026-12-28
- **Requirements:** REQ-004

## Context

PINs and session cookies travel over plain HTTP, and the game's port is open to the local network (SEC-004). [DES-001](../architecture/DES-001-system-architecture.md) expected an HTTPS proxy outside the stack, but never provided one.

The project owner wants the game reachable only from their own computer for now, and from the internet later. They asked for a proxy with a self-signed certificate until then.

## Options considered

Each image was scanned on 2026-12-28 for High and Critical flaws that have a fix. One busybox flaw is in every Alpine image here and is already tracked as SEC-017.

| Option | For | Against |
|---|---|---|
| Traefik | Nothing new in the scan. Can fetch and renew a public certificate later. Runs without root. | More settings than Caddy |
| Caddy | Shortest configuration, and also renews public certificates | 8 High flaws in the current image. Makes its own certificate authority, which would have to be trusted to remove the browser warning. |
| nginx | Best known | 2 more busybox flaws in the image. Public certificates need another tool. |
| HAProxy | Nothing new in the scan | More work to set up public certificates |
| HTTPS in the Go server | No extra service | Not the proxy the owner asked for, and puts certificate handling in the game |

## Decision

Run Traefik as a third service, `proxy`, in the Compose stack, with a self-signed certificate for `localhost`. Publish it, and the app's own port, on `127.0.0.1` only.

## Consequences

- Phones and other computers on the home network can no longer open the game. They get access again when it goes on the internet, or if the owner asks for it sooner.
- Browsers warn about the certificate until the owner accepts or trusts it.
- The stack has one more image to scan and keep up to date.
- The app and the proxy share a network with fixed addresses, `172.31.250.0/29`, so that the app can trust exactly one address. If another network on the computer uses that range, it has to be changed in `compose.yaml`.
