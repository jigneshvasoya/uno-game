import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { RouterProvider, useRouter } from "../../router";
import { answer, answerOnce, sent, server } from "../../testServer";
import type { Account, AdminGame, User } from "../../types";
import { activityText } from "./ActivityPage";
import Admin from "./Admin";
import { pausedLine } from "./GamePage";
import { eventText } from "./SecurityPage";
import { waitingLine } from "./UsersPage";

const me: Account = { id: 1, name: "Maya", state: "accepted", mustChoosePassword: false, admin: true };
const at = "2026-12-28T09:12:00Z";
const user = (id: number, name: string, state: User["state"], admin = false): User => ({ id, name, state, admin, sample: false, createdAt: at });
const list = [user(7, "Priya", "waiting"), user(2, "Arjun", "accepted"), user(4, "Ben", "blocked"), user(1, "Maya", "accepted", true)];

function Shown() {
  const { path } = useRouter();
  return path.startsWith("/admin") ? <Admin path={path} me={me} /> : <p>Home</p>;
}
function open(path = "/admin") {
  window.history.replaceState(null, "", path);
  render(
    <RouterProvider>
      <Shown />
    </RouterProvider>,
  );
  return userEvent.setup();
}

beforeEach(() => {
  server.reset();
  answer("GET /api/admin/users", 200, { users: list, next: "", waiting: 1 });
});
afterEach(cleanup);

const status = () => screen.getByRole("status").textContent;

describe("Admin password", () => {
  const needed = { error: "admin_password_needed", message: "x" };
  // REQ-012-AC3, AC5
  it("the password is asked when the admin area is closed, then the request goes on", async () => {
    answerOnce("GET /api/admin/users", 401, needed);
    const u = open();
    const field = await screen.findByLabelText("Password for Maya");
    expect(document.activeElement).toBe(field);
    await u.type(field, "wrong");
    answer("POST /api/admin/session", 401, { error: "wrong_password", message: "That is not your password. Try again." });
    await u.keyboard("{Enter}");
    expect((await screen.findByRole("alert")).textContent).toMatch(/not your password/);
    answer("POST /api/admin/session", 204);
    await u.keyboard("{Enter}");
    expect(await screen.findByText("Priya")).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();

    // The area closes while the page is open: the action is repeated.
    answer("POST /api/admin/users/7/accept", 204);
    answerOnce("POST /api/admin/users/7/accept", 401, needed);
    await u.click(screen.getByRole("button", { name: "Accept: Priya" }));
    await u.type(await screen.findByLabelText("Password for Maya"), "right{Enter}");
    await waitFor(() => expect(status()).toBe("Priya can play now."));
    expect(sent("POST /api/admin/users/7/accept")).toHaveLength(2);
  });
  it("Escape leaves the admin area, and so does losing the admin role", async () => {
    answer("GET /api/admin/users", 401, needed);
    const u = open();
    await screen.findByLabelText("Password for Maya");
    await u.keyboard("{Escape}");
    expect(screen.getByText("Home")).toBeTruthy();
    cleanup();
    answer("GET /api/admin/users", 403, { error: "not_admin", message: "x" });
    open();
    expect(await screen.findByText("Home")).toBeTruthy();
  });
});

