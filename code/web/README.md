# Web client

React with TypeScript, built with Vite ([ADR-003](../../design/decisions/ADR-003-react-client.md)). It shows the screens of [DES-002](../../design/features/DES-002-screens.md) as [DES-003](../../design/features/DES-003-web-client.md) designs them.

## Commands

Run these in `code/web/`.

| Command | Purpose |
|---|---|
| `npm ci` | Install packages from the lock file |
| `npm run dev` | Serve the client with Vite, passing `/api` to the Go server on port 8080 (`API_URL` to change) |
| `npm run build` | Type-check and write the client to `dist/` |
| `npm test` | Run the client's unit tests with Vitest |

## Contents

| Path | Contents |
|---|---|
| `src/api.ts`, `src/types.ts` | The server's routes and the shapes they send |
| `src/useSession.ts`, `src/useTableView.ts` | Who is signed in, and what `/api/events` sends: the account, the features that are on and the latest table view |
| `src/play.ts` | What the table shows for a view: controls, headings, seat order, announcements |
| `src/screens/` | Home, Waiting for an admin, Choose a password, Waiting to start, Table (with Paused and Choose a color), Results, Past games, Player |
| `src/screens/admin/` | The admin area, loaded only when an admin opens it |
| `src/testServer.ts` | Stand-in for the server, for tests |
| `src/components/` | Card, Hand, dialogs, color shapes |
| `public/cards/`, `public/themes/` | Card images of the Classic theme and the others, generated with [`generate.py`](../../knowledge-base/card-deck/README.md#generating-cards). Do not edit them by hand. |
| `public/fonts/` | Fredoka SemiBold and its license |

## How it is built into the server

`dist/` is not committed. `scripts/build.sh` builds it and then compiles the server with the `client` build tag, which embeds it ([`client_embed.go`](client_embed.go)). Without the tag, the server serves a short placeholder page, so Go builds and tests need no Node. The Docker image builds the client in a Node stage.
