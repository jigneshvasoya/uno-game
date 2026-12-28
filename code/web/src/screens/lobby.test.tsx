import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { answer, gameView, sent, server } from "../testServer";
import type { View } from "../types";
import { Lobby } from "./Lobby";

beforeEach(() => server.reset());
afterEach(cleanup);

const waiting = (over: Partial<View> = {}) =>
  gameView({
    state: "waiting",
    you: { id: 1 },
    players: [
      { id: 1, name: "Maya", connected: true },
      { id: 2, name: "Arjun", connected: false },
    ],
    ...over,
  });
const startButton = () => screen.queryByRole("button", { name: "Start game" }) as HTMLButtonElement | null;

describe("Waiting to start", () => {
  // REQ-001-AC1 and AC2
  it("a player who joins appears without refreshing", () => {
    const { rerender } = render(<Lobby view={waiting()} onLeave={() => {}} />);
    expect(screen.getAllByRole("listitem").map((l) => l.textContent)).toEqual(["Maya (you)Starts the game", "ArjunOffline"]);
    rerender(<Lobby view={waiting({ players: [...waiting().players, { id: 3, name: "Sofia", connected: true }] })} onLeave={() => {}} />);
    expect(screen.getByText("Sofia")).toBeTruthy();
    expect(screen.getByText(/3 of 10 players are here/)).toBeTruthy();
  });

  // REQ-001-AC6 and AC11
  it("only the player who joined first can start the game", async () => {
    answer("POST /api/game/start", 204);
    const { rerender } = render(<Lobby view={waiting({ you: { id: 2 } })} onLeave={() => {}} />);
    expect(startButton()).toBeNull();
    expect(screen.getByText("Waiting for Maya to start.")).toBeTruthy();
    rerender(<Lobby view={waiting()} onLeave={() => {}} />);
    await userEvent.click(startButton()!);
    expect(sent("POST /api/game/start")).toHaveLength(1);
  });

  // REQ-001-AC7
  it("one player alone cannot start, and is told why", () => {
    render(<Lobby view={waiting({ players: [{ id: 1, name: "Maya", connected: true }] })} onLeave={() => {}} />);
    expect(startButton()!.disabled).toBe(true);
    expect(screen.getByText(/At least 2 are needed to start/)).toBeTruthy();
  });

  it("a player can leave before the game starts", async () => {
    answer("POST /api/game/leave", 204);
    const onLeave = vi.fn();
    render(<Lobby view={waiting()} onLeave={onLeave} />);
    await userEvent.click(screen.getByRole("button", { name: "Leave" }));
    expect(onLeave).toHaveBeenCalled();
    expect(sent("POST /api/game/leave")).toHaveLength(1);
  });

  it("a refused start shows the reason", async () => {
    answer("POST /api/game/start", 409, { error: "not_enough_players", message: "At least 2 players are needed." });
    render(<Lobby view={waiting()} onLeave={() => {}} />);
    await userEvent.click(startButton()!);
    expect((await screen.findByRole("alert")).textContent).toBe("At least 2 players are needed.");
  });
});
