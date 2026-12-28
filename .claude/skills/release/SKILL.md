---
name: release
description: Cuts a GitHub release of the game. Checks that every stage and record is up to date, builds a release candidate, runs every test and security scan on it, writes a description for people who are not technical, and releases that same commit. Use when the user asks for a release or a release candidate.
---

# Cut a release

`release-agent` runs this. A release is a release candidate that passed everything, not a new build. The repository is public, so its releases and tags are too. Cut one only when the user asks.

## Where each step runs

| Step | Where |
|---|---|
| Build and test the candidate | A stack whose database can be thrown away, such as one in a cloud session. Never the owner's game on `jignesh-pc`. |
| Push the candidate's tag, publish the release, back up the game's database, and update the owner's game to the release | `jignesh-pc`, in the clone at `~/workspace/uno-game`, with the owner's GitHub sign-in |

Cloud sessions cannot push tags or create releases: both calls answer 403. Do not try them there, and do not look for a way around it. From a cloud session, run the commands marked **On `jignesh-pc`** through a Remote Control session in that clone. If you cannot start one, give the user the commands.

On `jignesh-pc`:

- Run only the commands of these steps. Until step 7 they change no branch or tracked file of the clone, and do not rebuild, stop or change the running game. Only the backup and the counts in step 7 read its database.
- First check that GitHub is signed in and may write: `gh api repos/jigneshvasoya/uno-game --jq .permissions.push` prints `true`. If not, stop and ask the user to run `gh auth login` there. Do not look for other credentials.
- If a command fails, stop and report its error.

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
| Static analysis and OWASP | `static-analysis-agent` | The scans pass, with no Critical or High OWASP finding, and both reports are for this code |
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
3. **On `jignesh-pc`**, tag the same commit and push only that tag. This keeps its number from being used again.

   ```sh
   git fetch --tags origin main
   git tag -a vX.Y.Z-rc.N CANDIDATE_COMMIT -m "Release candidate X.Y.Z-rc.N"
   git push origin vX.Y.Z-rc.N
   ```

The stack must have a database that can be thrown away: the UAT suite signs up players that stay in the rankings.

## 3. Test it

Run all of these on the candidate's commit and images, without rebuilding:

| Check | How |
|---|---|
| Records | `scripts/release-check.sh`, before the tests |
| Tests | the **Full** level of `test-agent`, including the store tests (`TEST_DATABASE_URL`) and `go test -race ./...` |
| Test report | a passing Tests workflow, started by the push to `main`, on the commit. Its `test-reports` file goes on the release. |
| Upgrade | start the candidate on a copy of the previous release's database. Before the first release, use the database of an earlier build. |
| Security scans | `OWASP_THROWAWAY=yes scripts/security.sh full`, with the stack's admin in `UAT_ADMIN_NAME` and `UAT_ADMIN_PASSWORD`, and a passing Security workflow on the commit. Its `security-owasp` file goes on the release. |

Report the results without editing files: an edit would not be part of the candidate. A check that was skipped or could not run is not a pass. If anything fails, do not release: tell the user what failed, have the owning agent fix it through a pull request, and start again with a new candidate.

## 4. Write the description

Write for someone who plays games and does not write software.

- Start with one or two sentences on what the game is, then group features by what a player or the site's owner can do.
- List a feature only if its requirement is approved, its code is on the candidate's commit, and every one of its criteria has a passing result for this candidate. Check `design/traceability.md` against the test output, and keep the draft in `var/release/`. Leave out planned work.
- Use everyday words. Leave out requirement numbers, tool names and pull requests.
- Say how to get and start the game, and state known limits plainly, such as that only the computer running it can open it.
- End with one line on what was tested, the candidate it came from, and the date.

## 5. Publish the same commit

**On `jignesh-pc`**, once every check has passed. Being asked for the release covers publishing it from there.

1. Confirm that the tag points at the tested commit, and that the version is not released yet: the first command prints the tested commit, and the second prints nothing.

   ```sh
   git ls-remote origin 'refs/tags/vX.Y.Z-rc.N^{}'
   git ls-remote origin refs/tags/vX.Y.Z
   ```

