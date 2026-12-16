// One typed function per server route (DES-001, Interfaces; DES-003).
import type { ActionRequest, GameDetail, GameSummary, Player, PlayerSummary, RankedPlayer } from "./types";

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
  session: () => request<Player>("GET", "/api/session"),
  signIn: (name: string, pin: string) => request<Player>("POST", "/api/session", { name, pin }),
  createPlayer: (name: string, pin: string) => request<Player>("POST", "/api/players", { name, pin }),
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
