// Draw the Mermaid diagrams. Without the library, pages still show the diagram text.
if (window.mermaid) {
  mermaid.initialize({ startOnLoad: false, securityLevel: "strict", theme: "neutral" });
  mermaid.run();
}
