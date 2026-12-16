# ADR-005: Build the server with Gin

- **Status:** Accepted by the project owner, 2026-12-15
- **Date:** 2026-12-15
- **Requirements:** All

## Context

The server needs routes, input checks and event streams. The project owner chose Gin.

## Options considered

| Option | For | Against |
|---|---|---|
| Gin | Route groups, middleware and JSON checks included; widely used | Adds dependencies |
| Go standard library | No dependencies | More code for checks and middleware |

## Decision

Use Gin in `internal/server` only. Other packages do not import it.

## Consequences

- The existing `/healthz` endpoint moves to Gin.
- Gin runs in release mode in production, and its trusted proxies are set explicitly, so limits by network address cannot be bypassed.
- The rules and the table can be tested without HTTP.
