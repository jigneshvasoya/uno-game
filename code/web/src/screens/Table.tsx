// The table, with the Choose a color and Paused dialogs over it (DES-002).
import { useEffect, useState } from "react";
import { api } from "../api";
import { colorName, isWild } from "../cards";
import { Back, Card } from "../components/Card";
import { ColorDialog } from "../components/ColorDialog";
import { ColorShape } from "../components/ColorShape";
import { Dialog } from "../components/Dialog";
import { Hand } from "../components/Hand";
import { ThemeControl } from "../components/ThemePicker";
import { minutes, names } from "../format";
import { messageFor, text } from "../messages";
import { controls, describe, heading, marked, nameOf, nextPlayer, opponents, whyNot } from "../play";
import type { ActionRequest, Card as CardID, Color, View } from "../types";

export function Table({ view, receivedAt, connected }: { view: View; receivedAt: number; connected: boolean }) {
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [wild, setWild] = useState<CardID | null>(null);
  const [, tick] = useState(0);
  const me = view.you!;

  // Count playing time on screen between views.
  useEffect(() => {
    if (view.state !== "playing") return;
    const id = window.setInterval(() => tick((n) => n + 1), 1000);
    return () => window.clearInterval(id);
  }, [view.state]);

  // A new view clears an explanation that no longer applies.
  useEffect(() => {
    setError(null);
  }, [view.version]);

  // A wild chosen from an older turn must not stay open.
  useEffect(() => {
    if (wild && !(me.playable ?? []).includes(wild)) setWild(null);
  }, [wild, me.playable]);

  const played = view.playedMs + (view.state === "playing" ? Date.now() - receivedAt : 0);

  const run = async (f: () => Promise<void>) => {
    setBusy(true);
    setError(null);
    try {
      await f();
    } catch (e) {
      setError(messageFor(e));
    } finally {
      setBusy(false);
    }
  };

  const act = (a: ActionRequest) =>
    run(() => api.act(a.type === "call-uno" || a.type === "catch" ? a : { ...a, version: view.version }));

  const pick = (card: CardID) => {
    if (!connected || busy) return;
    if (!(me.playable ?? []).includes(card)) {
      setError(whyNot(view, card));
      return;
    }
    if (isWild(card)) setWild(card);
    else act({ type: "play", card });
  };

  const c = controls(view);
  const disabled = !connected || busy || view.state !== "playing";
  const mark = marked(view);
  const next = nextPlayer(view);
  const last = view.lastAction ? describe(view, view.lastAction) : "";
  const wd4Warning =
    wild === "wild-draw-4" && me.risksChallenge && view.color
      ? `You have a ${colorName(view.color).toLowerCase()} card, so this can be challenged.`
      : undefined;

  return (
    <section id="table" className="on">
      <div className="bar">
        <span>
          Playing for <b>{minutes(played)}</b>
        </span>
        <ThemeControl view={view} />
        <button onClick={() => run(api.pause)} disabled={disabled}>
          Pause
        </button>
      </div>

      <div className="seats">
        {opponents(view).map((p) => (
          <div
            key={p.id}
            className={["seat", p.id === mark ? "next" : "", p.connected === false ? "off" : ""].join(" ")}
          >
            <div className="mini" aria-hidden="true">
              {Array.from({ length: Math.min(p.cards ?? 0, 7) }, (_, i) => (
                <Back key={i} />
              ))}
            </div>
            <b>{p.name}</b>
            <br />
            <small>
              {p.cards} {p.cards === 1 ? "card" : "cards"}
              {p.id === view.turn ? ", playing" : p.id === next ? ", next" : ""}
              {p.connected === false ? ", offline" : ""}
            </small>
            {view.catchable === p.id && (
              <div>
                <button
                  className="catch"
                  disabled={disabled}
                  onClick={() => act({ type: "catch", player: p.id })}
                >
                  Catch
                </button>
              </div>
            )}
          </div>
        ))}
      </div>

      <div className="mid">
        <div className="pile">
          <Back />
          <small>Draw pile, {view.drawPile}</small>
        </div>
        <div className="pile">
          {view.discard && <Card card={view.discard} />}
          <small>Discard pile</small>
        </div>
        <div className="now">
          {view.color ? (
            <div className="num">
              <ColorShape color={view.color} className="shape" />
              {colorName(view.color)}
            </div>
          ) : (
            <div className="num">No color yet</div>
          )}
          <small>{last}</small>
          {view.revealed && (
            <div className="revealed">
              <small>{nameOf(view, view.revealed.player)}'s cards:</small>
              <div className="mini">
                {view.revealed.cards.map((cd, i) => (
                  <Card key={i} card={cd} />
                ))}
              </div>
            </div>
          )}
        </div>
      </div>

      <div className="me">
        <h2 aria-live="off">{heading(view)}</h2>
        <div className="acts">
          {c.draw && (
            <button onClick={() => act({ type: "draw" })} disabled={disabled || !c.drawEnabled}>
              Draw a card
            </button>
          )}
          {c.playIt && (
            <button
              className="main"
              disabled={disabled}
              onClick={() => pick((me.playable ?? [])[0])}
            >
              Play it
            </button>
          )}
          {c.keepIt && (
            <button disabled={disabled} onClick={() => act({ type: "pass" })}>
              Keep it
            </button>
          )}
          {c.acceptFour && (
            <button disabled={disabled} onClick={() => act({ type: "accept" })}>
              Draw 4 cards
            </button>
          )}
          {c.challenge && (
            <button className="main" disabled={disabled} onClick={() => act({ type: "challenge" })}>
              Challenge
            </button>
          )}
          <button onClick={() => act({ type: "call-uno" })} disabled={disabled || !c.callUnoEnabled}>
            Call UNO
          </button>
        </div>
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        <Hand hand={me.hand ?? []} playable={me.playable ?? []} onPick={pick} disabled={disabled} />
      </div>

      {wild && view.state === "playing" && (
        <ColorDialog
          busy={busy}
          warning={wd4Warning}
          onCancel={() => setWild(null)}
          onChoose={(color: Color) => {
            const card = wild;
            setWild(null);
            act({ type: "play", card, color });
          }}
        />
      )}
      {c.chooseStartColor && (
        <ColorDialog busy={busy} onChoose={(color: Color) => act({ type: "choose-color", color })} />
      )}
      {view.state === "paused" && <Paused view={view} />}
    </section>
  );
}

