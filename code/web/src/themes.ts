// Card themes (REQ-010, DES-004). The IDs match internal/theme on the server.
import { createContext, useContext } from "react";
import type { Card } from "./types";

export interface Theme {
  id: string;
  name: string;
}

export const DEFAULT_THEME = "classic";

export const themes: Theme[] = [
  { id: "classic", name: "Classic" },
  { id: "bold-pop", name: "Bold Pop" },
  { id: "retro-comic", name: "Retro Comic" },
  { id: "neon-night", name: "Neon Night" },
];

/** The theme with this ID, or Classic for an unknown one (REQ-010-AC12). */
export function themeOf(id: string | undefined | null): Theme {
  return themes.find((t) => t.id === id) ?? themes[0];
}

/** Where a card's image is: Classic in /cards, the others in /themes/<id>. */
export function cardSrc(card: Card, theme: string = DEFAULT_THEME): string {
  const t = themeOf(theme).id;
  return t === DEFAULT_THEME ? `/cards/${card}.svg` : `/themes/${t}/${card}.svg`;
}

/** The theme the cards on screen are drawn in, set by the Play screens. */
export const ThemeContext = createContext<string>(DEFAULT_THEME);

export function useTheme(): string {
  return useContext(ThemeContext);
}