describe("Admin users page", () => {
  // REQ-012-AC6, AC10, REQ-011-AC4
  it("each user has only the buttons that fit their state", async () => {
    open();
    const row = async (name: RegExp) => within((await screen.findByText(name)).closest("tr")!);
    const buttons = async (name: RegExp) => (await row(name)).queryAllByRole("button").map((b) => b.textContent);
    expect(await buttons(/^Priya$/)).toEqual(["Accept", "Decline"]);
    expect(await buttons(/^Arjun$/)).toEqual(["Reset password", "Block"]);
    expect(await buttons(/^Ben$/)).toEqual(["Reset password", "Unblock"]);
    expect(await buttons(/^Maya \(you\)$/)).toEqual([]);
    expect(screen.getByRole("heading", { name: "1 person is waiting for you" })).toBeTruthy();
    expect([waitingLine(0), waitingLine(2)]).toEqual(["Nobody is waiting for you", "2 people are waiting for you"]);
  });
  // REQ-014-AC6
  it("a real sample user is marked, and a stranger with such a name is not", async () => {
    answer("GET /api/admin/users", 200, {
      users: [{ ...user(8, "Sample Dev", "waiting"), sample: true }, user(9, "Sample Gita", "waiting")], next: "", waiting: 2,
    });
    open();
    const row = async (name: string) => within((await screen.findByText(name)).closest("tr")!);
    expect((await row("Sample Dev")).getByText("Sample user")).toBeTruthy();
    expect((await row("Sample Gita")).queryByText("Sample user")).toBeNull();
  });
  // REQ-012-AC7
  it("blocking a user must be confirmed", async () => {
    const u = open();
    answer("POST /api/admin/users/2/block", 204);
    const block = await screen.findByRole("button", { name: "Block: Arjun" });
    await u.click(block);
    await u.keyboard("{Escape}");
    expect(sent("POST /api/admin/users/2/block")).toEqual([]);
    expect(document.activeElement).toBe(block);
    await u.click(block);
    await u.click(within(screen.getByRole("dialog")).getByText("Block"));
    await waitFor(() => expect(status()).toBe("Arjun is blocked."));
    expect(sent("GET /api/admin/users")).toHaveLength(2);
  });
  // REQ-012-AC9
  it("a temporary password is shown until Done", async () => {
    const u = open();
    answer("POST /api/admin/users/2/reset-password", 200, { password: "mango-tidal-crisp-otter" });
    const quick = fetch;
    vi.stubGlobal("fetch", async (...a: Parameters<typeof fetch>) => {
      await new Promise((r) => setTimeout(r, 30)); // so that the dialog opens before the list is back
      return quick(...a);
    });
    await u.click(await screen.findByRole("button", { name: "Reset password: Arjun" }));
    await u.click(within(screen.getByRole("dialog")).getByText("Reset password"));
    expect(await screen.findByText("mango-tidal-crisp-otter")).toBeTruthy();
    expect(screen.getByText(/It works for 3 days\./)).toBeTruthy();
    // The list loads again behind the dialog, which keeps the focus.
    await waitFor(() => expect(sent("GET /api/admin/users")).toHaveLength(2));
    await waitFor(() => expect(screen.getByRole("button", { name: "Block: Arjun" })).toHaveProperty("disabled", false));
    expect(screen.getByRole("dialog").contains(document.activeElement)).toBe(true);
    await u.keyboard("{Escape}");
    expect(screen.getByText("mango-tidal-crisp-otter")).toBeTruthy();
    await u.click(screen.getByText("Done"));
    expect(screen.queryByText("mango-tidal-crisp-otter")).toBeNull();
    expect(document.activeElement).toBe(screen.getByRole("heading", { name: "1 person is waiting for you" }));
  });
  it("the list is refreshed when another admin was faster", async () => {
    const u = open();
    answer("POST /api/admin/users/7/accept", 409, { error: "already_changed", message: "This user changed in the meantime." });
    await u.click(await screen.findByRole("button", { name: "Accept: Priya" }));
    await waitFor(() => expect(status()).toBe("This user changed in the meantime."));
    expect(sent("GET /api/admin/users")).toHaveLength(2);
  });
  it("more users are added below the list", async () => {
    answer("GET /api/admin/users", 200, { users: list, next: "nMaya", waiting: 1 });
    const u = open();
    const more = await screen.findByText("Show more users");
    answer("GET /api/admin/users", 200, { users: [user(9, "Zoe", "accepted")], next: "", waiting: 1 });
    await u.click(more);
    expect(await screen.findByText("Zoe")).toBeTruthy();
    expect(screen.getByText("Priya")).toBeTruthy();
    expect(screen.queryByText("Show more users")).toBeNull();
  });
});

