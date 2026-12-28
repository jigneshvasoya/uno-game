import { describe as group, expect, it } from "vitest";
import { afterSeat } from "./App";
import { cardName, cardValue, isWild } from "./cards";
import { duration, maybeDuration, names, ordinal } from "./format";
import { messageFor } from "./messages";
import { ApiError } from "./api";
import { controls, describe, heading, marked, opponents, whyNot } from "./play";
import { match } from "./router";
import { homeStatus } from "./screens/Home";
import type { View } from "./types";

function view(over: Partial<View> = {}): View {
  return {
    version: 5,
    state: "playing",
    you: { id: 1, hand: ["red-2", "green-4", "wild"], playable: ["red-2", "wild"], canCallUno: false },
    players: [
      { id: 1, name: "Maya", cards: 3, connected: true },
      { id: 2, name: "Arjun", cards: 5, connected: true },
      { id: 3, name: "Sofia", cards: 4, connected: false },
    ],
    starter: 1,
    turn: 1,
    direction: 1,
    discard: "red-7",
    color: "red",
    drawPile: 60,
    waitingFor: "play",
    catchable: null,
    revealed: null,
    pausedBy: null,
    lastGame: 0,
    playedMs: 0,
    ...over,
  };
}

group("cards", () => {
  it("names cards for alt text", () => {
    expect(cardName("red-7")).toBe("Red 7");
    expect(cardName("blue-draw-2")).toBe("Blue Draw 2");
    expect(cardName("green-skip")).toBe("Green Skip");
    expect(cardName("wild-draw-4")).toBe("Wild Draw 4");
    expect(cardValue("yellow-reverse")).toBe("reverse");
    expect(isWild("wild")).toBe(true);
    expect(isWild("red-1")).toBe(false);
  });
});

group("format", () => {
  it("shows times as DES-002 does", () => {
    expect(duration(728000)).toBe("12 min 8 s");
    expect(duration(45000)).toBe("45 s");
    expect(duration(3900000)).toBe("1 h 5 min");
    // REQ-006-AC3: not reached is not zero
    expect(maybeDuration(null)).toBe("Not reached");
    expect(maybeDuration(0)).toBe("0 s");
  });
  it("writes ranks and lists", () => {
    expect([1, 2, 3, 4, 11, 22].map(ordinal)).toEqual(["1st", "2nd", "3rd", "4th", "11th", "22nd"]);
    expect(names(["Ben"])).toBe("Ben");
    expect(names(["Ben", "Sofia", "Arjun"])).toBe("Ben, Sofia and Arjun");
  });
});

group("home", () => {
  // REQ-001-AC1, AC3, AC9 and DES-002, Home
  it("says what the game is doing", () => {
    expect(homeStatus(null, false).button).toBe("Join the game");
    expect(homeStatus(view({ state: "waiting", players: [] }), false).line).toMatch(/No game is running/);
    expect(homeStatus(view({ state: "waiting" }), false).line).toBe("3 players are waiting to start.");
    // REQ-013-AC11: the names can be hidden
    expect(homeStatus(view({ state: "waiting", you: undefined, players: [], playerCount: 1 }), false).line).toBe("1 player is waiting to start.");
    expect(homeStatus(view(), false)).toEqual({ line: "A game is in progress. You can join the next one.", button: "Sign in" });
    expect(homeStatus(view(), true).button).toBe("Return to your game");
  });
});

group("table controls", () => {
  // REQ-002-AC2: controls follow the turn
  it("enables drawing only on your turn", () => {
    expect(controls(view()).drawEnabled).toBe(true);
    expect(controls(view({ turn: 2 })).drawEnabled).toBe(false);
    expect(controls(view({ state: "paused" })).drawEnabled).toBe(false);
  });
  it("offers Play it and Keep it after a playable draw", () => {
    const c = controls(view({ waitingFor: "drawn", you: { id: 1, playable: ["red-9"] } }));
    expect([c.playIt, c.keepIt, c.draw]).toEqual([true, true, false]);
    expect(heading(view({ waitingFor: "drawn", you: { id: 1, playable: ["red-9"] } }))).toBe("You drew Red 9. Play it or keep it?");
  });
  // REQ-009-AC31: no Challenge after a last-card Wild Draw 4
  it("hides Challenge after a last-card Wild Draw 4", () => {
    expect(controls(view({ waitingFor: "challenge" })).challenge).toBe(true);
    expect(controls(view({ waitingFor: "challenge", lastCard: true })).challenge).toBe(false);
    expect(controls(view({ waitingFor: "challenge", lastCard: true })).acceptFour).toBe(true);
  });
  // REQ-008-AC4: the starting color is asked again after a refresh
  it("asks for the starting color", () => {
    expect(controls(view({ waitingFor: "color" })).chooseStartColor).toBe(true);
    expect(controls(view({ waitingFor: "color", turn: 2 })).chooseStartColor).toBe(false);
  });
  it("enables Call UNO from the view", () => {
    expect(controls(view()).callUnoEnabled).toBe(false);
    expect(controls(view({ you: { id: 1, canCallUno: true } })).callUnoEnabled).toBe(true);
  });
});

