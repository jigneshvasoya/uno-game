import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ColorDialog } from "./components/ColorDialog";
import { Hand } from "./components/Hand";

afterEach(cleanup);

describe("Hand of cards", () => {
  // DES-002, Accessibility: arrow keys move through the hand, Enter plays
  it("the arrow keys move through the cards and a click plays one", () => {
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
  it("each card has a name for screen readers", () => {
    render(<Hand hand={["blue-draw-2"]} playable={[]} onPick={() => {}} />);
    expect(screen.getByAltText("Blue Draw 2")).toBeTruthy();
  });
});

describe("Choosing a color", () => {
  it("a color can be chosen, and Escape cancels", () => {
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
  it("a starting Wild must be answered, so it has no Cancel", () => {
    render(<ColorDialog onChoose={() => {}} />);
    expect(screen.queryByText("Cancel")).toBeNull();
  });
});
