import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ColorDialog } from "./components/ColorDialog";
import { Hand } from "./components/Hand";

afterEach(cleanup);

describe("Hand", () => {
  // DES-002, Accessibility: arrow keys move through the hand, Enter plays
  it("moves with arrow keys and plays the selected card", () => {
    const onPick = vi.fn();
    render(<Hand hand={["red-2", "green-4", "wild"]} playable={["red-2", "wild"]} onPick={onPick} />);
    const cards = screen.getAllByRole("button");
    expect(cards.map((c) => c.getAttribute("tabindex"))).toEqual(["0", "-1", "-1"]);
    expect(cards[0].getAttribute("aria-label")).toBe("Red 2, playable");
    expect(cards[1].getAttribute("aria-label")).toBe("Green 4");
    cards[0].focus();
    fireEvent.keyDown(cards[0], { key: "ArrowRight" });
    fireEvent.keyDown(cards[1], { key: "ArrowRight" });
    expect(document.activeElement).toBe(cards[2]);
    fireEvent.keyDown(cards[2], { key: "ArrowRight" });
    expect(document.activeElement).toBe(cards[0]);
    fireEvent.click(cards[1]);
    expect(onPick).toHaveBeenCalledWith("green-4", 1);
  });
  it("gives each card alt text", () => {
    render(<Hand hand={["blue-draw-2"]} playable={[]} onPick={() => {}} />);
    expect(screen.getByAltText("Blue Draw 2")).toBeTruthy();
  });
});

describe("ColorDialog", () => {
  it("chooses a color, and cancels with Escape", () => {
    const onChoose = vi.fn();
    const onCancel = vi.fn();
    render(<ColorDialog onChoose={onChoose} onCancel={onCancel} warning="You have a red card, so this can be challenged." />);
    expect(screen.getByRole("dialog", { name: "Choose a color" })).toBeTruthy();
    expect(screen.getByText(/can be challenged/)).toBeTruthy();
    fireEvent.click(screen.getByText("Blue"));
    expect(onChoose).toHaveBeenCalledWith("blue");
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(onCancel).toHaveBeenCalled();
  });
  // DES-002: a starting Wild has no Cancel
  it("has no Cancel for a starting Wild", () => {
    render(<ColorDialog onChoose={() => {}} />);
    expect(screen.queryByText("Cancel")).toBeNull();
  });
});
