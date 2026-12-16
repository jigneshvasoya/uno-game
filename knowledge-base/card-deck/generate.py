#!/usr/bin/env python3
"""Generate the card deck: svg/*.svg, deck.json and deck-overview.svg.

Run: python3 knowledge-base/card-deck/generate.py [--theme ID] [output-directory]
     python3 knowledge-base/card-deck/generate.py --all-themes output-directory
Without an output directory, the reference files are regenerated: classic here,
other themes in themes/<id>/. --all-themes writes <dir>/<id>/svg/ for every
theme and one <dir>/deck.json. Uses the standard library only.
"""
import json
import math
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
FONT = json.loads((HERE / "glyphs.json").read_text())

W, H, STRIPE = 240, 360, 56
CX, CY = (STRIPE + W) / 2, H / 2
PAPER, INK = "#FBF6EA", "#23243A"

# color: (fill, text on fill). Each color also has its own shape.
COLORS = {
    "red": ("#D2303C", PAPER),
    "yellow": ("#F4B81C", INK),
    "green": ("#1E8449", PAPER),
    "blue": ("#2460C0", PAPER),
}


def shape(color, x, y, r, fill=None):
    """Draw a color's shape: diamond, circle, hexagon or square."""
    fill = fill or COLORS[color][0]
    if color == "yellow":
        return f'<circle cx="{x:g}" cy="{y:g}" r="{r * .9:g}" fill="{fill}"/>'
    if color == "blue":
        s = r * .8
        return (f'<rect x="{x - s:g}" y="{y - s:g}" width="{2 * s:g}" height="{2 * s:g}" '
                f'rx="{r * .16:g}" fill="{fill}"/>')
    n, size = (4, r * .94) if color == "red" else (6, r * .9)
    pts = " ".join(
        f"{x + size * math.sin(2 * math.pi * i / n):.1f},{y - size * math.cos(2 * math.pi * i / n):.1f}"
        for i in range(n))
    return (f'<polygon points="{pts}" fill="{fill}" stroke="{fill}" '
            f'stroke-width="{r * .12:g}" stroke-linejoin="round"/>')


def text(value, x, y, height, fill):
    """Draw outlined characters centered on x, y, so no font is needed."""
    k = height / FONT["capHeight"]
    glyphs = [FONT["glyphs"][c] for c in value]
    pen = x - sum(g["advance"] for g in glyphs) * k / 2
    out = []
    for g in glyphs:
        out.append(f'<path transform="translate({pen:.2f} {y + height / 2:.2f}) '
                   f'scale({k:.4f} {-k:.4f})" d="{g["path"]}" fill="{fill}"/>')
        pen += g["advance"] * k
    return "".join(out)


def icon(name, x, y, k, color):
    """Draw the Skip (hop over) or Reverse (turn back) icon."""
    if name == "skip":
        body = ('<path d="M-36 20C-34-38 26-40 33 8"/><path d="M16-4L34 14L46-9"/>'
                f'<circle cx="-1" cy="20" r="6" fill="{color}"/>')
    else:
        body = '<path d="M-24-24H12A24 24 0 0 1 12 24H-32"/><path d="M-14 6L-34 24L-14 42"/>'
    return (f'<g transform="translate({x:g} {y:g}) scale({k:g})" fill="none" stroke="{color}" '
            f'stroke-width="12" stroke-linecap="round" stroke-linejoin="round">{body}</g>')


def mark(value, x, y, height, color):
    if value in ("skip", "reverse"):
        return icon(value, x, y, height / 84, color)
    label = {"draw-2": "+2", "draw-4": "+4"}.get(value, value)
    out = text(label, x, y, height, color)
    if label in ("6", "9"):  # underline so they cannot be confused
        w = height * .5
        out += (f'<rect x="{x - w / 2:g}" y="{y + height * .62:g}" width="{w:g}" '
                f'height="{height * .1:g}" rx="{height * .05:g}" fill="{color}"/>')
    return out


