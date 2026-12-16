// The player's hand: a toolbar where one card is in the tab order, arrow
// keys move between cards and Enter or Space plays the selected card
// (DES-002 and DES-003, Accessibility).
import { useRef, useState, type KeyboardEvent } from "react";
import { cardName } from "../cards";
import type { Card as CardID } from "../types";
import { Card } from "./Card";

export function Hand({
  hand,
  playable,
  onPick,
  disabled,
}: {
  hand: CardID[];
  playable: CardID[];
  onPick: (card: CardID, index: number) => void;
  disabled?: boolean;
}) {
  const [focus, setFocus] = useState(0);
  const refs = useRef<(HTMLButtonElement | null)[]>([]);
  const current = Math.min(focus, Math.max(hand.length - 1, 0));
  const move = (to: number) => {
    const i = (to + hand.length) % hand.length;
    setFocus(i);
    refs.current[i]?.focus();
  };
  const onKeyDown = (e: KeyboardEvent) => {
    switch (e.key) {
      case "ArrowRight":
      case "ArrowDown":
        e.preventDefault();
        move(current + 1);
        break;
      case "ArrowLeft":
      case "ArrowUp":
        e.preventDefault();
        move(current - 1);
        break;
      case "Home":
        e.preventDefault();
        move(0);
        break;
      case "End":
        e.preventDefault();
        move(hand.length - 1);
        break;
    }
  };
  return (
    <div className="hand" role="toolbar" aria-label="Your cards" onKeyDown={onKeyDown}>
      {hand.map((card, i) => {
        const ok = playable.includes(card);
        return (
          <button
            key={i}
            ref={(el) => {
              refs.current[i] = el;
            }}
            className={ok ? "card ok" : "card no"}
            tabIndex={i === current ? 0 : -1}
            aria-label={cardName(card) + (ok ? ", playable" : "")}
            aria-disabled={disabled || !ok}
            onFocus={() => setFocus(i)}
            onClick={() => onPick(card, i)}
          >
            <Card card={card} />
          </button>
        );
      })}
    </div>
  );
}
