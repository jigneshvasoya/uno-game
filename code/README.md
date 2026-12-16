# Code

| Path | Purpose |
|---|---|
| `cmd/server/` | Program entry point |
| `internal/server/` | HTTP layer |
| `internal/game/` | Game rules, with no HTTP or storage code |
| `web/` | Browser client |
| `docker/` | Dockerfiles and compose files |
| `tests/` | Smoke, UAT and regression suites |

Only a `/healthz` endpoint exists so far, to prove that the build and test scripts work.
