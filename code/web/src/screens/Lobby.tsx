// Waiting to start (DES-002).
import { useState } from "react";
import { api } from "../api";
import { messageFor } from "../messages";
import { useRouter } from "../router";
import { ThemeControl } from "../components/ThemePicker";
import type { View } from "../types";

export function Lobby({ view, onLeave }: { view: View; onLeave: () => void }) {
  const { navigate } = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const me = view.you!.id;
  const starter = view.players.find((p) => p.id === view.starter);
  const isStarter = view.starter === me;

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

  return (
    <section id="lobby" className="on">
      <h1>Waiting to start</h1>
      <ThemeControl view={view} />
      <ul className="people">
        {view.players.map((p) => (
          <li key={p.id} className={p.connected === false ? "off" : ""}>
            {p.id === me ? <b>{p.name} (you)</b> : <span>{p.name}</span>}
            <span>
              {p.id === view.starter ? "Starts the game" : ""}
              {p.connected === false ? (p.id === view.starter ? ", offline" : "Offline") : ""}
            </span>
          </li>
        ))}
      </ul>
      <div className="row">
        {isStarter ? (
          <button className="main" disabled={busy || view.players.length < 2} onClick={() => run(api.start)}>
            Start game
          </button>
        ) : (
          <p>Waiting for {starter?.name ?? "the first player"} to start.</p>
        )}
        <button
          disabled={busy}
          onClick={() =>
            run(async () => {
              onLeave();
              await api.leave();
              navigate("/");
            })
          }
        >
          Leave
        </button>
      </div>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      <small>
        {view.players.length} of 10 players are here.{" "}
        {isStarter && view.players.length < 2 ? "At least 2 are needed to start. " : ""}Nobody can join after the game
        starts.
      </small>
    </section>
  );
}
