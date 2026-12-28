import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Card } from "./components/Card";
import { ThemeControl, ThemePicker } from "./components/ThemePicker";
import { cardSrc, ThemeContext, themeOf, themes } from "./themes";
import type { View } from "./types";

afterEach(cleanup);

const view = (over: Partial<View>): View => ({
  version: 3,
  state: "waiting",
  you: { id: 1 },
  players: [
    { id: 1, name: "Maya" },
    { id: 2, name: "Arjun" },
  ],
  starter: 1,
  catchable: null,
  revealed: null,
  pausedBy: null,
  lastGame: 0,
  playedMs: 0,
  theme: "classic",
  themeHolder: 1,
  ...over,
});

describe("Card themes", () => {
  // REQ-010-AC6, AC12
  it("each theme has its own pictures, and an unknown one shows Classic", () => {
    expect(cardSrc("red-7")).toBe("/cards/red-7.svg");
    expect(cardSrc("red-7", "classic")).toBe("/cards/red-7.svg");
    expect(cardSrc("back", "neon-night")).toBe("/themes/neon-night/back.svg");
    expect(cardSrc("wild", "removed")).toBe("/cards/wild.svg");
    expect(themeOf(undefined).name).toBe("Classic");
    expect(themes.map((t) => t.id)).toEqual(["classic", "bold-pop", "retro-comic", "neon-night"]);
  });

  // REQ-010-AC6, AC10: cards follow the table's theme and keep their alt text
  it("cards are drawn in the theme of the table", () => {
    render(
      <ThemeContext.Provider value="bold-pop">
        <Card card="blue-6" />
      </ThemeContext.Provider>,
    );
    expect(screen.getByAltText("Blue 6").getAttribute("src")).toBe("/themes/bold-pop/blue-6.svg");
  });

  // REQ-010-AC3, AC13: only the holder gets the button
  it("only the player who holds the choice can change the theme", () => {
    render(<ThemeControl view={view({ theme: "retro-comic" })} />);
    expect(screen.getByRole("button", { name: "Cards: Retro Comic" })).toBeTruthy();
    cleanup();
    render(<ThemeControl view={view({ you: { id: 2 }, theme: "retro-comic" })} />);
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByText("Cards: Retro Comic")).toBeTruthy();
  });

  // REQ-010-AC1: every theme by name with a preview, the one in use marked
  it("every theme is listed and the one in use is marked", () => {
    const onChoose = vi.fn();
    render(<ThemePicker current="neon-night" onChoose={onChoose} onCancel={() => {}} />);
    const radios = screen.getAllByRole("radio") as HTMLInputElement[];
    expect(radios.map((r) => r.value)).toEqual(["classic", "bold-pop", "retro-comic", "neon-night"]);
    expect(radios.find((r) => r.checked)?.value).toBe("neon-night");
    expect(screen.getByText("(in use)")).toBeTruthy();
    expect(document.querySelectorAll('img[src^="/themes/bold-pop/"]').length).toBe(4);
    fireEvent.click(radios[1]);
    fireEvent.click(screen.getByRole("button", { name: "Use these cards" }));
    expect(onChoose).toHaveBeenCalledWith("bold-pop");
  });
});
