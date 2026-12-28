# Security

Threat models, scan reports and compliance records for the game. Five agents work here or check against it; none of them fixes code.

## Contents

| Path | Holds | Kept by |
|---|---|---|
| [`risk-register.md`](risk-register.md) | Every open finding, with its severity, owner and status. Start here. | The agent that found it |
| [`threat-model/`](threat-model/TM-001-uno-game.md) | Threat model with data-flow and attack-path diagrams | `threat-model-agent` |
| [`static-analysis/`](static-analysis/report.md) | Latest scan of code, packages and git history, and the Go linter settings | `static-analysis-agent` |
| [`image-scans/`](image-scans/report.md) | Latest scan of the Docker images, Dockerfile and Compose stack | `image-scan-agent` |
| [`owasp/`](owasp/report.md) | Latest scan for the OWASP Top 10, and the [findings already looked at](owasp/known-findings.txt) | `static-analysis-agent` |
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
| `scripts/security.sh owasp` | The [OWASP Top 10:2025](https://owasp.org/projects/top-ten) and API Security Top 10, on the running stack; see below | Our own checks in [`owasp.py`](../scripts/owasp.py), [OWASP ZAP](https://www.zaproxy.org), Semgrep, Trivy |
| `scripts/security.sh` | All of the above | |

Exit code 1 means a scan found something, and 2 means a scan could not run. The [Security workflow](../.github/workflows/security.yml) runs the same commands on every pull request, on `main` and every Monday.

## Scan for the OWASP Top 10

The scan attacks the running stack: it signs up players, guesses passwords and sends harmful input to the routes in the [API list](../design/api.md). ZAP leaves out five of them, which the report names. **Never run it on the game people play on**, so not in the clone on the owner's computer: `scripts/stack.sh` there rebuilds the real game. Use another computer or a cloud session. The scan starts only when you confirm that the stack's data can be thrown away, and stops if it finds players that no test made. It takes about two minutes and needs Python 3.

Set `SIGN_UPS_PER_HOUR=60` in the stack's `.env`. The scan needs a few sign-ups first, and then checks that they are stopped. Give it the admin's password, because `scripts/stack.sh` leaves only a hash of it in `.env`.

```sh
scripts/stack.sh rebuild
export UAT_ADMIN_NAME=Admin UAT_ADMIN_PASSWORD=...
OWASP_THROWAWAY=yes scripts/security.sh owasp
```

Open `var/security/owasp/index.html` for the report. It has a result for each category, every check, and every finding with its place in the risk register. Each run of the Security workflow makes one too: open the run and download `security-owasp`. Each release has the report of its own commit attached.

- The scan fails on every Critical or High finding, and on any finding nobody has looked at. Fix it, or add it to the risk register and to [`known-findings.txt`](owasp/known-findings.txt). A known finding fails again when its fix is overdue.
- When you run it again within 15 minutes, restart the app first (`docker compose -f code/docker/compose.yaml restart app`). The wrong passwords of the first run block sign-in from your address, and its sign-ups count towards the limit.

## Stop secrets before they are committed

Turn on the gitleaks hook once in each clone:

```sh
git config core.hooksPath .githooks
```

It refuses a commit whose staged changes contain a secret. `git commit --no-verify` skips it, but the workflow still checks the pull request. If a real secret was committed, replace it at its source first: deleting the line does not remove it from history.
