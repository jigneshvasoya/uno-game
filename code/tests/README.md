# Tests

Four suites check the game, from single functions to the running app.

## Suites

| Suite | Location | Question it answers |
|---|---|---|
| Unit | Beside the source: `*_test.go`, and the client's tests in [`web/src/`](../web/src/) | Does each piece work? |
| Smoke | [`smoke/`](smoke/) | Is the running app alive? |
| UAT | [`uat/`](uat/README.md) | Is each acceptance criterion met? |
| Regression | [`regression/`](regression/README.md) | Do fixed defects stay fixed? |
| Full | All of the above | Is it ready to release? |

## Run the tests

From the repository root:

```sh
scripts/test.sh          # every suite
scripts/test.sh smoke    # one suite
```

Some tests are skipped unless these variables are set:

| Variable | Needed by |
|---|---|
| `TEST_DATABASE_URL` | The store tests in the unit suite. Use a disposable PostgreSQL database. |
| `BASE_URL`, `UAT_ADMIN_NAME`, `UAT_ADMIN_PASSWORD` | The [UAT suite](uat/README.md) |

The smoke suite starts its own server. When `BASE_URL` is set it checks that deployed server instead, with two more tests.

## Related documents

- [Traceability](../../design/traceability.md), from each acceptance criterion to its tests and latest result
- [Security scans](../../security/README.md#run-the-scans), which run separately with `scripts/security.sh`
