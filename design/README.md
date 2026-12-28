# Design

How the game is built and why: the designs, decision records and diagrams. Maintained by `design-agent`.

![The game table](features/screens/table.png)

## Index

| ID | Title | Status |
|---|---|---|
| [DES-001](architecture/DES-001-system-architecture.md) | System architecture | Approved |
| [DES-002](features/DES-002-screens.md) | Screens | Approved |
| [DES-003](features/DES-003-web-client.md) | Web client | Approved |
| [DES-004](features/DES-004-card-themes.md) | Card themes | Approved |
| [DES-005](features/DES-005-accounts-and-approval.md) | Accounts, passwords and sign-up approval | Approved |
| [DES-006](features/DES-006-admin-area-and-features.md) | Admin area and feature flags | Approved |
| [ADR-001](decisions/ADR-001-sqlite-storage.md) | Store games in SQLite | Superseded |
| [ADR-002](decisions/ADR-002-server-sent-events.md) | Send updates with server-sent events | Accepted |
| [ADR-003](decisions/ADR-003-react-client.md) | Build the client with React | Accepted |
| [ADR-004](decisions/ADR-004-name-and-pin.md) | Identify players by name and PIN | Superseded |
| [ADR-005](decisions/ADR-005-gin-server.md) | Build the server with Gin | Accepted |
| [ADR-006](decisions/ADR-006-postgres-storage.md) | Store games in PostgreSQL (supersedes ADR-001) | Accepted |
| [ADR-007](decisions/ADR-007-pregenerated-theme-images.md) | Ship each card theme as generated image files | Accepted |
| [ADR-008](decisions/ADR-008-https-proxy.md) | Add HTTPS with Traefik in the Compose stack | Accepted |
| [ADR-009](decisions/ADR-009-name-and-password.md) | Identify players by name and password (supersedes ADR-004) | Accepted |
| [ADR-010](decisions/ADR-010-built-in-feature-flags.md) | Keep feature flags in the game's own database | Accepted |
| [ADR-011](decisions/ADR-011-admin-sign-in-lock.md) | Count wrong passwords for an admin by network address | Accepted |
| [ADR-012](decisions/ADR-012-admin-from-env.md) | Create the admin from the settings file | Accepted |
| [ADR-013](decisions/ADR-013-admin-password-hash.md) | Keep only a hash of the admin password in `.env` | Accepted |
| [ADR-014](decisions/ADR-014-limited-database-account.md) | Run the app with a limited database account | Proposed |

[API](api.md) lists every route of the server. [Traceability](traceability.md) links every requirement to its design, code and tests.

## Contents

| Path | Purpose |
|---|---|
| [`architecture/`](architecture/README.md) | System-wide design |
| [`features/`](features/README.md) | One design per feature, and the screens |
| [`diagrams/`](diagrams/README.md) | Diagrams shared by several documents |
| [`decisions/`](decisions/README.md) | Architecture decision records |
| [`templates/`](templates/) | Starting points for designs and decisions |
| [`api.md`](api.md) | Every route of the server, with its errors |
| [`traceability.md`](traceability.md) | Requirement to design, code and tests |

Documents are Markdown, so GitHub displays them and shows changes clearly. Diagrams are styled Mermaid, and the architecture picture is an editable draw.io SVG; see [Diagrams](diagrams/README.md) for how to draw and change them. The card artwork is in [`knowledge-base/card-deck/`](../knowledge-base/card-deck/).

## Status

| Document | Moves through |
|---|---|
| Design | `Draft` -> `Approved` -> `Superseded` |
| Decision | `Proposed` -> `Accepted` -> `Superseded` |

Only the project owner approves.