def frame(title, stripe, body):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>{title}</title>'
            f'<rect width="{W}" height="{H}" rx="20" fill="{PAPER}"/>'
            f'<path d="M20 0H{STRIPE}V{H}H20A20 20 0 0 1 0 {H - 20}V20A20 20 0 0 1 20 0Z" fill="{stripe}"/>'
            f'{body}'
            f'<rect x="1" y="1" width="{W - 2}" height="{H - 2}" rx="19" fill="none" '
            f'stroke="{INK}" stroke-opacity=".25" stroke-width="2"/></svg>\n')


def color_card(color, value):
    fill, on = COLORS[color]
    small = 22 if value.startswith("draw") else 30
    body = (mark(value, STRIPE / 2, 36, small, on)
            + shape(color, STRIPE / 2, H - 34, 15, on)
            + shape(color, CX, CY, 84)
            + mark(value, CX, CY, 56 if value.startswith("draw") else 68, on))
    return frame(f"{color.title()} {value.replace('-', ' ')}", fill, body)


def wild_card(draw):
    body = "".join(shape(c, STRIPE / 2, H - 118 + 28 * i, 11) for i, c in enumerate(COLORS))
    dy = 84 if draw else 39
    for i, c in enumerate(COLORS):
        body += shape(c, CX + (39 if i % 2 else -39), CY + (dy if i > 1 else -dy), 38)
    if draw:
        body += text("+4", STRIPE / 2, 36, 22, PAPER) + text("+4", CX, CY, 62, INK)
    else:
        body += "".join(shape(c, STRIPE / 2 + (8 if i % 2 else -8), 36 + (8 if i > 1 else -8), 8)
                        for i, c in enumerate(COLORS))
    return frame("Wild draw 4" if draw else "Wild", INK, body)


def back():
    names = list(COLORS)
    cells = "".join(
        shape(names[(col + 2 * row) % 4], 39 + 54 * col, 45 + 54 * row, 19)
        for row in range(6) for col in range(4))
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>Card back</title><rect width="{W}" height="{H}" rx="20" fill="{PAPER}"/>'
            f'<rect x="9" y="9" width="{W - 18}" height="{H - 18}" rx="13" fill="{INK}"/>{cells}'
            f'<rect x="1" y="1" width="{W - 2}" height="{H - 2}" rx="19" fill="none" '
            f'stroke="{INK}" stroke-opacity=".25" stroke-width="2"/></svg>\n')




# ---------------------------------------------------------------------------
# Themes. Each theme draws the same cards with the same left stripe, shapes,
# underlined 6 and 9, titles and 240 x 360 size; only the look changes.

def paths(value, x, y, height, attrs):
    """Like text(), but with any SVG attributes on each outlined glyph."""
    k = height / FONT["capHeight"]
    glyphs = [FONT["glyphs"][c] for c in value]
    pen = x - sum(g["advance"] for g in glyphs) * k / 2
    out = []
    for g in glyphs:
        out.append(f'<path transform="translate({pen:.2f} {y + height / 2:.2f}) '
                   f'scale({k:.4f} {-k:.4f})" d="{g["path"]}" {attrs}/>')
        pen += g["advance"] * k
    return "".join(out)


def styled_mark(value, x, y, height, fill, line=None, width=0, shadow=0, extra=""):
    """A value or icon in `fill`, with an optional outline and offset shadow."""
    passes = []
    if line and shadow:
        passes.append((line, width, shadow))
    if line and width:
        passes.append((line, width, 0))
    passes.append((fill, 0, 0))
    out = []
    for color, w, d in passes:
        px, py = x + d, y + d
        if value in ("skip", "reverse"):
            k = height / 84
            g = icon(value, px, py, k, color)
            if w:
                g = g.replace('stroke-width="12"', f'stroke-width="{12 + 2 * w / k:g}"')
            out.append(g)
            continue
        label = {"draw-2": "+2", "draw-4": "+4"}.get(value, value)
        k = height / FONT["capHeight"]
        stroke = (f'stroke="{color}" stroke-width="{2 * w / k:.1f}" stroke-linejoin="round"'
                  if w else "")
        out.append(paths(label, px, py, height, f'fill="{color}" {stroke}'))
        if label in ("6", "9"):
            uw = height * .5
            out.append(f'<rect x="{px - uw / 2:g}" y="{py + height * .62:g}" width="{uw:g}" '
                       f'height="{height * .1:g}" rx="{height * .05:g}" fill="{color}"'
                       + (f' stroke="{color}" stroke-width="{2 * w:g}" stroke-linejoin="round"'
                          if w else "") + '/>')
    body = "".join(out)
    return f'<g{extra}>{body}</g>' if extra else body