/** Paused (DES-002). */
function Paused({ view }: { view: View }) {
  const [error, setError] = useState<string | null>(null);
  const [confirmEnd, setConfirmEnd] = useState(false);
  const [busy, setBusy] = useState(false);
  const isStarter = view.starter === view.you?.id;
  const missing = view.players.filter((p) => p.connected === false).map((p) => (p.id === view.you?.id ? "you" : p.name));
  const by = view.pausedBy ? nameOf(view, view.pausedBy) : null;

  let reason = "The game is paused.";
  if (by && view.pauseReason === "paused") reason = `${by} paused the game.`;
  if (by && view.pauseReason === "left") reason = by === "You" ? "You left, so the game is paused." : text.playerLeft(by);
  if (by && view.pauseReason === "disconnected")
    reason = `${by === "You" ? "Your" : by + "'s"} connection was lost, so the game is paused.`;

  const run = async (f: () => Promise<void>) => {
    setBusy(true);
    setError(null);
    try {
      await f();
    } catch (e) {
      setError(messageFor(e));
    } finally {
      setBusy(false);
    }
  };

  if (confirmEnd) {
    return (
      <Dialog label="End the game" onCancel={() => setConfirmEnd(false)}>
        <h2>End this game without a winner?</h2>
        <p>Nothing is added to the history.</p>
        <span className="row center">
          <button className="main" disabled={busy} onClick={() => run(api.end)}>
            End game
          </button>
          <button onClick={() => setConfirmEnd(false)}>Cancel</button>
        </span>
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
      </Dialog>
    );
  }
  const starter = view.players.find((p) => p.id === view.starter)?.name;
  return (
    <Dialog label="Game paused">
      <h2>Game paused</h2>
      <p>
        {reason} {missing.length > 0 ? `Waiting for ${names(missing)} to come back.` : "Everyone is here."}
      </p>
      {isStarter ? (
        <span className="row center">
          <button className="main" disabled={busy || missing.length > 0} onClick={() => run(api.resume)}>
            Resume
          </button>
          <button disabled={busy} onClick={() => setConfirmEnd(true)}>
            End game
          </button>
        </span>
      ) : (
        <p>{starter} can resume the game once everyone is here.</p>
      )}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      <small>Everyone must be here to resume. The game ends on its own after 24 hours.</small>
    </Dialog>
  );
}
