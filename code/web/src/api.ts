// One typed function per server route (DES-001, Interfaces; DES-003).
import type {
  Account,
  ActionRequest,
  Activity,
  AdminGame,
  FeatureState,
  GameDetail,
  GameSummary,
  PlayerSummary,
  RankedPlayer,
  SecurityEvent,
  UserPage,
} from "./types";

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      credentials: "same-origin",
      headers: body === undefined ? {} : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "network", "Can't reach the game. Check your connection and try again.");
  }
  if (!res.ok) {
    let data: { error?: string; message?: string } = {};
    try {
      data = await res.json();
    } catch {
      // not a JSON error body
    }
    throw new ApiError(res.status, data.error ?? "unknown", data.message ?? "Something went wrong. Try again.");
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export const api = {
  signIn: (name: string, password: string) => request<Account>("POST", "/api/session", { name, password }),
  createPlayer: (name: string, password: string) => request<Account>("POST", "/api/players", { name, password }),
  choosePassword: (current: string, next: string) =>
    request<void>("PUT", "/api/session/password", { current, new: next }),
  signOut: () => request<void>("DELETE", "/api/session"),
  join: () => request<void>("POST", "/api/game/join"),
  leave: () => request<void>("POST", "/api/game/leave"),
  start: () => request<void>("POST", "/api/game/start"),
  pause: () => request<void>("POST", "/api/game/pause"),
  resume: () => request<void>("POST", "/api/game/resume"),
  end: () => request<void>("POST", "/api/game/end"),
  act: (a: ActionRequest) => request<void>("POST", "/api/game/actions", a),
  setTheme: (theme: string) => request<void>("POST", "/api/game/theme", { theme }),
  games: (before?: number) =>
    request<{ games: GameSummary[]; more: boolean }>("GET", "/api/games" + (before ? `?before=${before}` : "")),
  game: (id: number) => request<GameDetail>("GET", `/api/games/${id}`),
  player: (id: number) => request<PlayerSummary>("GET", `/api/players/${id}`),
  ranking: () => request<{ players: RankedPlayer[] }>("GET", "/api/ranking"),
};

export type UserAction = "accept" | "decline" | "block" | "unblock";

/** The admin area's routes (DES-006, Interfaces). */
export const adminApi = {
  open: (password: string) => request<void>("POST", "/api/admin/session", { password }),
  users: (search: string, after = "") =>
    request<UserPage>("GET", "/api/admin/users?" + new URLSearchParams({ search, after }).toString()),
  change: (id: number, action: UserAction) => request<void>("POST", `/api/admin/users/${id}/${action}`),
  resetPassword: (id: number) => request<{ password: string }>("POST", `/api/admin/users/${id}/reset-password`),
  game: () => request<AdminGame>("GET", "/api/admin/game"),
  endGame: (startedAt: string) => request<void>("POST", "/api/admin/game/end", { startedAt }),
  features: () => request<{ features: FeatureState[] }>("GET", "/api/admin/features"),
  setFeature: (id: string, on: boolean) => request<void>("PUT", `/api/admin/features/${id}`, { on }),
  activity: (before?: number) =>
    request<{ activity: Activity[]; more: boolean }>("GET", "/api/admin/activity" + (before ? `?before=${before}` : "")),
  security: (before?: number) =>
    request<{ events: SecurityEvent[]; more: boolean }>("GET", "/api/admin/security" + (before ? `?before=${before}` : "")),
};
