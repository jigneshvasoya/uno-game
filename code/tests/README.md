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

The smoke suite starts its own server for its first two tests. With `BASE_URL` it checks that running server instead, and the other tests run too. It changes nothing there.

## Name a test

A name says what must be true, so that someone who does not read the code knows what broke. The report shows it as a sentence.

| Kind | Name | In the report |
|---|---|---|
| Go test | `TestPlayersCannotMoveOutOfTurn` | Players cannot move out of turn |
| Case of a Go test | `t.Run("a Wild without a color", ...)` | Impossible moves are refused: a Wild without a color |
| Step of a UAT scenario | `s.step("the next game can be joined (REQ-001-AC9)", ...)` | The next game can be joined (REQ-001-AC9) |
| Client test | `it("a drawn card can be played or kept", ...)` | A drawn card can be played or kept |

- Name the rule, not the function or the event being tested: not `TestWild` or `TestHandler`.
- Write `Draw2` and `WildDraw4` for the cards. Leave out possessives, which lose their apostrophe in a Go name.
- Keep criterion IDs in a comment above the test, or at the end of the name of a UAT step.
- Renaming a test also changes its name in [traceability](../../design/traceability.md).

## Reports

```sh
TEST_REPORTS=var/test-reports scripts/test.sh
scripts/test-report.py var/test-reports    # makes index.html
```

A test made of named cases counts as its cases, not as one more test.

The [Tests workflow](../../.github/workflows/tests.yml) does this for every pull request and every commit on `main`, on a throwaway stack with nothing skipped. Open a run and download `test-reports` at the bottom of its page. Each release has the report of its own commit attached.

## Related documents

- [Traceability](../../design/traceability.md), from each acceptance criterion to its tests and latest result
- [Security scans](../../security/README.md#run-the-scans), which run separately with `scripts/security.sh`
