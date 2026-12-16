# uno-game

A multi-player UNO game, built as a web application in Go.

## Layout

| Directory | Holds | Owning agent |
|---|---|---|
| [`requirements/`](requirements/) | Asks and structured feature requirements | `requirements-agent` |
| [`design/`](design/) | Design documents, diagrams, decisions, traceability | `design-agent` |
| [`code/`](code/) | Go source and all tests | `development-agent`, `test-agent` |
| [`knowledge-base/`](knowledge-base/) | UNO rule sources, notes and the reference card deck | `kb-agent` |
| [`scripts/`](scripts/) | Build, run and test scripts | `build-agent` |
| [`.claude/agents/`](.claude/agents/) | Agent definitions | you |
| [`.claude/skills/`](.claude/skills/) | Skills used by the agents | `kb-agent` for knowledge-base skills, otherwise you |

## Workflow

```mermaid
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
flowchart LR
  ask[/Raw ask/] --> R[requirements-agent] --> D[design-agent] --> C[development-agent] --> B[build-agent] --> T[test-agent]
  K[kb-agent] --> KB[(knowledge-base)]
  KB --> R
  KB --> D
  KB --> C
  T -. defects .-> C
  T -. gaps .-> R

  classDef input fill:#FFF7E6,stroke:#F59E0B,stroke-width:1.5px,color:#78350F
  classDef agent fill:#EEF2FF,stroke:#4F46E5,stroke-width:1.5px,color:#1E293B
  classDef kb fill:#ECFDF5,stroke:#059669,stroke-width:1.5px,color:#064E3B
  class ask input
  class R,D,C,B,T agent
  class K,KB kb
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
