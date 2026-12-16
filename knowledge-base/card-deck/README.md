# Card deck

- **Status:** Accepted by the project owner as the starting reference, 2026-12-15
- **Type:** Our own artwork, not an external source

![Card deck overview](deck-overview.png)

| Path | Purpose |
|---|---|
| `svg/` | One image per distinct card, such as `red-7.svg`, `wild-draw-4.svg` and `back.svg` |
| `deck.json` | Every card's ID, color, value and number of copies |
| `deck-overview.svg`, `.png` | The whole deck on one sheet |
| `generate.py`, `glyphs.json` | Source of the images |

## Design

- The artwork is original. Keep the UNO logo and Mattel's card layouts out of it.
- The stripe on the left shows color and value, so a card can be read in an overlapping hand.
- Each color has its own shape, so color is never the only cue: red diamond, yellow circle, green hexagon, blue square.
- 6 and 9 are underlined.
- Skip hops over a dot; Reverse turns back.
- Cards are 240 x 360 units and scale to any size. Text is outlined, so no font is needed.

## Deck

108 cards, matching [Mattel 42001pr](https://service.mattel.com/instruction_sheets/42001pr.pdf) without its 4 blank cards. That sheet is the baseline, and the counts were checked against it on 2026-12-15. Its blank cards are spares, so the app does not need them.

## Generating cards

Run from the repository root. To create a copy for the app, give an output directory:

```sh
python3 knowledge-base/card-deck/generate.py path/to/output
```

To change the reference itself, edit `generate.py`, then run:

```sh
python3 knowledge-base/card-deck/generate.py
rsvg-convert -w 2000 knowledge-base/card-deck/deck-overview.svg -o knowledge-base/card-deck/deck-overview.png
```

Digits are outlined from Fredoka SemiBold (SIL Open Font License 1.1).
