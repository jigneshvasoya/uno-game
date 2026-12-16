---
name: uno-rules
description: Looks up UNO game rules in the project knowledge base, with citations. Use when requirements, design, code or tests depend on how UNO is played, such as card effects, turn order, drawing, challenges, calling UNO, scoring or two-player play.
---

# UNO rules lookup

Answer from the project's files, never from memory.

1. **Approved requirements first.** Search `requirements/features/` for the rule. An approved requirement is final for design, code and tests.
2. **Then the knowledge base.** If no approved requirement covers the rule, open `knowledge-base/links.md` to see which source is the baseline, then read its file in `knowledge-base/notes/`.
3. **Check for conflicts.** Read the sections on differences and on what is still to settle.

## Using the answer

- Cite the requirement ID, or the note file and its section.
- The knowledge base informs requirements; it does not replace them. If design or code needs a rule that no approved requirement covers, report the gap for `requirements-agent`.
- If no baseline is chosen, or sources disagree, give each version with its source and ask the user to decide.
- If nothing covers the rule, say so and ask for `kb-agent` to add a source.
