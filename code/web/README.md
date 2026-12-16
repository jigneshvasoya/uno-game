# Web client

React with TypeScript, built with Vite ([ADR-003](../../design/decisions/ADR-003-react-client.md)). It shows the screens of [DES-002](../../design/features/DES-002-screens.md) as [DES-003](../../design/features/DES-003-web-client.md) designs them.

| Command | Purpose |
|---|---|
| `npm ci` | Install packages from the lock file |
| `npm run dev` | Serve the client with Vite, passing `/api` to the Go server on port 8080 (`API_URL` to change) |
| `npm run build` | Type-check and write the client to `dist/` |
| `npm test` | Run the client's unit tests with Vitest |

| Path | Contents |
|---|---|
| `src/api.ts`, `src/types.ts` | The server's routes and the shapes they send |
| `src/useSession.ts`, `src/useTableView.ts` | Who is signed in, and the latest table view from `/api/events` |
| `src/play.ts` | What the table shows for a view: controls, headings, seat order, announcements |
| `src/screens/` | Home, Waiting to start, Table (with Paused and Choose a color), Results, Past games, Player |
| `src/components/` | Card, Hand, dialogs, color shapes |
| `public/cards/` | Card images, generated with `knowledge-base/card-deck/generate.py`. Do not edit them by hand. |
| `public/fonts/` | Fredoka SemiBold and its license |

`dist/` is not committed. `scripts/build.sh` builds it and then compiles the server with the `client` build tag, which embeds it (`client_embed.go`). Without the tag, the server serves a short placeholder page, so Go builds and tests need no Node. The Docker image builds the client in a Node stage.
