# Scripts

| Script | Purpose |
|---|---|
| `build.sh` | Compile the server to `code/bin/uno-server`, embedding the web client when `npm` is available (`SKIP_CLIENT=1` to skip) |
| `run.sh` | Run the server locally (`PORT`, default 8080; `DATABASE_URL` required) |
| `test.sh [suite]` | Run `unit`, `smoke`, `uat`, `regression` or `full` (default). Set `TEST_DATABASE_URL` to a disposable PostgreSQL database to include the store tests. |

They work from any directory.
