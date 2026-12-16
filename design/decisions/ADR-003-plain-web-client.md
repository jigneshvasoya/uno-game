# ADR-003: Build the client without a framework

- **Status:** Proposed
- **Date:** 2026-12-15
- **Requirements:** none yet

## Context

The client has five screens and redraws from one complete view sent by the server.

## Options considered

| Option | For | Against |
|---|---|---|
| Plain HTML, CSS and JavaScript modules | No build step or packages; ships inside the Go program | We organize the code ourselves |
| React or similar | Familiar; scales to large interfaces | Adds Node, packages and a second build |
| htmx with Go templates | Little JavaScript | Awkward for card selection and animation |

## Decision

Use plain HTML, CSS and JavaScript modules, embedded with Go's `embed` package.

## Consequences

- One program contains the whole app, which keeps the Docker image small.
- The client holds no rules. The server says which cards are playable.
- If the interface grows well beyond these screens, reconsider a framework.
