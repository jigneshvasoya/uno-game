// Texts from DES-002, Messages, and DES-005, Screens, by error code or situation. The server's
// message is shown for any code not listed here.
import { ApiError } from "./api";

const byCode: Record<string, string> = {
  too_many_attempts: "Too many tries. Wait 15 minutes, then try again.",
  game_started: "This game has already started. You can join the next one.",
  game_full: "This game already has 10 players. You can join the next one.",
  stale_version: "The table changed. Check it and try again.",
};

export const text = {
  reconnecting: "Reconnecting... Your seat is saved.",
  forgotPassword: "Forgot your password? Ask an admin to reset it.",
  signUpsClosed: "New sign-ups are closed for now.",
  accepted: "You're in. Join the game.",
  declined: "Your sign-up was not accepted.",
  signedOut: "You were signed out. Sign in again.",
  passwordChanged: "Your new password is saved.",
  removed: "You were disconnected, so you lost your place. Join again.",
  createPlayer: (name: string) => `Create a new player called ${name}? An admin must accept you before you can play.`,
  playerLeft: (name: string) => `${name} left, so the game is paused.`,
  endedEarly: (name: string) => `${name} ended the game. There is no winner.`,
  endedByAdmin: "An admin ended the game. There is no winner.",
  expired: "This game was paused for 24 hours, so it ended without a winner.",
  themeChanged: (name: string) => `The cards changed to ${name}.`,
};

export function messageFor(err: unknown): string {
  if (err instanceof ApiError) return byCode[err.code] ?? err.message;
  return "Something went wrong. Try again.";
}
