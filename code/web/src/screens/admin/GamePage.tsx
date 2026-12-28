// Current game: who plays, never their cards, and ending it (REQ-012-AC11).
import { useCallback, useEffect, useState } from "react";
import { adminApi, ApiError } from "../../api";
import { dayAndTime, duration } from "../../format";
import type { AdminGame } from "../../types";
import { Confirm, type PageProps } from "./page";

/** "Sofia paused it.", by why the game is paused. */
export function pausedLine(g: AdminGame): string {
  if (g.state !== "paused") return "";
  if (!g.pausedBy) return "The server restarted, so it paused.";
  if (g.pauseReason === "left") return `${g.pausedBy} left, so it paused.`;
  if (g.pauseReason === "disconnected") return `The connection of ${g.pausedBy} was lost, so it paused.`;
  return `${g.pausedBy} paused it.`;
}

export function GamePage({ run, busy }: PageProps) {
  const [game, setGame] = useState<AdminGame | null>(null);
  const [asking, setAsking] = useState(false);
  const load = useCallback(async () => setGame(await adminApi.game()), []);
  useEffect(() => {
    run(load);
  }, [run, load]);
  if (!game) return null;
  if (game.state === "waiting") return <p>No game is running.</p>;

  const end = () => {
    setAsking(false);
    run(async () => {
      try {
        await adminApi.endGame(game.startedAt!);
        return "The game is over. Its players were told.";
      } catch (e) {
        if (!(e instanceof ApiError) || e.code !== "already_changed") throw e;
        return e.message;
      } finally {
        await load().catch(() => {});
      }
    });
  };
  return (
    <div className="panel">
      <h2>{game.state === "paused" ? `Paused for ${duration(Date.now() - Date.parse(game.pausedAt!))}` : "Being played now"}</h2>
      <p>
        Started {dayAndTime(game.startedAt!)} by <b>{game.starter}</b>. {pausedLine(game)}
      </p>
      <p>Players: {game.players.map((p) => p.name + (p.connected ? "" : " (offline)")).join(", ")}</p>
      <div>
        <button disabled={busy} onClick={() => setAsking(true)}>
          End this game
        </button>
      </div>
      <small>Ending it leaves no winner, and nothing goes to the history. Players are told that an admin ended it.</small>
      {asking && (
        <Confirm title="End this game without a winner?" action="End this game" onConfirm={end} onCancel={() => setAsking(false)}>
          It can't be continued afterwards.
        </Confirm>
      )}
    </div>
  );
}
