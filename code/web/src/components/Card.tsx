import { cardName, cardSrc } from "../cards";
import type { Card as CardID } from "../types";

export function Card({ card, className }: { card: CardID; className?: string }) {
  return <img className={className} src={cardSrc(card)} alt={cardName(card)} draggable={false} />;
}

/** A face-down card, for opponents and the draw pile. */
export function Back({ className }: { className?: string }) {
  return <img className={className} src={cardSrc("back")} alt="" draggable={false} />;
}
