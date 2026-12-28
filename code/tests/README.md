# Tests

| Suite | Location | Question it answers |
|---|---|---|
| Unit | beside the source, `*_test.go` | Does each piece work? |
| Smoke | `smoke/` | Is the running app alive? |
| UAT | `uat/` | Is each acceptance criterion met? |
| Regression | `regression/` | Do fixed defects stay fixed? |
| Full | all of the above | Is it ready to release? |

Run with `scripts/test.sh <suite>`. The smoke suite starts its own server, or checks a deployed one when `BASE_URL` is set.

Security checks are separate: `scripts/security.sh`, described in [`security/`](../../security/README.md).
