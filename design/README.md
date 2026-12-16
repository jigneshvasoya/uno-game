# Design

The design documents are HTML pages. Open [`index.html`](index.html) in a browser.

| Path | Purpose |
|---|---|
| `index.html` | Home page and list of every document |
| `architecture/` | System-wide design |
| `features/` | One design per feature, and the screens |
| `diagrams/` | Diagrams shared by several documents |
| `decisions/` | Architecture decision records |
| `templates/` | Starting points for designs and decisions |
| `traceability.html` | Requirement to design, code and tests |
| `style.css`, `docs.js` | Shared look and diagram drawing |

Status: `Draft` -> `Approved` -> `Superseded`. Only the project owner approves.

## Writing a page

Copy a file from `templates/`, then add it to `index.html`. Write diagrams in Mermaid inside `<pre class="mermaid">`, with `<`, `>` and `&` escaped. Use relative links, so pages work without a web server.