describe("Admin game page", () => {
  const game: AdminGame = {
    state: "paused", starter: "Sofia", startedAt: at, pausedAt: at, pausedBy: "Sofia", pauseReason: "paused",
    players: [{ name: "Sofia", connected: true }, { name: "Arjun", connected: false }],
  };
  // REQ-012-AC11
  it("an admin ends the game shown on the page, and no other", async () => {
    answer("GET /api/admin/game", 200, game);
    answer("POST /api/admin/game/end", 204);
    const u = open("/admin/game");
    expect(await screen.findByText("Players: Sofia, Arjun (offline)")).toBeTruthy();
    await u.click(screen.getByText("End this game"));
    answer("GET /api/admin/game", 200, { state: "waiting", players: [] });
    await u.click(within(screen.getByRole("dialog", { name: "End this game without a winner?" })).getByText("End this game"));
    expect(await screen.findByText("No game is running.")).toBeTruthy();
    expect(sent("POST /api/admin/game/end")).toEqual([{ startedAt: at }]);
  });
  it("says why the game is paused", () => {
    expect(pausedLine(game)).toBe("Sofia paused it.");
    expect(pausedLine({ ...game, pauseReason: "left" })).toBe("Sofia left, so it paused.");
    expect(pausedLine({ ...game, pausedBy: undefined, pauseReason: "disconnected" })).toMatch(/restarted/);
    expect(pausedLine({ ...game, state: "playing" })).toBe("");
  });
});

describe("Admin features and activity", () => {
  // REQ-013-AC1
  it("a feature is switched and the page says so in words", async () => {
    const flag = { id: "wild-cancel", name: "Wild cancels Wild Draw 4", description: "D.", nextGame: true, on: true };
    answer("GET /api/admin/features", 200, { features: [flag] });
    answer("PUT /api/admin/features/wild-cancel", 204);
    const u = open("/admin/features");
    const sw = await screen.findByRole("switch", { name: "Wild cancels Wild Draw 4" });
    expect([sw.getAttribute("aria-checked"), sw.textContent]).toEqual(["true", "On"]);
    expect(screen.getByText("Never changed")).toBeTruthy();
    expect(screen.getByText("D. Applies from the next game.")).toBeTruthy();
    answer("GET /api/admin/features", 200, { features: [{ ...flag, on: false, changedBy: "Maya", changedAt: at }] });
    sw.focus();
    await u.keyboard(" ");
    expect(await screen.findByText(/^Turned off by Maya, December 28/)).toBeTruthy();
    expect(sw.textContent).toBe("Off");
    expect(document.activeElement).toBe(sw);
    expect(sent("PUT /api/admin/features/wild-cancel")).toEqual([{ on: false }]);
    expect(status()).toBe("Wild cancels Wild Draw 4 is off now, from the next game.");
  });
  // REQ-012-AC12
  it("the activity lists what admins did", async () => {
    const a = { id: 3, at, actor: "Maya", action: "block", target: "Ben" };
    answer("GET /api/admin/activity", 200, { activity: [a], more: true });
    const u = open("/admin/activity");
    expect(await screen.findByText("Blocked Ben")).toBeTruthy();
    answer("GET /api/admin/activity", 200, { activity: [{ ...a, id: 2, action: "accept", target: "Sofia" }], more: false });
    await u.click(screen.getByText("Show older activity"));
    expect(await screen.findByText("Accepted Sofia")).toBeTruthy();
    expect(screen.queryByText("Show older activity")).toBeNull();
    // An action added later still shows something.
    expect(activityText({ ...a, action: "new-thing" })).toBe("new-thing Ben");
  });
  // REQ-012-AC18
  it("the security page lists who came in, and from where", async () => {
    const e = { id: 3, at, event: "wrong-password", playerId: 2, name: "Ben", address: "203.0.113.9" };
    answer("GET /api/admin/security", 200, { events: [e], more: true });
    const u = open("/admin/security");
    expect(await screen.findByText("Entered a wrong password")).toBeTruthy();
    expect(screen.getByText("203.0.113.9")).toBeTruthy();
    answer("GET /api/admin/security", 200, { events: [{ ...e, id: 2, event: "game-ended", playerId: 0, name: "", address: "" }], more: false });
    await u.click(screen.getByText("Show older entries"));
    expect(await screen.findByText("Game ended without a winner")).toBeTruthy();
    expect(screen.queryByText("Show older entries")).toBeNull();
    expect(eventText({ ...e, event: "new-thing" })).toBe("new-thing");
  });
});
