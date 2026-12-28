# User acceptance tests

Tests of the [acceptance criteria](../../../requirements/README.md) through the HTTP API. Each test is a scenario of named steps, and each step names its criterion, such as `REQ-001-AC1`.

## Run the tests

Run `scripts/test.sh uat`. The tests run against the server at `BASE_URL`, and sign up new players that an admin accepts. Without all three variables below they are skipped.

| Variable | Value |
|---|---|
| `BASE_URL` | Such as `http://localhost:8080` |
| `UAT_ADMIN_NAME` | The [admin](../../README.md#admins), such as `Admin` |
| `UAT_ADMIN_PASSWORD` | Their password |

Start the stack with `SAMPLE_USERS=true`, or the test of the sample users is skipped. Set `SIGN_UPS_PER_HOUR=1000` in its `.env` too: the tests sign up more players from one address than the usual 10 an hour.

`scripts/stack.sh` takes the admin password out of `.env`, so note it before the first start.

**Use a throwaway stack, never the game people play on.** The tests leave accounts and finished games behind, end games and switch features off and on.

The suite sends 9 wrong passwords. A third run within 15 minutes meets the limit of 20 per address: restart the app to clear it.