group("table text", () => {
  it("says whose turn it is and what to match", () => {
    expect(heading(view())).toBe("Your turn: match red or 7");
    expect(heading(view({ discard: "blue-skip", color: "blue" }))).toBe("Your turn: match blue or Skip");
    expect(heading(view({ discard: "wild", color: "green" }))).toBe("Your turn: match green");
    expect(heading(view({ turn: 2 }))).toBe("Arjun's turn");
  });
  it("orders opponents and marks the right seat", () => {
    expect(opponents(view()).map((p) => p.name)).toEqual(["Arjun", "Sofia"]);
    expect(opponents(view({ direction: -1 })).map((p) => p.name)).toEqual(["Sofia", "Arjun"]);
    expect(marked(view())).toBe(2); // your turn: the next player
    expect(marked(view({ turn: 3 }))).toBe(3); // otherwise: whose turn it is
  });
  it("explains why a card cannot be played", () => {
    expect(whyNot(view(), "green-4")).toBe("Green 4 doesn't match red or 7.");
    expect(whyNot(view({ turn: 2 }), "green-4")).toBe("Wait for your turn.");
  });
  // REQ-009-AC11: everyone sees the outcome of a challenge
  it("describes actions", () => {
    const v = view();
    expect(describe(v, { at: 5, player: 2, type: "play", card: "red-7" })).toBe("Arjun played Red 7.");
    expect(describe(v, { at: 5, player: 2, type: "play", card: "wild", color: "blue" })).toBe("Arjun played Wild, choosing blue.");
    expect(describe(v, { at: 5, player: 2, type: "challenge", target: 3, guilty: true })).toBe(
      "Sofia could have matched the color, so Sofia drew 4.",
    );
    expect(describe(v, { at: 5, player: 1, type: "challenge", target: 2, guilty: false })).toBe(
      "Arjun had no card of the color, so you drew 6.",
    );
    expect(describe(v, { at: 5, player: 2, type: "catch", target: 1 })).toBe("Arjun caught you, who drew 4.");
  });
});

group("after a seat goes", () => {
  const seated = view({ state: "waiting" });
  const gone = view({ state: "waiting", you: undefined });
  // REQ-001-AC10
  it("tells a removed player", () => {
    expect(afterSeat(seated, gone, false)?.notice).toMatch(/lost your place/);
    expect(afterSeat(seated, gone, true)?.notice).toBeNull();
  });
  // REQ-002-AC5
  it("opens the results when the game is won", () => {
    expect(afterSeat(view(), { ...gone, lastGame: 4, ended: { reason: "won", by: 2 } }, false)?.go).toBe("/games/4");
  });
  // REQ-007-AC9, AC11
  it("explains a game ended without a winner", () => {
    expect(afterSeat(view({ state: "paused" }), { ...gone, ended: { reason: "ended", by: 1 } }, false)?.notice).toBe(
      "Maya ended the game. There is no winner.",
    );
    expect(afterSeat(view({ state: "paused" }), { ...gone, ended: { reason: "expired", by: 0 } }, false)?.notice).toMatch(/24 hours/);
  });
  // REQ-012-AC11
  it("says that an admin ended the game", () => {
    expect(afterSeat(view(), { ...gone, ended: { reason: "admin", by: 0 } }, false)).toEqual({
      go: "/",
      notice: "An admin ended the game. There is no winner.",
    });
  });
  it("does nothing while still seated", () => {
    expect(afterSeat(seated, seated, false)).toBeNull();
  });
});

group("messages and routes", () => {
  it("uses DES-002 texts by error code", () => {
    expect(messageFor(new ApiError(429, "too_many_attempts", "x"))).toBe("Too many tries. Wait 15 minutes, then try again.");
    expect(messageFor(new ApiError(409, "players_missing", "Waiting for Ben to come back."))).toBe("Waiting for Ben to come back.");
  });
  it("matches paths", () => {
    expect(match("/games/:id", "/games/7")).toEqual({ id: "7" });
    expect(match("/games/:id", "/games")).toBeNull();
    expect(match("/", "/")).toEqual({});
  });
});
