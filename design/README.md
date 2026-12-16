# Design

The design documents are HTML pages. Open [`index.html`](index.html) in a browser, or use the GitHub Pages site once it is turned on.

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

Copy a file from `templates/`, then add it to `index.html`. Write diagrams in Mermaid inside `<pre class="mermaid">`, with `<`, `>` and `&` escaped. Use relative links, so pages work on disk and on the site.

## GitHub Pages

`.github/workflows/pages.yml` publishes this directory and the card deck when they change on `main`. It does nothing until Pages is turned on under **Settings > Pages > Source: GitHub Actions**.

**The site is public, even while the repository is private.** Pages on a private repository also needs a paid GitHub plan.
