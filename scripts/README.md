# Scripts

| Script | Purpose |
|---|---|
| `build.sh` | Compile the server to `code/bin/uno-server`, embedding the web client when `npm` is available (`SKIP_CLIENT=1` to skip) |
| `run.sh` | Run the server locally (`PORT`, default 8080; `DATABASE_URL` required) |
| `stack.sh [up\|rebuild\|candidate\|status\|logs\|down]` | Manage the Docker Compose stack in `code/docker/` that `build-agent` keeps running. `up` and `rebuild` wait for `/healthz` and record the built version and commit in `var/stack/`. `candidate` does a `rebuild` as the next release candidate and tags it, without pushing; see the [`release` skill](../.claude/skills/release/SKILL.md). They also make the HTTPS certificate in `var/certs/`, and renew it in its last 30 days. Needs `openssl`. |
| `version.sh [base\|next\|rc]` | Work out the version number of a build. `build.sh` and `stack.sh` call it, so each build gets a new one, such as `1.0.1-dev.7`. The release being worked towards is in [`VERSION`](../VERSION). |
| `release-check.sh` | Check that approvals, test results, the risk register and the security reports are ready for a release. Reads documents only. |
| `test.sh [suite]` | Run `unit`, `smoke`, `uat`, `regression` or `full` (default). Set `TEST_DATABASE_URL` to a disposable PostgreSQL database to include the store tests. |
| `security.sh [suite]` | Run the open-source security scanners in Docker: `secrets`, `staged`, `code`, `deps`, `image`, `lint` or `full` (default). See [`security/`](../security/README.md). |

They work from any directory.
