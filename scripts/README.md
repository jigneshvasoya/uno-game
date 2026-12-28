# Scripts

| Script | Purpose |
|---|---|
| `build.sh` | Compile the server to `code/bin/uno-server`, embedding the web client when `npm` is available (`SKIP_CLIENT=1` to skip) |
| `run.sh` | Run the server locally (`PORT`, default 8080; `DATABASE_URL` required) |
| `stack.sh [up\|rebuild\|status\|logs\|down]` | Manage the Docker Compose stack in `code/docker/` that `build-agent` keeps running. `up` and `rebuild` wait for `/healthz` and record the built commit in `var/stack/built-commit`. They also make the HTTPS certificate in `var/certs/`, and renew it in its last 30 days. Needs `openssl`. |
| `test.sh [suite]` | Run `unit`, `smoke`, `uat`, `regression` or `full` (default). Set `TEST_DATABASE_URL` to a disposable PostgreSQL database to include the store tests. |
| `security.sh [suite]` | Run the open-source security scanners in Docker: `secrets`, `staged`, `code`, `deps`, `image`, `lint` or `full` (default). See [`security/`](../security/README.md). |

They work from any directory.