2. Copy the description to a temporary file outside the clone. Compare its `sha256sum` with that of `var/release/notes.md` where you wrote it, and go on only when they are the same.
3. Download the test report of the tested commit into a temporary directory outside the clone:

   ```sh
   repo=repos/jigneshvasoya/uno-game
   run="$(gh api "$repo/actions/workflows/tests.yml/runs?head_sha=TESTED_COMMIT&event=push&status=success" --jq '.workflow_runs[0].id')"
   gh api "$repo/actions/runs/$run/artifacts" --jq '[.artifacts[] | select(.name == "test-reports")] | max_by(.created_at) | "\(.id) \(.digest)"'
   gh api "$repo/actions/artifacts/ID/zip" > TEMP_DIR/uno-X.Y.Z-test-report.zip   # ID is the first word printed above
   sha256sum TEMP_DIR/uno-X.Y.Z-test-report.zip
   python3 -c 'import sys, zipfile; print(zipfile.ZipFile(sys.argv[1]).read("summary.md").decode())' TEMP_DIR/uno-X.Y.Z-test-report.zip
   ```

   Go on only when the checksum is the printed digest, and the summary names the tested commit and says that every test passed.

   Then do the same for the OWASP report: the `security-owasp` artifact of `security.yml`, saved as `uno-X.Y.Z-owasp-report.zip`. Its `summary.md` must name the tested commit and start with "No Critical, High or new OWASP finding".

4. Create the release on the tested commit, with both reports attached, then delete the temporary files. `gh` publishes it only after the files are uploaded.

   ```sh
   gh release create vX.Y.Z TEMP_DIR/uno-X.Y.Z-test-report.zip TEMP_DIR/uno-X.Y.Z-owasp-report.zip --repo jigneshvasoya/uno-game \
     --target TESTED_COMMIT --title "UNO X.Y.Z" --notes-file NOTES_FILE
   ```

5. Read the release back. Check that `vX.Y.Z` and the candidate's tag point at the same commit, and that both reports are attached.
6. Run `git fetch --tags` in that clone and in the one that built the candidate. Builds then count towards the next patch version.

## 6. Back up the game's database

**On `jignesh-pc`**, once the release is published. The game's `backup` service also makes a copy each day, in the same folder. A candidate, a rebuild or an ordinary update makes none. Only the newest three are kept, daily and release copies together.

1. Save the running game's database in `var/backups/`, which git ignores. The file gets its final name only after `pg_restore` can read it:

   ```sh
   (
     set -eu; umask 077; mkdir -p var/backups
     f="var/backups/uno-vX.Y.Z-$(date -u +%Y%m%dT%H%M%SZ).dump"
     db() { docker compose -f code/docker/compose.yaml exec -T db sh -c "$1"; }
     db 'pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$f.part"
     db 'pg_restore --list' < "$f.part" | grep 'TABLE DATA public players'
     mv "$f.part" "$f"; ls -l "$f"
   )
   ```

2. Only when that printed the new file, list the backups beyond the newest three:

   ```sh
   ls -1t var/backups/uno-daily-*.dump var/backups/uno-v*.dump 2>/dev/null | tail -n +4
   ```

   Delete each listed file by its exact name, never with a wildcard. Leave everything else in the folder alone.

If the backup fails, delete only the unfinished `.part` file. The release stands: report the error to the user, and do not go on to step 7 until there is a good backup.

## 7. Update the owner's game

**On `jignesh-pc`**, once the backup is made. Every final release ends with the owner's game running it. Being asked for the release covers this too. A release candidate never goes there.

1. Check that the clone is on `main` without changed files, that `var/stack/dns-workaround.yaml` exists, and that nobody is playing:

   ```sh
   git status -sb
   ls -l var/stack/dns-workaround.yaml
   curl -sN -m 3 http://localhost:8080/api/events | grep -o '"state":"[a-z]*"'
   ```

   `playing` means that a game is going on. The update would pause it, so ask the user first. A `paused` or `waiting` game is kept.

2. Count what is stored:

   ```sh
   docker compose -f code/docker/compose.yaml exec -T db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atc "select (select count(*) from players), (select count(*) from games), (select count(*) from results), (select count(*) from current_game)"'
   ```

3. Move the clone to the release and rebuild:

   ```sh
   git fetch --tags origin main && git merge --ff-only vX.Y.Z
   git rev-parse HEAD    # prints the released commit
   COMPOSE_FILE=code/docker/compose.yaml:var/stack/dns-workaround.yaml scripts/stack.sh rebuild
   ```

   The script adds a missing `APP_DB_PASSWORD` to `code/docker/.env` by itself. It must say `built version: X.Y.Z`. A number with `-dev` means that the clone is not exactly the release.

4. Check it: `scripts/stack.sh status` shows four healthy containers and the new version, the counts are the same as before, and the smoke suite passes. Never run the UAT suite here.

   ```sh
   docker run --rm --network host -e BASE_URL=http://localhost:8080 -v "$PWD/code:/src:ro" \
     -v go-mod-cache:/go/pkg/mod -w /src golang:1.27-alpine go test -count=1 ./tests/smoke/...
   ```

If a step fails, stop and report it. When the build fails, the old version keeps running. Never reset the clone, delete the database volume or restore a backup without asking the user. The release stands, but it is not finished until the owner's game runs it or the user decides otherwise.

**Report:** the release link, the candidate and commit it came from, the attached reports, the result of each check, the backup made and the ones deleted, the version the owner's game ran before and runs now, and any known limits.
