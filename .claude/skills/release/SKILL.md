---
name: release
description: Cuts a GitHub release of the game. Checks that every stage and record is up to date, builds a release candidate, runs every test and security scan on it, writes a description for people who are not technical, and releases that same commit. Use when the user asks for a release or a release candidate.
---

# Cut a release

`release-agent` runs this. A release is a release candidate that passed everything, not a new build. The repository is public, so its releases and tags are too. Cut one only when the user asks.

## 1. Get every stage ready

Do this on `main`, before the candidate, once the work meant for the release has merged. Each stage has an owner and a minimum it must meet:

| Stage | Owner | Ready when |
|---|---|---|
| Requirements | `requirements-agent` | Every requirement is approved, and every criterion can be tested |
| Design | `design-agent` | Designs, decisions and diagrams are approved and match the code |
| API documents | `design-agent` | `design/api.md` lists every route the server registers, and nothing else |
| Code | `development-agent` | Every criterion names its code. `gofmt`, `go vet` and the client's type check are clean. |
| Unit tests | `development-agent` | Every criterion names its tests. Unit tests pass with `-race`, with no store test skipped. |
| Build | `build-agent` | The stack builds from a clean checkout and is healthy |
| Testing | `test-agent` | A **Full** run passes, and every criterion has a result in `design/traceability.md` |
| Static analysis | `static-analysis-agent` | The scans pass and the report is for this code |
| Images | `image-scan-agent` | The scan passes and the report is for these images |
| Threat model | `threat-model-agent` | Covers every route, sign-in method and stored field in this code |
| Risk register | the agent named as source | No open High or Critical finding and none overdue, unless the user accepted it. Fixed ones say so. |
| SOC 2 records | `soc2-agent` | The control matrix and data inventory are for this code, and each gap is in the risk register |
| Guides | the owner of each directory | READMEs and `CLAUDE.md` match how the game is built, run and played |

1. Have each owner check its stage and update its records. Reports name the code they cover: "at commit `hash`" on their `Checked` or `Scanned` line.
2. Merge the updates through pull requests. Finish code and tests first: a later change to code, scripts, workflows or scan settings makes the reports old, and a change to code makes the test results old.
3. Run `scripts/release-check.sh`. It fails on missing approvals, missing or old results, open risks and old reports. A release holds every requirement. If the user wants to postpone one, the check has to learn to skip it first, and to say that it did. It cannot judge content, so read the other stages against the table.
4. Go on only when every row is met. Otherwise tell the user what is missing.

## 2. Build the candidate

1. Confirm that `scripts/version.sh base` prints the version the user asked for. If not, change `VERSION` in a pull request first.
2. Check out the latest `main` with no local changes, and run `scripts/stack.sh candidate`. It builds the next `X.Y.Z-rc.N`, starts it, and tags the commit and the images in this clone.
3. Push only that tag: `git push origin vX.Y.Z-rc.N`. This keeps its number from being used again.

Test on a stack whose database can be thrown away: the UAT suite signs up players that stay in the rankings.

## 3. Test it

Run all of these on the candidate's commit and images, without rebuilding:

| Check | How |
|---|---|
| Records | `scripts/release-check.sh`, before the tests |
| Tests | the **Full** level of `test-agent`, including the store tests (`TEST_DATABASE_URL`) and `go test -race ./...` |
| Upgrade | start the candidate on a copy of the previous release's database. Before the first release, use the database of an earlier build. |
| Security scans | `scripts/security.sh full`, and a passing Security workflow on the commit |

Report the results without editing files: an edit would not be part of the candidate. A check that was skipped or could not run is not a pass. If anything fails, do not release: tell the user what failed, have the owning agent fix it through a pull request, and start again with a new candidate.

## 4. Write the description

Write for someone who plays games and does not write software.

- Start with one or two sentences on what the game is, then group features by what a player or the site's owner can do.
- List a feature only if its requirement is approved, its code is on the candidate's commit, and every one of its criteria has a passing result for this candidate. Check `design/traceability.md` against the test output, and keep the draft in `var/release/`. Leave out planned work.
- Use everyday words. Leave out requirement numbers, tool names and pull requests.
- Say how to get and start the game, and state known limits plainly, such as that only the computer running it can open it.
- End with one line on what was tested, the candidate it came from, and the date.

## 5. Release the same commit

1. Confirm that the tag still points at the tested commit: `git ls-remote origin 'refs/tags/vX.Y.Z-rc.N^{}'`.
2. Create the release on that commit:

   ```sh
   gh api repos/jigneshvasoya/uno-game/releases -f tag_name=vX.Y.Z -f target_commitish=TESTED_COMMIT \
     -f name="UNO X.Y.Z" -F body=@var/release/notes.md
   ```

3. Read it back, and check that `vX.Y.Z` and the candidate's tag point at the same commit.
4. Run `git fetch --tags`. Builds then count towards the next patch version.

**Report:** the release link, the candidate and commit it came from, the result of each check, and any known limits.
