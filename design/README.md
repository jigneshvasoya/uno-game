# Design

| Path | Purpose |
|---|---|
| `architecture/` | System-wide design |
| `features/` | One design per feature |
| `diagrams/` | Diagrams shared by several documents |
| `decisions/` | Architecture decision records |
| `templates/` | Starting points for designs and decisions |
| `traceability.md` | Requirement to design, code and tests |

Diagrams are written in Mermaid, so they render on GitHub and show up in diffs.

Status: `Draft` -> `Approved` -> `Superseded`. Only the project owner approves.

## Index

| ID | Title | Status |
|---|---|---|
| [DES-001](architecture/DES-001-system-architecture.md) | System architecture | Draft |
| [DES-002](features/DES-002-screens.md) | Screens | Draft |
| [ADR-001](decisions/ADR-001-in-memory-state.md) | Keep game state in memory | Proposed |
| [ADR-002](decisions/ADR-002-server-sent-events.md) | Send updates with server-sent events | Proposed |
| [ADR-003](decisions/ADR-003-plain-web-client.md) | Build the client without a framework | Proposed |
| [ADR-004](decisions/ADR-004-no-accounts.md) | Let players join without accounts | Proposed |
