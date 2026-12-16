#!/usr/bin/env python3
"""Generate the card deck: svg/*.svg, deck.json and deck-overview.svg.

Run: python3 knowledge-base/card-deck/generate.py [output-directory]
Without an output directory, the reference files here are regenerated.
Uses the standard library only.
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


def main():
    values = [str(n) for n in range(10)] + ["skip", "reverse", "draw-2"]
    svgs, deck = {}, []
    for c in COLORS:
        for v in values:
            name = f"{c}-{v}"
            svgs[name] = color_card(c, v)
            deck.append({"id": name, "color": c, "value": v, "count": 1 if v == "0" else 2})
    for name, draw in (("wild", False), ("wild-draw-4", True)):
        svgs[name] = wild_card(draw)
        deck.append({"id": name, "color": None, "value": name, "count": 4})
    svgs["back"] = back()

    target = Path(sys.argv[1]) if len(sys.argv) > 1 else HERE
    out = target / "svg"
    out.mkdir(parents=True, exist_ok=True)
    for name, svg in svgs.items():
        (out / f"{name}.svg").write_text(svg)
    total = sum(c["count"] for c in deck)
    (target / "deck.json").write_text(json.dumps({"total": total, "cards": deck}, indent=2) + "\n")

    gap, cols = 20, len(values)
    width, height = cols * (W + gap) + gap, 5 * (H + gap) + gap
    sheet = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {height}">'
             f'<title>Card deck overview</title><rect width="{width}" height="{height}" fill="#DCE3E1"/>']
    for i, (name, svg) in enumerate(svgs.items()):
        col, row = i % cols, i // cols
        if row == 4:
            col += 5
        sheet.append(svg.strip().replace(
            "<svg ", f'<svg x="{gap + col * (W + gap)}" y="{gap + row * (H + gap)}" width="{W}" height="{H}" ', 1))
    (target / "deck-overview.svg").write_text("".join(sheet) + "</svg>\n")
    print(f"{len(svgs)} images, {total} cards in the deck")


if __name__ == "__main__":
    main()
