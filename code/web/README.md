# Web client

React with TypeScript, built with Vite ([ADR-003](../../design/decisions/ADR-003-react-client.md)). For now it is a placeholder page that shows the table state from `/api/events`.

| Command | Purpose |
|---|---|
| `npm ci` | Install packages from the lock file |
| `npm run dev` | Serve the client with Vite, passing `/api` to the Go server on port 8080 (`API_URL` to change) |
| `npm run build` | Type-check and write the client to `dist/` |

`dist/` is not committed. `scripts/build.sh` builds it and then compiles the server with the `client` build tag, which embeds it (`client_embed.go`). Without the tag, the server serves a short placeholder page, so Go builds and tests need no Node.
