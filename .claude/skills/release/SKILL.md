---
name: release
description: Cuts a GitHub release of the game. Builds a release candidate, runs every test and security scan on it, writes a description for people who are not technical, and releases that same commit. Use when the user asks for a release or a release candidate.
---

# Cut a release

A release is a release candidate that passed everything, not a new build. The repository is public, so its releases and tags are too. Cut one only when the user asks.

## 1. Build the candidate

1. Confirm that the work meant for the release has merged, and that `scripts/version.sh base` prints the version the user asked for. If not, change `VERSION` in a pull request first.
2. Check out the latest `main` with no local changes, and run `scripts/stack.sh candidate`. It builds the next `X.Y.Z-rc.N`, starts it, and tags the commit and the images in this clone.
3. Push only that tag: `git push origin vX.Y.Z-rc.N`. This keeps its number from being used again.

Test on a stack whose database can be thrown away: the UAT suite signs up players that stay in the rankings.

## 2. Test it

Run all of these on the candidate's commit and images, without rebuilding:

| Check | How |
|---|---|
| Tests | the **Full** level of `test-agent`, including the store tests (`TEST_DATABASE_URL`), `go test -race ./...`, and an upgrade from the previous release's database |
| Security scans | `scripts/security.sh full`, and a passing Security workflow on the commit |
| Open risks | no open Critical or High finding in `security/risk-register.md`, unless the user accepted it |

A check that was skipped or could not run is not a pass. If anything fails, do not release: tell the user what failed, have the owning agent fix it through a pull request, and start again with a new candidate.

## 3. Write the description

Write for someone who plays games and does not write software.

- Start with one or two sentences on what the game is, then group features by what a player or the site's owner can do.
- List a feature only if its requirement is approved, its code is on the candidate's commit, and every one of its criteria has a passing result for this candidate. Check `design/traceability.md` against the test output. Leave out planned work.
- Use everyday words. Leave out requirement numbers, tool names and pull requests.
- Say how to get and start the game, and state known limits plainly, such as that only the computer running it can open it.
- End with one line on what was tested, the candidate it came from, and the date.

## 4. Release the same commit

1. Confirm that the tag still points at the tested commit: `git ls-remote origin 'refs/tags/vX.Y.Z-rc.N^{}'`.
2. Create the release on that commit:

   ```sh
   gh api repos/jigneshvasoya/uno-game/releases -f tag_name=vX.Y.Z -f target_commitish=TESTED_COMMIT \
     -f name="UNO X.Y.Z" -F body=@notes.md
   ```

3. Read it back, and check that `vX.Y.Z` and the candidate's tag point at the same commit.
4. Run `git fetch --tags`. Builds then count towards the next patch version.

**Report:** the release link, the candidate and commit it came from, the result of each check, and any known limits.
