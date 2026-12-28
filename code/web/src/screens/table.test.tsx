import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { answer, gameView, sent, server } from "../testServer";
import type { View } from "../types";
import { Table } from "./Table";

const actions = "POST /api/game/actions";

beforeEach(() => {
  server.reset();
  answer(actions, 204);
});
afterEach(cleanup);

function show(over: Partial<View> = {}, connected = true) {
  const page = (v: View) => <Table view={v} receivedAt={Date.now()} connected={connected} />;
  const { rerender } = render(page(gameView(over)));
  return { user: userEvent.setup(), update: (next: Partial<View>) => rerender(page(gameView(next))) };
}
const button = (name: string | RegExp) => screen.getByRole("button", { name }) as HTMLButtonElement;

describe("Playing a card", () => {
  // REQ-009-AC2
  it("a card that fits is played with one click", async () => {
    const { user } = show();
    await user.click(button("Red 2, playable"));
    expect(sent(actions)).toEqual([{ type: "play", card: "red-2", version: 5 }]);
  });

  // REQ-002-AC3
  it("a card that does not fit is explained and not sent", async () => {
    const { user, update } = show();
    await user.click(button("Green 4"));
    expect(screen.getByRole("alert").textContent).toBe("Green 4 doesn't match red or 7.");
    expect(sent(actions)).toEqual([]);
    update({ version: 6, turn: 2 });
    expect(screen.queryByRole("alert")).toBeNull();
  });

  // DES-002, Choose a color
  it("a Wild is sent only after a color is chosen", async () => {
    const { user } = show();
    await user.click(button("Wild, playable"));
    const dialog = screen.getByRole("dialog", { name: "Choose a color" });
    expect(sent(actions)).toEqual([]);
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await user.click(button("Wild, playable"));
    await user.click(button("Blue"));
    expect(sent(actions)).toEqual([{ type: "play", card: "wild", color: "blue", version: 5 }]);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  // REQ-009-AC28
  it("warns that a Wild Draw 4 can be challenged", async () => {
    const { user } = show({
      you: { id: 1, hand: ["red-2", "wild-draw-4"], playable: ["red-2", "wild-draw-4"], risksChallenge: true },
    });
    await user.click(button("Wild Draw 4, playable"));
    expect(screen.getByText("You have a red card, so this can be challenged.")).toBeTruthy();
  });

  it("the color question closes when the turn has passed", async () => {
    const { user, update } = show();
    await user.click(button("Wild, playable"));
    update({ version: 6, turn: 2, you: { id: 1, hand: ["red-2", "wild"], playable: [] } });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("a refused move shows the reason", async () => {
    answer(actions, 409, { error: "stale_version", message: "x" });
    const { user } = show();
    await user.click(button("Red 2, playable"));
    expect((await screen.findByRole("alert")).textContent).toBe("The table changed. Check it and try again.");
  });
});

describe("Table actions", () => {
  // REQ-002-AC2
  it("a card can be drawn on your turn and not on another's", async () => {
    const { user, update } = show();
    await user.click(button("Draw a card"));
    expect(sent(actions)).toEqual([{ type: "draw", version: 5 }]);
    update({ version: 6, turn: 2 });
    await waitFor(() => expect(screen.getByRole("heading").textContent).toBe("Arjun's turn"));
    expect(button("Draw a card").disabled).toBe(true);
  });

  it("a drawn card can be played or kept", async () => {
    const drawn: Partial<View> = {
      waitingFor: "drawn",
      you: { id: 1, hand: ["green-4", "red-9"], playable: ["red-9"] },
    };
    const { user } = show(drawn);
    await user.click(button("Keep it"));
    await waitFor(() => expect(button("Play it").disabled).toBe(false));
    await user.click(button("Play it"));
    expect(sent(actions)).toEqual([
      { type: "pass", version: 5 },
      { type: "play", card: "red-9", version: 5 },
    ]);
  });

  // REQ-008-AC4, REQ-009-AC9 and AC10
  it("a Wild Draw 4 can be accepted or challenged", async () => {
    const { user } = show({ waitingFor: "challenge", you: { id: 1, hand: ["green-4"], playable: [] } });
    expect(screen.getByRole("heading").textContent).toBe("Sofia played Wild Draw 4 on you. Draw 4 or challenge?");
    await user.click(button("Draw 4 cards"));
    await waitFor(() => expect(button("Challenge").disabled).toBe(false));
    await user.click(button("Challenge"));
    expect(sent(actions)).toEqual([
      { type: "accept", version: 5 },
      { type: "challenge", version: 5 },
    ]);
  });

  // REQ-008-AC4
  it("a starting Wild asks the first player for a color", async () => {
    const { user } = show({ waitingFor: "color", discard: "wild", color: undefined });
    await user.click(within(screen.getByRole("dialog", { name: "Choose a color" })).getByRole("button", { name: "Green" }));
    expect(sent(actions)).toEqual([{ type: "choose-color", color: "green", version: 5 }]);
  });

  // REQ-009-AC13 and AC14: these race with other moves, so they carry no version
  it("UNO can be called, and a player who forgot can be caught", async () => {
    const { user } = show({ catchable: 3, you: { id: 1, hand: ["red-2"], playable: ["red-2"], canCallUno: true } });
    await user.click(button("Call UNO"));
    await waitFor(() => expect(button("Catch").disabled).toBe(false));
    await user.click(button("Catch"));
    expect(sent(actions)).toEqual([{ type: "call-uno" }, { type: "catch", player: 3 }]);
  });

  // REQ-009-AC11
  it("the challenger sees the hand that was challenged", () => {
    show({ revealed: { player: 2, cards: ["blue-3", "yellow-skip"] } });
    const shown = screen.getByText("Arjun's cards:").parentElement!;
    expect(within(shown).getAllByRole("img").map((i) => i.getAttribute("alt"))).toEqual(["Blue 3", "Yellow Skip"]);
  });

  it("nothing can be sent while the connection is lost", async () => {
    const { user } = show({}, false);
    expect([button("Draw a card").disabled, button("Pause").disabled]).toEqual([true, true]);
    await user.click(button("Red 2, playable"));
    expect(sent(actions)).toEqual([]);
  });
});

describe("Seats at the table", () => {
  it("each opponent shows a name, the number of cards and whether they are here", () => {
    show({
      turn: 2,
      players: [
        { id: 1, name: "Maya", cards: 3, connected: true },
        { id: 2, name: "Arjun", cards: 5, connected: true },
        { id: 3, name: "Sofia", cards: 1, connected: false },
      ],
    });
    expect(screen.getByText("Arjun").parentElement!.textContent).toBe("Arjun5 cards, playing");
    expect(screen.getByText("Sofia").parentElement!.textContent).toBe("Sofia1 card, next, offline");
  });
});

describe("Paused game", () => {
  const paused: Partial<View> = { state: "paused", pausedBy: 2, pauseReason: "paused" };

  // REQ-007-AC6
  it("any player can pause the game", async () => {
    answer("POST /api/game/pause", 204);
    const { user } = show({ turn: 2, starter: 2 });
    await user.click(button("Pause"));
    expect(sent("POST /api/game/pause")).toHaveLength(1);
  });

  // REQ-007-AC1 and AC7
  it("the player who started the game resumes it once everyone is here", async () => {
    answer("POST /api/game/resume", 204);
    const { user } = show(paused);
    expect(screen.getByText("Arjun paused the game. Everyone is here.")).toBeTruthy();
    await user.click(button("Resume"));
    expect(sent("POST /api/game/resume")).toHaveLength(1);
  });

  // REQ-007-AC8, REQ-002-AC6
  it("the game cannot be resumed while a player is missing, and names them", () => {
    show({
      state: "paused",
      pausedBy: 3,
      pauseReason: "disconnected",
      players: [
        { id: 1, name: "Maya", cards: 3, connected: true },
        { id: 2, name: "Arjun", cards: 5, connected: false },
        { id: 3, name: "Sofia", cards: 1, connected: false },
      ],
    });
    expect(
      screen.getByText("Sofia's connection was lost, so the game is paused. Waiting for Arjun and Sofia to come back."),
    ).toBeTruthy();
    expect(button("Resume").disabled).toBe(true);
  });

  // REQ-007-AC7 and AC11
  it("other players can neither resume nor end the game", () => {
    show({ ...paused, starter: 2 });
    const dialog = screen.getByRole("dialog", { name: "Game paused" });
    expect(within(dialog).getByText("Arjun can resume the game once everyone is here.")).toBeTruthy();
    expect(within(dialog).queryByRole("button")).toBeNull();
  });

  // REQ-007-AC11
  it("ending the game without a winner must be confirmed", async () => {
    answer("POST /api/game/end", 204);
    const { user } = show(paused);
    await user.click(button("End game"));
    expect(screen.getByRole("heading", { name: "End this game without a winner?" })).toBeTruthy();
    expect(sent("POST /api/game/end")).toHaveLength(0);
    await user.click(button("Cancel"));
    expect(screen.getByRole("heading", { name: "Game paused" })).toBeTruthy();
    await user.click(button("End game"));
    await user.click(button("End game"));
    expect(sent("POST /api/game/end")).toHaveLength(1);
  });
});
