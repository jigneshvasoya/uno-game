// A stand-in for the server in tests: answers to fetch, and the event stream.
import { act } from "@testing-library/react";
import { vi } from "vitest";
import type { View } from "./types";

export const features = { "sign-ups": true, "card-themes": true, "public-history": true };

/** A game with three players, seen by Maya, whose turn it is. */
export function gameView(over: Partial<View> = {}): View {
  return {
    version: 5,
    state: "playing",
    you: { id: 1, hand: ["red-2", "green-4", "wild"], playable: ["red-2", "wild"], canCallUno: false },
    players: [
      { id: 1, name: "Maya", cards: 3, connected: true },
      { id: 2, name: "Arjun", cards: 5, connected: true },
      { id: 3, name: "Sofia", cards: 1, connected: true },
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

type Answer = { status: number; body?: unknown };
let answers: Record<string, Answer[]> = {};
let requests: { route: string; body: unknown }[] = [];

/** Answers every later request to a route such as "GET /api/games". */
export function answer(route: string, status: number, body?: unknown) {
  answers[route] = [{ status, body }];
}

/** Answers one request first. */
export function answerOnce(route: string, status: number, body?: unknown) {
  answers[route] = [{ status, body }, ...(answers[route] ?? [])];
}

/** The bodies sent to a route, in order. */
export function sent(route: string): unknown[] {
  return requests.filter((r) => r.route === route).map((r) => r.body);
}

export const server = {
  reset() {
    answers = {};
    requests = [];
    vi.stubGlobal("EventSource", FakeEvents);
    vi.stubGlobal("scrollTo", () => {});
    vi.stubGlobal("fetch", async (path: string, init: RequestInit) => {
      const route = `${init.method} ${path.split("?")[0]}`;
      requests.push({ route, body: init.body ? JSON.parse(init.body as string) : undefined });
      const list = answers[route];
      if (!list) throw new Error(`no answer for ${route}`);
      const a = list.length > 1 ? list.shift()! : list[0];
      return new Response(a.body === undefined ? null : JSON.stringify(a.body), { status: a.status });
    });
  },
};

export class FakeEvents extends EventTarget {
  static CLOSED = 2;
  static opened = 0;
  static last: FakeEvents;
  readyState = 1;
  onerror: (() => void) | null = null;
  constructor() {
    super();
    FakeEvents.opened++;
    FakeEvents.last = this;
  }
  close() {
    this.readyState = 2;
  }
  static send(name: string, data: unknown) {
    act(() => {
      FakeEvents.last.dispatchEvent(new MessageEvent(name, { data: JSON.stringify(data) }));
    });
  }
  /** The server answered with an error page, after which browsers give up. */
  static fail() {
    FakeEvents.last.readyState = 2;
    act(() => FakeEvents.last.onerror?.());
  }
}
