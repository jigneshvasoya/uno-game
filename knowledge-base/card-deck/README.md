# Card deck

The reference deck: original artwork for every card in four themes, the deck list, and the script that generates them.

- **Status:** Accepted by the project owner as the starting reference, 2026-12-15
- **Type:** Our own artwork, not an external source

![Card deck overview](deck-overview.png)

## Contents

| Path | Purpose |
|---|---|
| [`svg/`](svg/) | One image per distinct card, such as `red-7.svg`, `wild-draw-4.svg` and `back.svg` |
| [`deck.json`](deck.json) | Every card's ID, color, value and number of copies |
| [`deck-overview.svg`](deck-overview.svg), [`.png`](deck-overview.png) | The whole deck on one sheet |
| [`generate.py`](generate.py), [`glyphs.json`](glyphs.json) | Source of the images, for every theme |
| [`themes/<id>/`](themes/) | The other card themes: `svg/`, `deck-overview.svg` and `.png` |
| [`themes/themes-preview.png`](themes/themes-preview.png) | Seven sample cards in each of the four themes |

## Design

- The artwork is original. Keep the UNO logo and Mattel's card layouts out of it.
- The stripe on the left shows color and value, so a card can be read in an overlapping hand.
- Each color has its own shape, so color is never the only cue: red diamond, yellow circle, green hexagon, blue square.
- 6 and 9 are underlined.
- Skip hops over a dot; Reverse turns back.
- Cards are 240 x 360 units and scale to any size. Text is outlined, so no font is needed.

## Deck

108 cards, matching [Mattel 42001pr](https://service.mattel.com/instruction_sheets/42001pr.pdf) without its 4 blank cards. That sheet is the baseline, and the counts were checked against it on 2026-12-15. Its blank cards are spares, so the app does not need them.

## Themes

Added 2026-12-16 at the project owner's request for [REQ-010](../../requirements/features/REQ-010-card-themes.md). The owner accepted all four looks on 2026-12-16. A theme changes only how a card looks. Every theme has the same 55 images (each `deck.json` ID plus `back.svg`), the same `<title>` text as classic for alt text, the same 240 x 360 size and the same 56-unit left stripe with the value at the top and the color's shape at the bottom. All Design rules above apply to every theme.

![Theme preview](themes/themes-preview.png)

| ID | Look | Images |
|---|---|---|
| `classic` | The reference deck above (default). | `svg/` |
| `bold-pop` | Flat saturated color inside a thick white border. Darker tint for the stripe. White figures with a heavy black outline and an offset black shadow. The center panel is the color's own shape in the darker tint, ringed in white and black. Wilds and back are black with the four shapes in color, ringed in white. | `themes/bold-pop/` |
| `retro-comic` | Cream paper with a fine halftone dot pattern, slightly faded print colors with their own halftone, ink-black outlines and offset ink shadows. The back has a cream starburst. | `themes/retro-comic/` |
| `neon-night` | Near-black card; the stripe is a dark tint of the color. Values, symbols and the outline of the color's shape glow in a bright neon color through an SVG blur filter. | `themes/neon-night/` |

The style of `bold-pop` takes only general ideas (flat color, white border, outlined figures) from the owner's [style reference](../notes/card-style-reference-errorstar.md). It has no oval, corner indices or icons from that sheet; Skip and Reverse are this deck's own icons in every theme.

Theme images use SVG patterns (`retro-comic`) and filters (`neon-night`). Their IDs start with the theme's prefix (`rc-`, `nn-`) and are the same in every file that uses them, so images can be inlined together.

## Generating cards

Run from the repository root. To create a copy for the app, give an output directory:

```sh
python3 knowledge-base/card-deck/generate.py path/to/output                    # classic
python3 knowledge-base/card-deck/generate.py --theme neon-night path/to/output # one theme
python3 knowledge-base/card-deck/generate.py --all-themes path/to/output       # every theme
```

The first two create `svg/`, `deck.json` and `deck-overview.svg`. `--all-themes` creates `<id>/svg/` for each theme ID and one shared `deck.json`.

To change the reference itself, edit `generate.py`, then run it without an output directory. That rewrites classic here; `--theme <id>` with no directory rewrites `themes/<id>/` (without a `deck.json`, which is the same for every theme). Then render the overview PNG at 2000 px wide:

```sh
python3 knowledge-base/card-deck/generate.py
python3 knowledge-base/card-deck/generate.py --theme bold-pop
rsvg-convert -w 2000 knowledge-base/card-deck/deck-overview.svg -o knowledge-base/card-deck/deck-overview.png
```

Where `rsvg-convert` is not installed, use a headless browser: the theme PNGs and `themes-preview.png` were rendered with Playwright's Chromium from a script kept outside the repository, which loads the SVG (or an HTML page of `<img>` cards) and takes a screenshot. A browser is also the better check for `neon-night`, because its glow is a filter.

After a change, check that `deck.json` still totals 108, look at each overview PNG, and look at an overlapping hand at about 70 px card width where only the stripes show.

Digits are outlined from Fredoka SemiBold (SIL Open Font License 1.1).
