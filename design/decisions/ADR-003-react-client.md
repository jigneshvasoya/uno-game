# ADR-003: Build the client with React

- **Status:** Accepted by the project owner, 2026-12-15
- **Date:** 2026-12-15
- **Requirements:** All

## Context

The client has eight screens, live updates and interactive cards. The project owner chose React.

## Options considered

| Option | For | Against |
|---|---|---|
| React | Suits interactive screens; widely known; reusable card and table components | Adds Node, packages and a second build |
| Plain JavaScript | No build step | We would organize a growing client ourselves |

## Decision

Use React with TypeScript, built with Vite. Keep the server's latest view in React state, and add no state library. Embed the built client in the Go program.

The owner chose React, then approved TypeScript and Vite with the design.

## Consequences

- Building a release needs Node as well as Go. The finished container needs neither.
- The client holds no game rules. The server says which cards are playable.
- Packages need regular updates, and a lock file is committed.
