import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { answer, answerOnce, server } from "../testServer";
import type { GameSummary } from "../types";
import { PastGames, PlayerPage, Results } from "./History";

beforeEach(() => server.reset());
afterEach(cleanup);

const maya = { id: 1, name: "Maya" };
const arjun = { id: 2, name: "Arjun" };
const endedAt = "2026-12-15T21:42:00";
const game = (id: number): GameSummary => ({ id, endedAt, playedMs: 728000, winner: maya, score: 74, players: 2 });
const rows = () => screen.getAllByRole("row").map((r) => Array.from(r.children, (c) => c.textContent));

describe("Results of a game", () => {
  // REQ-003-AC1, REQ-006-AC3 and AC4, REQ-010-AC9
  it("shows the winner, scores and times, with Not reached for a missing time", async () => {
    answer("GET /api/games/4", 200, {
      id: 4,
      startedAt: endedAt,
      endedAt,
      playedMs: 728000,
      theme: "neon-night",
      results: [
        { player: maya, won: true, score: 74, cardsLeft: 0, unoMs: 600000, finishMs: 728000 },
        { player: arjun, won: false, score: 0, cardsLeft: 6, unoMs: null, finishMs: null },
      ],
    });
    render(<Results id={4} me={2} />);
    expect(await screen.findByRole("heading", { name: "Maya wins" })).toBeTruthy();
    expect(screen.getByText("December 15, 2026, 9:42 PM. Played for 12 min 8 s.")).toBeTruthy();
    expect(screen.getByText("Cards: Neon Night")).toBeTruthy();
    expect(rows().slice(1)).toEqual([
      ["Maya", "74", "0", "10 min 0 s", "12 min 8 s"],
      ["Arjun (you)", "0", "6", "Not reached", "Not reached"],
    ]);
  });

  it("a game that does not exist is explained", async () => {
    answer("GET /api/games/99", 404, { error: "not_found", message: "There is no such game." });
    render(<Results id={99} />);
    expect((await screen.findByRole("alert")).textContent).toBe("There is no such game.");
  });
});

describe("Past games", () => {
  // REQ-003-AC1
  it("lists each game with its date, winner and score, and older ones on request", async () => {
    answer("GET /api/games", 200, { games: [game(1)], more: false });
    answerOnce("GET /api/games", 200, { games: [game(3), game(2)], more: true });
    render(<PastGames />);
    await userEvent.click(await screen.findByRole("button", { name: "Show older games" }));
    await waitFor(() => expect(rows()).toHaveLength(4));
    expect(rows().slice(1)).toEqual(Array(3).fill(["Dec 15, 9:42 PM", "Maya", "74", "2", "12 min"]));
    expect(screen.queryByRole("button", { name: "Show older games" })).toBeNull();
  });

  it("says so when no game has finished", async () => {
    answer("GET /api/games", 200, { games: [], more: false });
    render(<PastGames />);
    expect(await screen.findByText("No games have finished yet.")).toBeTruthy();
  });
});

describe("Player page", () => {
  const player = { ...maya, rank: 2, played: 3, won: 1, totalScore: 74, bestUnoMs: 600000, bestFinishMs: 728000 };

  // REQ-003-AC2
  it("shows the rank, wins, scores and best times", async () => {
    answer("GET /api/players/1", 200, {
      ...player,
      games: [
        { id: 4, endedAt, won: true, score: 74, unoMs: 600000, finishMs: 728000 },
        { id: 3, endedAt, won: false, score: 0, unoMs: null, finishMs: null },
      ],
    });
    render(<PlayerPage id={1} />);
    expect(await screen.findByText("Ranked 2nd, with 1 win in 3 games.")).toBeTruthy();
    expect(rows()).toEqual([
      ["Total score", "74"],
      ["Fastest time to UNO", "10 min 0 s"],
      ["Fastest finish", "12 min 8 s"],
      ["Date", "Result", "Score", "Time to UNO", "Finished"],
      ["Dec 15, 9:42 PM", "Won", "74", "10 min 0 s", "12 min 8 s"],
      ["Dec 15, 9:42 PM", "Lost", "0", "Not reached", "Not reached"],
    ]);
  });

  it("a player without finished games has no rank", async () => {
    answer("GET /api/players/1", 200, { ...player, rank: null, played: 0, won: 0, totalScore: 0, bestUnoMs: null, bestFinishMs: null, games: [] });
    render(<PlayerPage id={1} />);
    expect(await screen.findByText("No finished games yet.")).toBeTruthy();
    expect(rows()).toContainEqual(["Fastest finish", "Not reached"]);
  });
});
