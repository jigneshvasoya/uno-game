# Security

Threat models, scan reports and compliance records for the game. Five agents work here or check against it; none of them fixes code.

## Contents

| Path | Holds | Kept by |
|---|---|---|
| [`risk-register.md`](risk-register.md) | Every open finding, with its severity, owner and status. Start here. | The agent that found it |
| [`threat-model/`](threat-model/TM-001-uno-game.md) | Threat model with data-flow and attack-path diagrams | `threat-model-agent` |
| [`static-analysis/`](static-analysis/report.md) | Latest scan of code, packages and git history, and the Go linter settings | `static-analysis-agent` |
| [`image-scans/`](image-scans/report.md) | Latest scan of the Docker images, Dockerfile and Compose stack | `image-scan-agent` |
| [`soc2/`](soc2/README.md) | SOC 2 scope, control matrix and policy drafts | `soc2-agent` |
| [`known-vulnerabilities.txt`](known-vulnerabilities.txt) | Tracked package and image flaws that do not fail the scans until their fix is due | `static-analysis-agent`, `image-scan-agent` |

`review-agent` reads these records when it reviews a change, and writes nothing here.

Reports hold the latest result only; git keeps the older ones. Full scanner output goes to `var/security/`, which git ignores, and is kept for 30 days with each run of the Security workflow.

Pull requests and issues about security carry the [`SECURITY` label](https://github.com/jigneshvasoya/uno-game/issues?q=label%3ASECURITY), next to the label of the area they change.

## Run the scans

Only Docker is needed. Each tool runs from an image pinned by digest.

| Command | Checks | Tools |
|---|---|---|
| `scripts/security.sh secrets` | Secrets in the git history and working files | [gitleaks](https://github.com/gitleaks/gitleaks) |
| `scripts/security.sh code` | Security and quality of the Go, TypeScript, Docker and workflow code | [golangci-lint](https://golangci-lint.run) with [gosec](https://github.com/securego/gosec), [Semgrep](https://github.com/semgrep/semgrep) |
| `scripts/security.sh deps` | Known flaws in Go modules and npm packages | [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), [Trivy](https://github.com/aquasecurity/trivy) |
| `scripts/security.sh image` | The Dockerfiles, and the app, PostgreSQL and proxy images | [hadolint](https://github.com/hadolint/hadolint), Trivy |
| `scripts/security.sh lint` | Shell scripts and workflows | [shellcheck](https://github.com/koalaman/shellcheck), [actionlint](https://github.com/rhysd/actionlint) |
| `scripts/security.sh` | All of the above | |

Exit code 1 means a scan found something, and 2 means a scan could not run. The [Security workflow](../.github/workflows/security.yml) runs the same commands on every pull request, on `main` and every Monday.

## Stop secrets before they are committed

Turn on the gitleaks hook once in each clone:

```sh
git config core.hooksPath .githooks
```

It refuses a commit whose staged changes contain a secret. `git commit --no-verify` skips it, but the workflow still checks the pull request. If a real secret was committed, replace it at its source first: deleting the line does not remove it from history.