def styled_shape(color, x, y, r, fill, line=None, width=0, shadow=0, stroke_only=0):
    """A color's shape with optional outline and shadow. `stroke_only` draws
    just its outline with that width (fill is then the stroke color)."""
    def one(px, py, f, w, outline_only=False):
        paint = (f'fill="none" stroke="{f}" stroke-width="{w:g}" stroke-linejoin="round"'
                 if outline_only else
                 f'fill="{f}"' + (f' stroke="{f}" stroke-width="{w:g}" stroke-linejoin="round"' if w else ""))
        if color == "yellow":
            return f'<circle cx="{px:g}" cy="{py:g}" r="{r * .9:g}" {paint}/>'
        if color == "blue":
            s = r * .8
            return (f'<rect x="{px - s:g}" y="{py - s:g}" width="{2 * s:g}" height="{2 * s:g}" '
                    f'rx="{r * .16:g}" {paint}/>')
        n, size = (4, r * .94) if color == "red" else (6, r * .9)
        pts = " ".join(
            f"{px + size * math.sin(2 * math.pi * i / n):.1f},{py - size * math.cos(2 * math.pi * i / n):.1f}"
            for i in range(n))
        return f'<polygon points="{pts}" {paint}/>'
    corner = r * .12 if color in ("red", "green") else 0
    if stroke_only:
        return one(x, y, fill, stroke_only, True)
    out = []
    if line and shadow:
        out.append(one(x + shadow, y + shadow, line, corner + 2 * width))
    if line and width:
        out.append(one(x, y, line, corner + 2 * width))
    out.append(one(x, y, fill, corner))
    return "".join(out)


# Center panel size per shape for outlined themes: a diamond reaches further
# sideways than the others, so it is drawn a little smaller to clear the edge.
PANEL = {"red": 78, "yellow": 84, "green": 82, "blue": 84}


def card_title(color, value):
    return f"{color.title()} {value.replace('-', ' ')}"


def stripe_path():
    """The left stripe, rounded on the card's outer corners."""
    return f"M20 0H{STRIPE}V{H}H20A20 20 0 0 1 0 {H - 20}V20A20 20 0 0 1 20 0Z"


# --- Bold Pop: flat saturated color, white border, outlined white figures ---

POP_BORDER, POP_INK, POP_WHITE = 8, "#141414", "#FFFFFF"
POP = {  # color: (card, darker tint for the stripe and center panel)
    "red": ("#EE3A35", "#B5161D"),
    "yellow": ("#FFC928", "#C98A00"),
    "green": ("#2EA84F", "#16722F"),
    "blue": ("#2474DB", "#14469A"),
}
POP_SX = (POP_BORDER + STRIPE) / 2  # stripe center, inside the white border


def pop_frame(title, card, stripe, body):
    b = POP_BORDER
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>{title}</title>'
            f'<rect width="{W}" height="{H}" rx="20" fill="{POP_WHITE}"/>'
            f'<rect x="{b}" y="{b}" width="{W - 2 * b}" height="{H - 2 * b}" rx="13" fill="{card}"/>'
            f'<path d="M{b + 13} {b}H{STRIPE}V{H - b}H{b + 13}A13 13 0 0 1 {b} {H - b - 13}'
            f'V{b + 13}A13 13 0 0 1 {b + 13} {b}Z" fill="{stripe}"/>'
            f'{body}'
            f'<rect x="1" y="1" width="{W - 2}" height="{H - 2}" rx="19" fill="none" '
            f'stroke="{POP_INK}" stroke-opacity=".3" stroke-width="2"/></svg>\n')


