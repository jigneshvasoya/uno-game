// Card names for alt text and announcements, from the IDs in deck.json.
import type { Card, Color } from "./types";

const words: Record<string, string> = {
  skip: "Skip",
  reverse: "Reverse",
  "draw-2": "Draw 2",
  wild: "Wild",
  "wild-draw-4": "Wild Draw 4",
  back: "Card back",
};

export const colors: Color[] = ["red", "yellow", "green", "blue"];

export function cardColor(card: Card): Color | null {
  return colors.find((c) => card.startsWith(c + "-")) ?? null;
}

export function cardValue(card: Card): string {
  const c = cardColor(card);
  return c ? card.slice(c.length + 1) : card;
}

export function valueName(value: string): string {
  return words[value] ?? value;
}

export function colorName(color: Color | string): string {
  return color.charAt(0).toUpperCase() + color.slice(1);
}

/** cardName("red-7") is "Red 7"; cardName("wild-draw-4") is "Wild Draw 4". */
export function cardName(card: Card): string {
  const c = cardColor(card);
  const v = valueName(cardValue(card));
  return c ? `${colorName(c)} ${v}` : v;
}

export function isWild(card: Card): boolean {
  return card === "wild" || card === "wild-draw-4";
}

export function cardSrc(card: Card): string {
  return `/cards/${card}.svg`;
}
