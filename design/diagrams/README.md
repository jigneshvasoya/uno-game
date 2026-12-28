# Diagrams

How to draw and change the project's diagrams.

## Two kinds

Diagrams are drawn in one of two ways, so that GitHub displays them in light and dark mode:

| Kind | Tool | Where it lives |
|---|---|---|
| The system architecture picture | draw.io, saved as `.drawio.svg` | This folder |
| Flows, sequences, states and data | Mermaid, with the style below | Inside the document that uses it |

Keep a Mermaid diagram used by only one document inside that document. Put a diagram that several documents share in this folder.

The threat model in [`security/threat-model/`](../../security/threat-model/TM-001-uno-game.md) uses the same Mermaid style, with dashed boxes for trust boundaries.

## draw.io pictures

| File | Used by |
|---|---|
| [`system-architecture.drawio.svg`](system-architecture.drawio.svg) | [DES-001](../architecture/DES-001-system-architecture.md) |

A `.drawio.svg` file is an ordinary SVG picture that also carries the editable draw.io drawing. To change it:

1. Open the file in [draw.io](https://app.diagrams.net) (File > Open from > Device), the draw.io desktop app, or VS Code with the *Draw.io Integration* extension.
2. Edit it, then save it under the same name and format. The picture and the drawing are saved together.
3. Commit the file. GitHub shows the new picture.

Keep the picture on a white background, so that it reads in dark mode, and use the palette below.

## Mermaid style

Start every Mermaid diagram with this line, so that all diagrams share fonts, colours and lines:

```text
%%{init: {"theme": "base", "themeVariables": {"fontFamily": "Segoe UI, Helvetica, Arial, sans-serif", "fontSize": "14px", "primaryColor": "#EEF2FF", "primaryBorderColor": "#4F46E5", "primaryTextColor": "#1E293B", "secondaryColor": "#F1F5F9", "tertiaryColor": "#F8FAFC", "lineColor": "#64748B", "textColor": "#64748B", "clusterBkg": "#F8FAFC", "clusterBorder": "#94A3B8", "edgeLabelBackground": "#FFFFFF", "noteBkgColor": "#FFF7E6", "noteBorderColor": "#F59E0B", "noteTextColor": "#1E293B", "actorBkg": "#EEF2FF", "actorBorder": "#4F46E5", "actorTextColor": "#1E293B", "actorLineColor": "#94A3B8", "signalColor": "#64748B", "signalTextColor": "#64748B", "sequenceNumberColor": "#FFFFFF"}}}%%
```

Then colour the nodes by what they are, with `classDef` and `class`:

| Role | Fill | Border | Text | Used for |
|---|---|---|---|---|
| Client, players | `#EEF2FF` | `#4F46E5` | `#1E293B` | The browser and React client; the Waiting state |
| Go server | `#E6F8FC` | `#00ADD8` | `#0B4F5C` | The `app` service and Go packages |
| Database | `#EAF0F7` | `#336791` | `#1E3A5F` | PostgreSQL |
| Good path | `#ECFDF5` | `#059669` | `#064E3B` | The knowledge base; the Playing state |
| Waiting, attention | `#FFF7E6` | `#F59E0B` | `#78350F` | Inputs, volumes, notes; the Paused state |
| Done | `#E0F2FE` | `#0284C7` | `#0C4A6E` | The Finished state |
| Failure, ended | `#FEF2F2` | `#DC2626` | `#7F1D1D` | The Abandoned state |
| Proxy | `#F1F5F9` | `#64748B` | `#334155` | The HTTPS proxy |
| Outside the stack | `#FFFFFF` | `#94A3B8`, dashed | `#334155` | Outside services |

For example:

```text
classDef app fill:#E6F8FC,stroke:#00ADD8,stroke-width:1.5px,color:#0B4F5C
class APP app
```

In sequence diagrams, use `autonumber` and shade each phase with `rect rgb(...)` in one of the fills above, so that message labels stay readable in dark mode.