def pop_color_card(color, value):
    card, dark = POP[color]
    draw = value.startswith("draw")
    small = 22 if draw else 30
    body = (styled_mark(value, POP_SX, 38, small, POP_WHITE, POP_INK, 2.2, 1.8)
            + styled_shape(color, POP_SX, H - 36, 14, POP_WHITE, POP_INK, 2)
            # Center panel: the color's own shape, darker tint ringed in white and ink.
            + styled_shape(color, CX, CY, PANEL[color] - 10, dark, POP_INK, 9, 5)
            + styled_shape(color, CX, CY, PANEL[color] - 10, dark, POP_WHITE, 6)
            + styled_mark(value, CX, CY, 54 if draw else 68, POP_WHITE, POP_INK, 4.5, 4))
    return pop_frame(card_title(color, value), card, dark, body)


def pop_wild_card(draw):
    body = "".join(styled_shape(c, POP_SX, H - 120 + 28 * i, 11, POP[c][0], POP_WHITE, 1.6)
                   for i, c in enumerate(POP))
    dy = 84 if draw else 40
    for i, c in enumerate(POP):
        body += styled_shape(c, CX + (40 if i % 2 else -40), CY + (dy if i > 1 else -dy), 38,
                             POP[c][0], POP_WHITE, 3.5)
    if draw:
        body += (styled_mark("draw-4", POP_SX, 38, 22, POP_WHITE, POP_INK, 2.2, 1.8)
                 + styled_mark("draw-4", CX, CY, 62, POP_WHITE, POP_INK, 4.5, 5))
    else:
        body += "".join(styled_shape(c, POP_SX + (8 if i % 2 else -8), 38 + (8 if i > 1 else -8), 8,
                                     POP[c][0], POP_WHITE, 1.2) for i, c in enumerate(POP))
    return pop_frame("Wild draw 4" if draw else "Wild", POP_INK, "#2E2E2E", body)


def pop_back():
    b = POP_BORDER
    cells = "".join(
        styled_shape(c, CX - STRIPE / 2 + (44 if i % 2 else -44), CY + (44 if i > 1 else -44), 40,
                     POP[c][0], POP_WHITE, 4, 0)
        for i, c in enumerate(POP))
    ring = (f'<rect x="{b + 10}" y="{b + 10}" width="{W - 2 * b - 20}" height="{H - 2 * b - 20}" '
            f'rx="8" fill="none" stroke="{POP_WHITE}" stroke-width="4"/>')
    small = "".join(
        styled_shape(list(POP)[(i + j) % 4], 44 + 152 * j, 52 + 256 * i, 12, POP[list(POP)[(i + j) % 4]][0],
                     POP_WHITE, 2)
        for i in range(2) for j in range(2))
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>Card back</title><rect width="{W}" height="{H}" rx="20" fill="{POP_WHITE}"/>'
            f'<rect x="{b}" y="{b}" width="{W - 2 * b}" height="{H - 2 * b}" rx="13" fill="{POP_INK}"/>'
            f'{ring}{small}{cells}'
            f'<rect x="1" y="1" width="{W - 2}" height="{H - 2}" rx="19" fill="none" '
            f'stroke="{POP_INK}" stroke-opacity=".3" stroke-width="2"/></svg>\n')


# --- Retro Comic: cream halftone paper, ink outlines, faded print colors ---

RC_PAPER, RC_DOT, RC_INK, RC_CREAM = "#F2E5C4", "#DECB9C", "#1E1B18", "#FFF7DE"
RC = {  # color: (print color, halftone dot)
    "red": ("#CB5141", "#A83A2E"),
    "yellow": ("#E5B847", "#C4962A"),
    "green": ("#4F8F5B", "#3A7146"),
    "blue": ("#4171A8", "#2F5788"),
    "ink": (RC_INK, "#3A3530"),
}


def rc_pattern(name, bg, dot, step=6, r=1.5):
    return (f'<pattern id="rc-{name}" width="{step}" height="{step}" patternUnits="userSpaceOnUse" '
            f'patternTransform="rotate(45)"><rect width="{step}" height="{step}" fill="{bg}"/>'
            f'<circle cx="{step / 2:g}" cy="{step / 2:g}" r="{r:g}" fill="{dot}"/></pattern>')


