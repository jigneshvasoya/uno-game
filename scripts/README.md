# Scripts

| Script | Purpose |
|---|---|
| `build.sh` | Compile the server to `code/bin/uno-server` |
| `run.sh` | Run the server locally (`PORT`, default 8080) |
| `stack.sh [up\|rebuild\|status\|logs\|down]` | Manage the Docker Compose stack in `code/docker/` that `build-agent` keeps running. `up` and `rebuild` wait for `/healthz` and record the built commit in `var/stack/built-commit`. |
| `test.sh [suite]` | Run `unit`, `smoke`, `uat`, `regression` or `full` (default) |

They work from any directory.
