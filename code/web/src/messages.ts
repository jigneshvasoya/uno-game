// Texts from DES-002, Messages, by error code or situation. The server's
// message is shown for any code not listed here.
import { ApiError } from "./api";

const byCode: Record<string, string> = {
  wrong_pin: "That name and PIN don't match. Try again.",
  too_many_attempts: "Too many tries. Wait 15 minutes, then try again.",
  game_started: "This game has already started. You can join the next one.",
  game_full: "This game already has 10 players. You can join the next one.",
  stale_version: "The table changed. Check it and try again.",
};

export const text = {
  reconnecting: "Reconnecting... Your seat is saved.",
  forgotPin: "Forgot your PIN? Ask the site owner to reset it.",
  removed: "You were disconnected, so you lost your place. Join again.",
  createPlayer: (name: string) => `Create a new player called ${name}? Remember your PIN. Only the site owner can reset it.`,
  playerLeft: (name: string) => `${name} left, so the game is paused.`,
  endedEarly: (name: string) => `${name} ended the game. There is no winner.`,
  expired: "This game was paused for 24 hours, so it ended without a winner.",
  themeChanged: (name: string) => `The cards changed to ${name}.`,
};

export function messageFor(err: unknown): string {
  if (err instanceof ApiError) return byCode[err.code] ?? err.message;
  return "Something went wrong. Try again.";
}