def rc_frame(title, stripe, body, used):
    defs = rc_pattern("paper", RC_PAPER, RC_DOT, 7, 1.3) + "".join(
        rc_pattern(c, *RC[c]) for c in used)
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>{title}</title><defs>{defs}</defs>'
            f'<rect width="{W}" height="{H}" rx="20" fill="url(#rc-paper)"/>'
            f'<path d="{stripe_path()}" fill="url(#rc-{stripe})"/>'
            f'<path d="M{STRIPE} 2V{H - 2}" stroke="{RC_INK}" stroke-width="3"/>'
            f'{body}'
            f'<rect x="2" y="2" width="{W - 4}" height="{H - 4}" rx="18" fill="none" '
            f'stroke="{RC_INK}" stroke-width="4"/></svg>\n')


def rc_color_card(color, value):
    draw = value.startswith("draw")
    small = 22 if draw else 30
    on = RC_INK if color == "yellow" else RC_CREAM
    body = (styled_mark(value, STRIPE / 2, 37, small, on, RC_INK if on == RC_CREAM else None, 1.8)
            + styled_shape(color, STRIPE / 2, H - 34, 14, on, RC_INK if on == RC_CREAM else None, 1.6)
            + styled_shape(color, CX, CY, PANEL[color] - 4, f"url(#rc-{color})", RC_INK, 3.5, 6)
            + styled_mark(value, CX, CY, 56 if draw else 68, RC_CREAM, RC_INK, 4, 4))
    return rc_frame(card_title(color, value), color, body, [color])


def rc_wild_card(draw):
    body = "".join(styled_shape(c, STRIPE / 2, H - 118 + 28 * i, 11, RC[c][0], RC_CREAM, 1.4)
                   for i, c in enumerate(POP))
    dy = 84 if draw else 39
    for i, c in enumerate(POP):
        body += styled_shape(c, CX + (39 if i % 2 else -39), CY + (dy if i > 1 else -dy), 38,
                             f"url(#rc-{c})", RC_INK, 3, 5)
    if draw:
        body += (styled_mark("draw-4", STRIPE / 2, 37, 22, RC_CREAM)
                 + styled_mark("draw-4", CX, CY, 62, RC_CREAM, RC_INK, 4, 4))
    else:
        body += "".join(styled_shape(c, STRIPE / 2 + (8 if i % 2 else -8), 36 + (8 if i > 1 else -8), 8,
                                     RC[c][0], RC_CREAM, 1) for i, c in enumerate(POP))
    return rc_frame("Wild draw 4" if draw else "Wild", "ink", body, ["ink"] + list(POP))


def rc_back():
    pts = " ".join(
        f"{W / 2 + (r := (92 if i % 2 == 0 else 70)) * math.sin(math.pi * i / 10):.1f},"
        f"{H / 2 - r * math.cos(math.pi * i / 10):.1f}" for i in range(20))
    shapes = "".join(
        styled_shape(c, W / 2 + (26 if i % 2 else -26), H / 2 + (26 if i > 1 else -26), 24,
                     f"url(#rc-{c})", RC_INK, 2.5, 3)
        for i, c in enumerate(POP))
    defs = "".join(rc_pattern(c, *RC[c]) for c in ["ink"] + list(POP))
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>Card back</title><defs>{defs}</defs>'
            f'<rect width="{W}" height="{H}" rx="20" fill="{RC_PAPER}"/>'
            f'<rect x="10" y="10" width="{W - 20}" height="{H - 20}" rx="12" fill="url(#rc-ink)"/>'
            f'<polygon points="{pts}" fill="{RC_INK}" transform="translate(5 5)"/>'
            f'<polygon points="{pts}" fill="{RC_CREAM}" stroke="{RC_INK}" stroke-width="4" '
            f'stroke-linejoin="round"/>{shapes}'
            f'<rect x="2" y="2" width="{W - 4}" height="{H - 4}" rx="18" fill="none" '
            f'stroke="{RC_INK}" stroke-width="4"/></svg>\n')


# --- Neon Night: near-black cards, glowing color outlines and symbols ---

