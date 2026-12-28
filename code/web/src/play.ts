// What the table shows for a view, kept apart from the components so it can
// be tested alone. The server decides what is legal; these functions only
// read the view (DES-003, What each control sends).
import { cardColor, cardName, cardValue, colorName, valueName } from "./cards";
import type { Card, LastAction, View, ViewPlayer } from "./types";

export interface Controls {
  draw: boolean;
  playIt: boolean;
  keepIt: boolean;
  acceptFour: boolean;
  challenge: boolean;
  callUno: boolean;
  chooseStartColor: boolean;
}

export function isMyTurn(view: View): boolean {
  return !!view.you && view.turn === view.you.id && view.state === "playing";
}

/** Which buttons show, and whether Draw a card and Call UNO are enabled. */
export function controls(view: View): Controls & { drawEnabled: boolean; callUnoEnabled: boolean } {
  const mine = isMyTurn(view);
  const w = view.waitingFor;
  return {
    draw: w === "play" || !mine,
    drawEnabled: mine && w === "play",
    playIt: mine && w === "drawn",
    keepIt: mine && w === "drawn",
    acceptFour: mine && w === "challenge",
    challenge: mine && w === "challenge" && !view.lastCard,
    callUno: true,
    callUnoEnabled: view.state === "playing" && !!view.you?.canCallUno,
    chooseStartColor: mine && w === "color",
  };
}

export function nameOf(view: View, id: number | null | undefined): string {
  if (id === view.you?.id) return "You";
  return view.players.find((p) => p.id === id)?.name ?? "Someone";
}

function possessive(name: string): string {
  return name === "You" ? "Your" : `${name}'s`;
}

/** What you can match: "red or 7", "blue or Skip". */
export function matchText(view: View): string {
  const top = view.discard ?? "";
  const value = cardValue(top);
  const color = view.color ? colorName(view.color).toLowerCase() : "";
  if (!cardColor(top)) return color; // a wild on top: only its color counts
  return `${color} or ${valueName(value)}`;
}

/** The heading over your hand (DES-002, Table). */
export function heading(view: View): string {
  const turn = nameOf(view, view.turn);
  if (!isMyTurn(view)) {
    if (view.waitingFor === "color") return `${possessive(turn)} turn: choosing a color`;
    return `${possessive(turn)} turn`;
  }
  switch (view.waitingFor) {
    case "drawn":
      return `You drew ${cardName(view.you!.playable?.[0] ?? "")}. Play it or keep it?`;
    case "challenge": {
      const by = nameOf(view, previousPlayer(view));
      return view.lastCard
        ? `${by} played a last Wild Draw 4 on you`
        : `${by} played Wild Draw 4 on you. Draw 4 or challenge?`;
    }
    case "color":
      return "Choose the color to start";
    default:
      return `Your turn: match ${matchText(view)}`;
  }
}

/** The player before the one whose turn it is. */
export function previousPlayer(view: View): number | undefined {
  const i = view.players.findIndex((p) => p.id === view.turn);
  if (i < 0) return undefined;
  const n = view.players.length;
  return view.players[(((i - (view.direction ?? 1)) % n) + n) % n].id;
}

/** The player after the one whose turn it is. */
export function nextPlayer(view: View): number | undefined {
  const i = view.players.findIndex((p) => p.id === view.turn);
  if (i < 0) return undefined;
  const n = view.players.length;
  return view.players[(((i + (view.direction ?? 1)) % n) + n) % n].id;
}

/** Opponents in turn order, starting after you. */
export function opponents(view: View): ViewPlayer[] {
  const me = view.players.findIndex((p) => p.id === view.you?.id);
  const n = view.players.length;
  const dir = view.direction ?? 1;
  const out: ViewPlayer[] = [];
  for (let k = 1; k < n; k++) out.push(view.players[(((me + k * dir) % n) + n) % n]);
  return out;
}

/** The seat with a border: whose turn is next, or whose turn it is when it is not yours. */
export function marked(view: View): number | undefined {
  return isMyTurn(view) ? nextPlayer(view) : view.turn;
}

/** Why a card cannot be played now (DES-002: selecting one explains why). */
export function whyNot(view: View, card: Card): string {
  if (view.state !== "playing") return "The game is paused.";
  if (!isMyTurn(view)) return "Wait for your turn.";
  switch (view.waitingFor) {
    case "drawn":
      return "You can play only the card you drew, or keep it.";
    case "challenge":
      // The house rule can be off for this game (REQ-013-AC8).
      return view.you?.playable?.includes("wild")
        ? "Draw 4 cards or challenge. Only a Wild can cancel a Wild Draw 4."
        : "Answer the Wild Draw 4 first.";
    case "color":
      return "Choose the color first.";
  }
  return `${cardName(card)} doesn't match ${matchText(view)}.`;
}

/** The sentence for a last action, for the live region and the table. */
export function describe(view: View, a: LastAction): string {
  const who = nameOf(view, a.player);
  const target = nameOf(view, a.target);
  switch (a.type) {
    case "start":
      return `${who === "You" ? "You" : who} started the game.`;
    case "play":
      return a.color ? `${who} played ${cardName(a.card ?? "")}, choosing ${colorName(a.color).toLowerCase()}.` : `${who} played ${cardName(a.card ?? "")}.`;
    case "draw":
      return `${who} drew a card.`;
    case "pass":
      return `${who} kept the card.`;
    case "accept":
      return `${who} drew 4 cards.`;
    case "challenge":
      return a.guilty
        ? `${target} could have matched the color, so ${target === "You" ? "you" : target} drew 4.`
        : `${target} had no card of the color, so ${who === "You" ? "you" : who} drew 6.`;
    case "choose-color":
      return `${who} chose ${colorName(a.color ?? "").toLowerCase()}.`;
    case "call-uno":
      return `${who} called UNO.`;
    case "catch":
      return `${who} caught ${target === "You" ? "you" : target}, who drew 4.`;
    case "pause":
      return `${who} paused the game.`;
    case "resume":
      return `${who} resumed the game.`;
  }
  return "";
}
