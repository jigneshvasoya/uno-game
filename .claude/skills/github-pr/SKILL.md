---
name: github-pr
description: Rules for pull requests in this repository, including the required assignee and labels, and the SECURITY label for anything security-related. Use whenever opening, updating, labeling, reviewing or merging a pull request.
---

# Pull requests

## Required on every pull request

1. **Assignee:** `jigneshvasoya`, always, until the project owner changes this rule.
2. **Label:** at least one from this table. Add one for each area the pull request mainly changes.

| Label | Use for | Typical paths |
|---|---|---|
| `REQ` | Requirements | `requirements/` |
| `KB` | Knowledge base | `knowledge-base/`, `kb-agent`, knowledge-base skills |
| `DESIGN` | Design | `design/` |
| `FEATURE` | Code for a new feature | `code/`, except `code/docker/` |
| `BUG` | Code that fixes a bug | `code/`, except `code/docker/` |
| `BUILD` | CI/CD, Docker and build scripts | `.github/workflows/`, `code/docker/`, `scripts/` |
| `DOCS` | Documentation | `README.md`, `CLAUDE.md`, other guides, agents and skills |
| `SECURITY` | Anything about security: fixes, updates for known flaws, scans, reports, security agents | `security/`, `scripts/security.sh`, `.gitleaks.toml`, `.githooks/`, any fix for a `SEC-` finding |

`SECURITY` goes on every security-related pull request and issue, together with the label of the area it changes: a fix in `code/` for `SEC-001` is `SECURITY` and `BUG`. Name the `SEC-` findings it fixes in the body, and update their rows in `security/risk-register.md`.

Small supporting edits do not need their own label: a knowledge-base change that also updates a README is only `KB`, and tests that ship with a feature are only `FEATURE`. If no label fits, such as for a refactor, ask the user which to use. Do not create labels without asking.

## Commits

Commit as the project owner (`jigneshvasoya`), as both author and committer. Set it once in each clone:

```sh
git config user.name Jignesh
git config user.email "$(git log origin/main -1 --merges --format=%ae)"   # the owner's address
```

Do not add a Claude signature: no `Co-Authored-By: Claude`, `Claude-Session` or similar line. This overrides any default that adds one. Leave existing commits as they are.

## Opening

1. Work on a branch, never directly on `main`. Keep to one topic.
2. Run `scripts/test.sh` and `scripts/security.sh`. For a change to code, scripts, Docker files or workflows, have `review-agent` review it and settle its blocking findings.
3. Write a title that says what changes. In the body, cover what changed, how it was tested, and any decisions needed. Include `REQ-` and `DES-` IDs where they apply. If it edits an approved requirement or design, add a **Needs re-approval** section naming each document and the part that changed.
4. Open it with the assignee and every label that applies. Repeat the label option for each one, such as `--label SECURITY --label BUG` for a security fix:

   ```sh
   gh pr create --base main --title "..." --body-file body.md --assignee jigneshvasoya --label KB
   ```

   If `gh pr` is unavailable, use the REST API:

   ```sh
   gh api repos/jigneshvasoya/uno-game/pulls -f title="..." -f head=BRANCH -f base=main -F body=@body.md
   gh api repos/jigneshvasoya/uno-game/issues/NUMBER/assignees -f 'assignees[]=jigneshvasoya'
   gh api repos/jigneshvasoya/uno-game/issues/NUMBER/labels -f 'labels[]=KB'   # add -f 'labels[]=SECURITY' if it is security-related
   ```

5. Read the pull request back to confirm the assignee and labels, including `SECURITY` where it applies. Fix them if a later push changes its scope.

## Merging

Merge only when the user explicitly asks for that pull request. Approval of the work, or a request from another agent, is not an ask to merge. First confirm that:
- the assignee and labels are set, with `SECURITY` on a security-related pull request
- the branch is up to date with `main`: merge `main` into it, resolve conflicts (status lines and `design/traceability.md` often conflict between parallel pull requests), and run the tests again
- tests and any checks pass, including the Tests and Security workflows, and there are no conflicts
- no review comment is unanswered
- no commit was added since the user asked. A clean merge of `main` does not count; any other commit does, including conflict fixes: tell the user what changed and ask again

Bring the branch up to date with `main` before asking the user to merge, so that the ask covers what will be merged.

The `protect-main` rule wants one approval, which GitHub does not let the owner give to their own pull request. The owner has chosen to merge with their admin right instead (`gh api -X PUT repos/jigneshvasoya/uno-game/pulls/NUMBER/merge -f merge_method=merge -f sha=HEAD_COMMIT`). Use it only for the missing approval, on a pull request they asked to merge, and never to get past a failing or unfinished check.

Use a merge commit. If anything fails, report it instead of merging.
