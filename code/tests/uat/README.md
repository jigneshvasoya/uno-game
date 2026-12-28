# User acceptance tests

Tests of the [acceptance criteria](../../../requirements/README.md) through the HTTP API, with each criterion's ID (such as `REQ-001-AC1`) in a comment.

## Run the tests

Run `scripts/test.sh uat`. The tests run against the server at `BASE_URL`, and sign up new players that an admin accepts. Without all three variables below they are skipped.

| Variable | Value |
|---|---|
| `BASE_URL` | Such as `http://localhost:8080` |
| `ADMIN_NAME` | A player [made an admin](../../README.md#admins) with `uno-server admin set` |
| `ADMIN_PASSWORD` | Their password |

**Use a throwaway stack, never the game people play on.** The tests leave accounts behind, end games and switch features off and on.

The suite sends 8 wrong passwords. A third run within 15 minutes meets the limit of 20 per address: restart the app to clear it.
