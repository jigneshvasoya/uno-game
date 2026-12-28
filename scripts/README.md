# Scripts

The commands that build, run, test, scan and release the game. They work from any directory. Maintained by `build-agent`.

## Contents

| Script | Purpose |
|---|---|
| [`build.sh`](build.sh) | Compile the server to `code/bin/uno-server`, embedding the web client when `npm` is available (`SKIP_CLIENT=1` to skip) |
| [`run.sh`](run.sh) | Run the server locally (`PORT`, default 8080; `DATABASE_URL` required) |
| [`stack.sh [up\|rebuild\|candidate\|status\|logs\|down]`](stack.sh) | Manage the Docker Compose stack in `code/docker/` that `build-agent` keeps running. `up` and `rebuild` wait for `/healthz` and record the built version and commit in `var/stack/`. `candidate` does a `rebuild` as the next release candidate and tags it, without pushing; see the [`release` skill](../.claude/skills/release/SKILL.md). They also make the HTTPS certificate in `var/certs/`, and renew it in its last 30 days, replace a new admin password in `code/docker/.env` with its hash, and start the daily backup. Needs `openssl`. |
| [`version.sh [base\|next\|rc]`](version.sh) | Work out the version number of a build. `build.sh` and `stack.sh` call it, so each build gets a new one, such as `1.0.1-dev.7`. The release being worked towards is in [`VERSION`](../VERSION). |
| [`release-check.sh`](release-check.sh) | Check that approvals, test results, the risk register and the security reports are ready for a release. Reads documents only. |
| [`test.sh [suite]`](test.sh) | Run `unit`, `smoke`, `uat`, `regression` or `full` (default). Set `TEST_DATABASE_URL` to a disposable PostgreSQL database to include the store tests, and `TEST_REPORTS` to a directory to save the results. |
| [`test-report.py DIR`](test-report.py) | Make one readable report, `index.html`, from the results that `test.sh` saved. Fails when a test failed or was skipped, or a suite has no results. Needs Python 3. |
| [`security.sh [suite]`](security.sh) | Run the open-source security scanners in Docker: `secrets`, `staged`, `code`, `deps`, `image`, `lint`, `owasp` or `full` (default). See [`security/`](../security/README.md). |
| [`owasp.py`](owasp.py) | The checks and report of `security.sh owasp`, which calls it. `owasp_test.py` tests it. See [the OWASP scan](../security/README.md#scan-for-the-owasp-top-10). |

## Common tasks

```sh
scripts/stack.sh up         # start the game with Docker
scripts/stack.sh rebuild    # rebuild it after a code change
scripts/test.sh unit        # run one test suite
scripts/security.sh code    # run one group of scans
```

## Related documents

- [Run the game](../README.md#run-the-game-with-docker-compose) and the [Docker guide](../code/docker/README.md)
- [Test suites](../code/tests/README.md)
- [Security scans](../security/README.md#run-the-scans)
