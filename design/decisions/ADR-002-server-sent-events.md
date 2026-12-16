# ADR-002: Send updates with server-sent events

- **Status:** Accepted by the project owner, 2026-12-15
- **Date:** 2026-12-15
- **Requirements:** REQ-002, REQ-008

## Context

Players must see each other's moves at once (REQ-002). They send few messages, because the game is turn-based.

## Options considered

| Option | For | Against |
|---|---|---|
| Server-sent events, with POST for actions | Supported by Gin and by browsers, which reconnect by themselves; easy to test | One direction only; proxies must not buffer the stream |
| WebSocket | Both directions on one connection | Needs another library and our own reconnect and error handling |
| Repeated polling | Simplest | Slow updates or wasted requests |

## Decision

Use server-sent events for table views and ordinary POST requests for actions.

## Consequences

- Errors use normal HTTP status codes.
- The server sends a comment every 20 seconds to keep the connection open and notice lost players.
- HTTP/1.1 browsers allow about six connections to a site, so many tabs in one browser can stall. HTTP/2 avoids this.
- Fast features such as live chat might justify WebSocket later.
