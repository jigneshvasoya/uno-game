// Each color has its own shape, so color is never the only cue (card deck README).
import type { ReactElement } from "react";
import type { Color } from "../types";

const shapes: Record<Color, ReactElement> = {
  red: <path d="M15 1 29 15 15 29 1 15Z" />,
  yellow: <circle cx="15" cy="15" r="13" />,
  green: <path d="M15 1 27 8V22L15 29 3 22V8Z" />,
  blue: <rect x="3" y="3" width="24" height="24" rx="3" />,
};

export function ColorShape({ color, className }: { color: Color; className?: string }) {
  return (
    <svg viewBox="0 0 30 30" aria-hidden="true" className={className} style={{ fill: `var(--${color})` }}>
      {shapes[color]}
    </svg>
  );
}
