import { cardName } from "../cards";
import { cardSrc, useTheme } from "../themes";
import type { Card as CardID } from "../types";

export function Card({ card, className, theme }: { card: CardID; className?: string; theme?: string }) {
  const current = useTheme();
  return <img className={className} src={cardSrc(card, theme ?? current)} alt={cardName(card)} draggable={false} />;
}

/** A face-down card, for opponents and the draw pile. */
export function Back({ className, theme }: { className?: string; theme?: string }) {
  const current = useTheme();
  return <img className={className} src={cardSrc("back", theme ?? current)} alt="" draggable={false} />;
}
