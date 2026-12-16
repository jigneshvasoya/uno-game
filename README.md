# uno-game

A multi-player UNO game, built as a web application in Go.

## Layout

| Directory | Holds | Owning agent |
|---|---|---|
| [`requirements/`](requirements/) | Asks and structured feature requirements | `requirements-agent` |
| [`design/`](design/) | Design documents, diagrams, decisions, traceability | `design-agent` |
| [`code/`](code/) | Go source and all tests | `development-agent`, `test-agent` |
| [`knowledge-base/`](knowledge-base/) | External UNO documents and links | `requirements-agent` |
| [`scripts/`](scripts/) | Build, run and test scripts | `build-agent` |
| [`.claude/agents/`](.claude/agents/) | Agent definitions | you |

## Workflow

```mermaid
flowchart LR
  ask[Raw ask] --> R[requirements-agent] --> D[design-agent] --> C[development-agent] --> B[build-agent] --> T[test-agent]
  KB[(knowledge-base)] --> R
  T -. defects .-> C
  T -. gaps .-> R
```

1. Put a raw ask in `requirements/inbox/`.
2. Have each agent do its stage, for example:
   `Use the requirements-agent to process requirements/inbox/my-ask.md`
3. Review and approve the result before starting the next stage.

## Quick start

Needs Go 1.24 or later.

```sh
scripts/test.sh          # every test suite
scripts/run.sh           # http://localhost:8080/healthz
```