NN_CARD, NN_EDGE, NN_WHITE = "#0D0E1A", "#34385A", "#F4F3FF"
NN = {  # color: (neon, dark tint for the stripe)
    "red": ("#FF4D6A", "#5A1428"),
    "yellow": ("#FFE24D", "#4F440E"),
    "green": ("#3DF58C", "#0E4A2A"),
    "blue": ("#4DB4FF", "#123761"),
}
NN_DEFS = ('<defs><filter id="nn-glow" x="-40%" y="-40%" width="180%" height="180%">'
           '<feGaussianBlur stdDeviation="3.5" result="b"/><feMerge><feMergeNode in="b"/>'
           '<feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>'
           '<filter id="nn-glow-s" x="-40%" y="-40%" width="180%" height="180%">'
           '<feGaussianBlur stdDeviation="1.6" result="b"/><feMerge><feMergeNode in="b"/>'
           '<feMergeNode in="SourceGraphic"/></feMerge></filter></defs>')
GLOW, GLOW_S = ' filter="url(#nn-glow)"', ' filter="url(#nn-glow-s)"'


def nn_frame(title, stripe, edge, body):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>{title}</title>{NN_DEFS}'
            f'<rect width="{W}" height="{H}" rx="20" fill="{NN_CARD}"/>'
            f'<path d="{stripe_path()}" fill="{stripe}"/>'
            f'<g{GLOW_S}><path d="M{STRIPE} 3V{H - 3}" stroke="{edge}" stroke-width="2.5"/></g>'
            f'{body}'
            f'<rect x="1.5" y="1.5" width="{W - 3}" height="{H - 3}" rx="18.5" fill="none" '
            f'stroke="{NN_EDGE}" stroke-width="3"/></svg>\n')


def nn_color_card(color, value):
    neon, dark = NN[color]
    draw = value.startswith("draw")
    small = 22 if draw else 30
    body = (styled_mark(value, STRIPE / 2, 36, small, neon, extra=GLOW_S)
            + f'<g{GLOW_S}>' + styled_shape(color, STRIPE / 2, H - 34, 15, neon) + '</g>'
            + styled_shape(color, CX, CY, 86, dark)
            + f'<g{GLOW}>' + styled_shape(color, CX, CY, 86, neon, stroke_only=5) + '</g>'
            + styled_mark(value, CX, CY, 56 if draw else 68, neon, extra=GLOW))
    return nn_frame(card_title(color, value), dark, neon, body)


def nn_wild_card(draw):
    body = f'<g{GLOW_S}>' + "".join(
        styled_shape(c, STRIPE / 2, H - 118 + 28 * i, 11, NN[c][0]) for i, c in enumerate(NN)) + '</g>'
    dy = 84 if draw else 39
    body += f'<g{GLOW}>'
    for i, c in enumerate(NN):
        x, y = CX + (39 if i % 2 else -39), CY + (dy if i > 1 else -dy)
        body += styled_shape(c, x, y, 36, NN[c][1]) + styled_shape(c, x, y, 36, NN[c][0], stroke_only=4)
    body += '</g>'
    if draw:
        body += (styled_mark("draw-4", STRIPE / 2, 36, 22, NN_WHITE, extra=GLOW_S)
                 + styled_mark("draw-4", CX, CY, 62, NN_WHITE, extra=GLOW))
    else:
        body += f'<g{GLOW_S}>' + "".join(
            styled_shape(c, STRIPE / 2 + (8 if i % 2 else -8), 36 + (8 if i > 1 else -8), 8, NN[c][0])
            for i, c in enumerate(NN)) + '</g>'
    return nn_frame("Wild draw 4" if draw else "Wild", "#1E2036", NN_WHITE, body)


