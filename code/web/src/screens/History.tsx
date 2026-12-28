// Results, Past games and Player (DES-002). Open to anyone (REQ-003-AC3).
import { useEffect, useState } from "react";
import { api } from "../api";
import { duration, longDate, maybeDuration, ordinal, shortDate } from "../format";
import { messageFor } from "../messages";
import { Link, useRouter } from "../router";
import { themeOf } from "../themes";
import type { GameDetail, GameSummary, PlayerSummary } from "../types";

function useLoad<T>(load: () => Promise<T>, deps: unknown[]): { data: T | null; error: string | null } {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    let live = true;
    setData(null);
    setError(null);
    load()
      .then((d) => live && setData(d))
      .catch((e) => live && setError(messageFor(e)));
    return () => {
      live = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);
  return { data, error };
}

function Status({ error }: { error: string | null }) {
  return (
    <section className="page on">
      {error ? <p role="alert">{error}</p> : <p>Loading...</p>}
      <Link to="/">Back to the start</Link>
    </section>
  );
}

/** Shown to others while Public history is off (REQ-013-AC10). */
export function ClosedHistory({ waiting }: { waiting: boolean }) {
  return (
    <section className="page on">
      <h1>Past games</h1>
      <p>{waiting ? "You can see past games once an admin has accepted you." : "Sign in to see past games and the ranking."}</p>
      <Link to="/">Back to the start</Link>
    </section>
  );
}

export function Results({ id, me }: { id: number; me?: number }) {
  const { navigate } = useRouter();
  const { data: g, error } = useLoad<GameDetail>(() => api.game(id), [id]);
  if (!g) return <Status error={error} />;
  const winner = g.results.find((r) => r.won);
  return (
    <section id="results" className="page on">
      <h1>{winner ? `${winner.player.name} wins` : "Game over"}</h1>
      <p>
        {longDate(g.endedAt)}. Played for {duration(g.playedMs)}.
      </p>
      <p>
        <small>Cards: {themeOf(g.theme).name}</small>
      </p>
      <table>
        <thead>
          <tr>
            <th>Player</th>
            <th>Score</th>
            <th>Cards left</th>
            <th>Time to UNO</th>
            <th>Finished</th>
          </tr>
        </thead>
        <tbody>
          {g.results.map((r) => (
            <tr key={r.player.id}>
              <td>
                <Link to={`/players/${r.player.id}`}>
                  {r.player.id === me ? <b>{r.player.name} (you)</b> : r.player.name}
                </Link>
              </td>
              <td className="num">{r.score}</td>
              <td>{r.cardsLeft}</td>
              <td>{maybeDuration(r.unoMs)}</td>
              <td>{maybeDuration(r.finishMs)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="row">
        <button className="main" onClick={() => navigate("/")}>
          Play again
        </button>
        <button onClick={() => navigate("/games")}>See all past games</button>
      </div>
    </section>
  );
}

export function PastGames() {
  const [games, setGames] = useState<GameSummary[] | null>(null);
  const [more, setMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const load = async (before?: number) => {
    setBusy(true);
    try {
      const r = await api.games(before);
      setGames((g) => (before ? [...(g ?? []), ...r.games] : r.games));
      setMore(r.more);
    } catch (e) {
      setError(messageFor(e));
    } finally {
      setBusy(false);
    }
  };
  useEffect(() => {
    load();
  }, []);
  if (!games) return <Status error={error} />;
  return (
    <section id="history" className="page on">
      <h1>Past games</h1>
      {games.length === 0 ? (
        <p>No games have finished yet.</p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>Date</th>
              <th>Winner</th>
              <th>Score</th>
              <th>Players</th>
              <th>Length</th>
            </tr>
          </thead>
          <tbody>
            {games.map((g) => (
              <tr key={g.id}>
                <td>
                  <Link to={`/games/${g.id}`}>{shortDate(g.endedAt)}</Link>
                </td>
                <td>
                  <Link to={`/players/${g.winner.id}`}>{g.winner.name}</Link>
                </td>
                <td className="num">{g.score}</td>
                <td>{g.players}</td>
                <td>{Math.max(1, Math.round(g.playedMs / 60000))} min</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {error && <p role="alert">{error}</p>}
      <div className="row">
        {more && (
          <button disabled={busy} onClick={() => load(games[games.length - 1].id)}>
            Show older games
          </button>
        )}
        <Link to="/">Back to the start</Link>
      </div>
    </section>
  );
}

export function PlayerPage({ id }: { id: number }) {
  const { data: p, error } = useLoad<PlayerSummary>(() => api.player(id), [id]);
  if (!p) return <Status error={error} />;
  return (
    <section id="player" className="page on">
      <h1>{p.name}</h1>
      <p>
        {p.rank === null
          ? "No finished games yet."
          : `Ranked ${ordinal(p.rank)}, with ${p.won} ${p.won === 1 ? "win" : "wins"} in ${p.played} ${p.played === 1 ? "game" : "games"}.`}
      </p>
      <table className="facts">
        <tbody>
          <tr>
            <td>Total score</td>
            <td className="num">{p.totalScore}</td>
          </tr>
          <tr>
            <td>Fastest time to UNO</td>
            <td className="num">{maybeDuration(p.bestUnoMs)}</td>
          </tr>
          <tr>
            <td>Fastest finish</td>
            <td className="num">{maybeDuration(p.bestFinishMs)}</td>
          </tr>
        </tbody>
      </table>
      {p.games.length > 0 && (
        <>
          <h2>Games</h2>
          <table>
            <thead>
              <tr>
                <th>Date</th>
                <th>Result</th>
                <th>Score</th>
                <th>Time to UNO</th>
                <th>Finished</th>
              </tr>
            </thead>
            <tbody>
              {p.games.map((g) => (
                <tr key={g.id}>
                  <td>
                    <Link to={`/games/${g.id}`}>{shortDate(g.endedAt)}</Link>
                  </td>
                  <td>{g.won ? "Won" : "Lost"}</td>
                  <td className="num">{g.score}</td>
                  <td>{maybeDuration(g.unoMs)}</td>
                  <td>{maybeDuration(g.finishMs)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
      <Link to="/">Back to the start</Link>
    </section>
  );
}
