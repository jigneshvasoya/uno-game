import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { answer, features, FakeEvents, server, sent } from "./testServer";
import type { Account } from "./types";
import { accountNotice } from "./useSession";

const maya: Account = { id: 1, name: "Maya", state: "accepted", mustChoosePassword: false, admin: false };
const table = { version: 1, state: "waiting", players: [], catchable: null, revealed: null, pausedBy: null, lastGame: 0, playedMs: 0 };

beforeEach(() => {
  window.history.replaceState(null, "", "/");
  localStorage.clear();
  server.reset();
  answer("GET /api/ranking", 200, { players: [{ id: 2, name: "Arjun", rank: 1, won: 1, played: 1 }] });
});
afterEach(cleanup);

function open(account: Account | null, over = {}) {
  render(<App />);
  FakeEvents.send("account", account);
  FakeEvents.send("features", { ...features, ...over });
  FakeEvents.send("view", table);
}

describe("Signing up and in", () => {
  // REQ-011-AC1, AC4, REQ-004-AC5
  it("a new player signs up, waits, and is let in without refreshing", async () => {
    const user = userEvent.setup();
    open(null);
    await user.type(await screen.findByLabelText("Name"), "Priya");
    await user.type(screen.getByLabelText("Password"), "harbor mint 42");
    answer("POST /api/session", 404, { error: "unknown_name", message: "x" });
    await user.click(screen.getByText("Join the game"));
    expect(await screen.findByText(/An admin must accept you before you can play\.$/)).toBeTruthy();
    const priya = { ...maya, id: 7, name: "Priya", state: "waiting" as const };
    answer("POST /api/players", 201, priya);
    await user.click(screen.getByText("Create"));
    expect(await screen.findByRole("heading", { name: "Waiting for an admin" })).toBeTruthy();
    expect(sent("POST /api/players")).toEqual([{ name: "Priya", password: "harbor mint 42" }]);
    expect(sent("POST /api/game/join")).toEqual([]);
    FakeEvents.send("account", { ...priya, state: "accepted" });
    expect(await screen.findByText("You're in. Join the game.")).toBeTruthy();
  });

  // REQ-011-AC5
  it("a declined player is told so, one who signed out is not", async () => {
    open({ ...maya, state: "waiting" });
    await screen.findByText("Waiting for an admin");
    FakeEvents.send("account", null);
    expect(await screen.findByText("Your sign-up was not accepted.")).toBeTruthy();
    cleanup();

    const user = userEvent.setup();
    open({ ...maya, state: "waiting" });
    answer("DELETE /api/session", 204);
    await user.click(await screen.findByText("Sign out"));
    expect(await screen.findByLabelText("Name")).toBeTruthy();
    expect(screen.queryByText("Your sign-up was not accepted.")).toBeNull();
  });

  it("a player who is signed out by someone else is told so", () => {
    expect(accountNotice(maya, null)).toMatch(/signed out/); // blocked or reset
    expect(accountNotice(null, maya)).toBeNull();
    expect(accountNotice(maya, undefined)).toBeNull();
    expect(accountNotice(maya, { ...maya, admin: true })).toBeNull();
  });

  // REQ-013-AC5, AC6
  it("signing up is hidden while sign-ups are closed", async () => {
    const user = userEvent.setup();
    open(null, { "sign-ups": false });
    expect(await screen.findByText(/New sign-ups are closed for now/)).toBeTruthy();
    expect(screen.queryByText(/New here/)).toBeNull();
    await user.type(screen.getByLabelText("Name"), "Ben");
    await user.type(screen.getByLabelText("Password"), "x");
    answer("POST /api/session", 404, { error: "unknown_name", message: "x" });
    await user.click(screen.getByText("Join the game"));
    expect((await screen.findByRole("alert")).textContent).toMatch(/closed for now/);
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("Choosing a password", () => {
  // REQ-004-AC9, AC10
  it("a player with an old PIN chooses a password without typing the PIN again", async () => {
    const user = userEvent.setup();
    open(null);
    await user.type(await screen.findByLabelText("Name"), "Maya");
    await user.type(screen.getByLabelText("Password"), "135790");
    answer("POST /api/session", 200, { ...maya, mustChoosePassword: true });
    await user.click(screen.getByText("Join the game"));
    expect(await screen.findByRole("heading", { name: "Choose a password" })).toBeTruthy();
    expect(sent("POST /api/game/join")).toEqual([]);
    expect(screen.queryByLabelText(/PIN/)).toBeNull();
    await user.type(screen.getByLabelText("New password"), "harbor mint 42");
    await user.type(screen.getByLabelText("New password again"), "harbor mint 43");
    await user.click(screen.getByText("Save password"));
    expect((await screen.findByRole("alert")).textContent).toMatch(/not the same/);
    expect(sent("PUT /api/session/password")).toEqual([]);
    await user.type(screen.getByLabelText("New password again"), "{Backspace}2");
    answer("PUT /api/session/password", 204);
    await user.click(screen.getByText("Save password"));
    expect(await screen.findByText("Join the game")).toBeTruthy();
    expect(sent("PUT /api/session/password")).toEqual([{ current: "135790", new: "harbor mint 42" }]);
  });

  it("the PIN is asked again after a refresh, on any page", async () => {
    window.history.replaceState(null, "", "/play");
    open({ ...maya, mustChoosePassword: true });
    expect(await screen.findByLabelText("Your PIN or temporary password")).toBeTruthy();
  });

  // REQ-004-AC8
  it("a password can be changed from Home, and a weak one is refused", async () => {
    const user = userEvent.setup();
    open(maya);
    await user.click(await screen.findByText("Change password"));
    await user.type(await screen.findByLabelText("Current password"), "old");
    await user.type(screen.getByLabelText("New password"), "password");
    await user.type(screen.getByLabelText("New password again"), "password");
    answer("PUT /api/session/password", 400, { error: "weak_password", message: "That password is too common. Choose another." });
    await user.click(screen.getByText("Save password"));
    expect((await screen.findByRole("alert")).textContent).toBe("That password is too common. Choose another.");
    answer("PUT /api/session/password", 204);
    await user.click(screen.getByText("Save password"));
    expect(await screen.findByText("Your new password is saved.")).toBeTruthy();
  });
});

describe("Private history", () => {
  // REQ-013-AC5, AC10
  it("only accepted players see past games while the history is private", async () => {
    open(null, { "public-history": false });
    expect(await screen.findByText("Sign in to see the ranking and past games.")).toBeTruthy();
    expect(screen.queryByText("See all past games")).toBeNull();
    FakeEvents.send("features", features); // back on, without refreshing
    expect(await screen.findByText("Arjun")).toBeTruthy();
    cleanup();
    window.history.replaceState(null, "", "/games");
    open({ ...maya, state: "waiting" }, { "public-history": false });
    expect(await screen.findByText(/once an admin has accepted you/)).toBeTruthy();
    expect(sent("GET /api/games")).toEqual([]);
    cleanup();
    window.history.replaceState(null, "", "/");
    open(maya, { "public-history": false });
    expect(await screen.findByText("Arjun")).toBeTruthy();
  });
});

describe("Live updates", () => {
  it("a lost connection is opened again", async () => {
    vi.useFakeTimers();
    try {
      open(maya);
      const before = FakeEvents.opened;
      FakeEvents.fail();
      await act(() => vi.advanceTimersByTimeAsync(3500));
      expect(FakeEvents.opened).toBe(before + 1);
    } finally {
      vi.useRealTimers();
    }
  });
  // REQ-012-AC9, AC11
  it("an admin stays in the admin area when their own game ends", async () => {
    window.history.replaceState(null, "", "/admin/game");
    answer("GET /api/admin/game", 200, { state: "waiting", players: [] });
    const seated = { ...table, state: "playing", players: [{ id: 1, name: "Maya", cards: 7, connected: true }], you: { hand: [], legal: [] } };
    render(<App />);
    FakeEvents.send("account", { ...maya, admin: true });
    FakeEvents.send("features", features);
    FakeEvents.send("view", seated);
    expect(await screen.findByText("No game is running.")).toBeTruthy();
    FakeEvents.send("view", { ...table, version: 2, ended: { reason: "admin", by: 0 } });
    expect(window.location.pathname).toBe("/admin/game");
    expect(screen.getByText("No game is running.")).toBeTruthy();
  });
  it("players who are not admins cannot open the admin area", async () => {
    window.history.replaceState(null, "", "/admin");
    open(maya);
    await waitFor(() => expect(window.location.pathname).toBe("/"));
    expect(screen.queryByText("Admin area")).toBeNull();
  });
});