def nn_back():
    names = list(NN)
    cells = "".join(
        styled_shape(names[(col + 2 * row) % 4], 39 + 54 * col, 45 + 54 * row, 17,
                     NN[names[(col + 2 * row) % 4]][0], stroke_only=3.5)
        for row in range(6) for col in range(4))
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img">'
            f'<title>Card back</title>{NN_DEFS}<rect width="{W}" height="{H}" rx="20" fill="{NN_CARD}"/>'
            f'<rect x="10" y="10" width="{W - 20}" height="{H - 20}" rx="12" fill="none" '
            f'stroke="{NN_EDGE}" stroke-width="2"/><g{GLOW}>{cells}</g>'
            f'<rect x="1.5" y="1.5" width="{W - 3}" height="{H - 3}" rx="18.5" fill="none" '
            f'stroke="{NN_EDGE}" stroke-width="3"/></svg>\n')


# theme id: (color card, wild card, back, overview background)
THEMES = {
    "classic": (color_card, wild_card, back, "#DCE3E1"),
    "bold-pop": (pop_color_card, pop_wild_card, pop_back, "#E9E7E2"),
    "retro-comic": (rc_color_card, rc_wild_card, rc_back, "#D9CFB8"),
    "neon-night": (nn_color_card, nn_wild_card, nn_back, "#05060C"),
}


def build(theme):
    color_fn, wild_fn, back_fn, _ = THEMES[theme]
    values = [str(n) for n in range(10)] + ["skip", "reverse", "draw-2"]
    svgs, deck = {}, []
    for c in COLORS:
        for v in values:
            name = f"{c}-{v}"
            svgs[name] = color_fn(c, v)
            deck.append({"id": name, "color": c, "value": v, "count": 1 if v == "0" else 2})
    for name, draw in (("wild", False), ("wild-draw-4", True)):
        svgs[name] = wild_fn(draw)
        deck.append({"id": name, "color": None, "value": name, "count": 4})
    svgs["back"] = back_fn()
    return svgs, deck, len(values)


def write_svgs(svgs, out):
    out.mkdir(parents=True, exist_ok=True)
    for name, svg in svgs.items():
        (out / f"{name}.svg").write_text(svg)


def write_deck(deck, target):
    total = sum(c["count"] for c in deck)
    (target / "deck.json").write_text(json.dumps({"total": total, "cards": deck}, indent=2) + "\n")
    return total


def write_overview(svgs, cols, target, background):
    gap = 20
    width, height = cols * (W + gap) + gap, 5 * (H + gap) + gap
    sheet = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {height}">'
             f'<title>Card deck overview</title><rect width="{width}" height="{height}" fill="{background}"/>']
    for i, (name, svg) in enumerate(svgs.items()):
        col, row = i % cols, i // cols
        if row == 4:
            col += 5
        sheet.append(svg.strip().replace(
            "<svg ", f'<svg x="{gap + col * (W + gap)}" y="{gap + row * (H + gap)}" width="{W}" height="{H}" ', 1))
    (target / "deck-overview.svg").write_text("".join(sheet) + "</svg>\n")


def main():
    args = sys.argv[1:]
    usage = ("usage: generate.py [--theme ID] [output-directory]\n"
             "       generate.py --all-themes output-directory\n"
             f"themes: {', '.join(THEMES)}")
    if args[:1] == ["--all-themes"]:
        if len(args) != 2:
            sys.exit(usage)
        root = Path(args[1])
        for theme in THEMES:
            svgs, deck, _ = build(theme)
            write_svgs(svgs, root / theme / "svg")
        total = write_deck(deck, root)
        print(f"{len(THEMES)} themes, {len(svgs)} images each, {total} cards in the deck")
        return
    theme = "classic"
    if args[:1] == ["--theme"]:
        if len(args) < 2 or args[1] not in THEMES:
            sys.exit(usage)
        theme, args = args[1], args[2:]
    if len(args) > 1 or (args and args[0].startswith("-")):
        sys.exit(usage)
    if args:
        target = Path(args[0])
    else:
        target = HERE if theme == "classic" else HERE / "themes" / theme
    svgs, deck, cols = build(theme)
    write_svgs(svgs, target / "svg")
    if target == HERE / "themes" / theme:  # the reference themes share the deck.json above
        total = sum(c["count"] for c in deck)
    else:
        total = write_deck(deck, target)
    write_overview(svgs, cols, target, THEMES[theme][3])
    print(f"{theme}: {len(svgs)} images, {total} cards in the deck")


if __name__ == "__main__":
    main()
