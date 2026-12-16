---
name: uno-card-deck
description: Uses the project's reference card deck, including its artwork and card themes, card IDs, colors, values and counts. Use when designing card UI, modeling the deck in code, generating card images, or testing deck contents.
---

# Card deck

The reference is in `knowledge-base/card-deck/`. Read its `README.md` for the design rules.

| Need | Use |
|---|---|
| Card IDs, colors, values and copies | `deck.json` |
| A card image | `svg/<id>.svg`, such as `svg/red-7.svg` |
| The face-down card | `svg/back.svg` (not listed in `deck.json`) |
| A look at the whole deck | `deck-overview.png` |
| A card in another theme | `themes/<id>/svg/<id>.svg`; theme IDs and looks are in the README's Themes section |
| All themes side by side | `themes/themes-preview.png` |
| Exact color values | `COLORS`, `PAPER` and `INK` in `generate.py` |

## Generating images for the app

Write to the directory named in the approved design:

```sh
python3 knowledge-base/card-deck/generate.py path/to/output
```

This creates `svg/`, `deck.json` and `deck-overview.svg` there. Add `--theme <id>` before the directory for one theme. For every theme at once:

```sh
python3 knowledge-base/card-deck/generate.py --all-themes path/to/output
```

This creates `<id>/svg/` for each theme ID and one shared `deck.json`.

## Rules

- Use the IDs from `deck.json` in designs, code, APIs and tests, so names match the image files.
- `color` is `null` for wild cards. The color a player picks is game state, not part of the card.
- `deck.json` describes cards, not their effects. Use the `uno-rules` skill for effects.
- In an overlapping hand, keep the left stripe of each card visible.
- Give each image alt text, such as "Red 7". It is the same in every theme.
- A theme changes only the look: card IDs, file names and the deck are the same in every theme.
- Never send a player another player's card IDs; show `back.svg` with a count.
- Do not edit the reference or generated images. Ask `kb-agent` for changes to the design.
- Do not add the UNO logo or copy Mattel's card artwork.
