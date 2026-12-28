// The shapes the server sends (DES-001, Table view; DES-003, Interfaces).

export type Card = string;
export type Color = "red" | "yellow" | "green" | "blue";
export type TableState = "waiting" | "playing" | "paused";
export type WaitingFor = "play" | "drawn" | "challenge" | "color" | "finished";

export interface Player {
  id: number;
  name: string;
}

/** The signed-in player (DES-005, Interfaces). */
export interface Account extends Player {
  state: "waiting" | "accepted" | "blocked";
  mustChoosePassword: boolean;
  admin: boolean;
}

/** The features that pages act on (DES-006, Feature flags). */
export interface Features {
  "sign-ups": boolean;
  "card-themes": boolean;
  "public-history": boolean;
}

export interface ViewPlayer extends Player {
  cards?: number;
  connected?: boolean;
}

export interface You {
  id: number;
  hand?: Card[];
  playable?: Card[];
  canCallUno?: boolean;
  risksChallenge?: boolean;
}

export interface LastAction {
  at: number;
  player: number;
  type: string;
  card?: Card;
  color?: Color;
  target?: number;
  guilty?: boolean;
}

export interface Ended {
  reason: "won" | "ended" | "expired" | "admin";
  by: number;
}

export interface View {
  version: number;
  state: TableState;
  you?: You;
  players: ViewPlayer[];
  /** Sent to people without a seat, whose list of players may be empty. */
  playerCount?: number;
  starter?: number;
  turn?: number;
  direction?: number;
  discard?: Card;
  color?: Color;
  drawPile?: number;
  waitingFor?: WaitingFor;
  lastCard?: boolean;
  catchable: number | null;
  revealed: { player: number; cards: Card[] } | null;
  pausedBy: number | null;
  pauseReason?: "paused" | "left" | "disconnected";
  lastAction?: LastAction;
  lastGame: number;
  playedMs: number;
  ended?: Ended;
  /** The table's card theme, and who can change it (DES-004). */
  theme?: string;
  themeHolder?: number | null;
}

export interface GameSummary {
  id: number;
  endedAt: string;
  playedMs: number;
  winner: Player;
  score: number;
  players: number;
  theme?: string;
}

export interface GameResult {
  player: Player;
  won: boolean;
  score: number;
  cardsLeft: number;
  unoMs: number | null;
  finishMs: number | null;
}

export interface GameDetail {
  id: number;
  startedAt: string;
  endedAt: string;
  playedMs: number;
  theme?: string;
  results: GameResult[];
}

export interface PlayerGame {
  id: number;
  endedAt: string;
  won: boolean;
  score: number;
  unoMs: number | null;
  finishMs: number | null;
}

export interface PlayerSummary {
  id: number;
  name: string;
  rank: number | null;
  played: number;
  won: number;
  totalScore: number;
  bestUnoMs: number | null;
  bestFinishMs: number | null;
  games: PlayerGame[];
}

export interface RankedPlayer extends Player {
  rank: number;
  won: number;
  played: number;
}

export interface ActionRequest {
  type: "play" | "draw" | "pass" | "challenge" | "accept" | "choose-color" | "call-uno" | "catch";
  card?: Card;
  color?: Color;
  player?: number;
  version?: number;
}

// The admin area (DES-006, Interfaces).

export interface User extends Player {
  state: Account["state"];
  admin: boolean;
  /** Added by the server to try the admin area with (REQ-014-AC6). */
  sample: boolean;
  createdAt: string;
}

export interface UserPage {
  users: User[];
  next: string;
  waiting: number;
}

export interface AdminGame {
  state: TableState;
  players: { name: string; connected: boolean }[];
  starter?: string;
  startedAt?: string;
  pausedAt?: string;
  pausedBy?: string;
  pauseReason?: View["pauseReason"];
}

export interface FeatureState {
  id: string;
  name: string;
  description: string;
  nextGame: boolean;
  on: boolean;
  changedBy?: string;
  changedAt?: string;
}

/** An entry of the security log (REQ-012-AC18). */
export interface SecurityEvent {
  id: number;
  at: string;
  event: string;
  /** 0 for nobody. */
  playerId: number;
  name: string;
  /** Empty for games. */
  address: string;
}

export interface Activity {
  id: number;
  at: string;
  actor: string;
  action: string;
  target: string;
}
