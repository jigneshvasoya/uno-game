// Home (DES-002): sign in and join with one form, and see the ranking.
import { useEffect, useState, type FormEvent } from "react";
import { api, ApiError } from "../api";
import { Dialog } from "../components/Dialog";
import { messageFor, text } from "../messages";
import { Link, useRouter } from "../router";
import type { Account, Features, RankedPlayer, View } from "../types";
import { canPlay, type Session } from "../useSession";

/** The line and button under the heading, by the state of the game (DES-002, Home). */
export function homeStatus(view: View | null, seated: boolean): { line: string; button: string } {
  if (seated) return { line: "Your game is waiting for you.", button: "Return to your game" };
  if (!view || view.state === "waiting") {
    const n = view?.playerCount ?? view?.players.length ?? 0;
    if (n === 0) return { line: "No game is running. Join now and wait for others.", button: "Join the game" };
    return { line: `${n} ${n === 1 ? "player is" : "players are"} waiting to start.`, button: "Join the game" };
  }
  return { line: "A game is in progress. You can join the next one.", button: "Sign in" };
}

export function Home({
  session,
  features,
  view,
  notice,
}: {
  session: Session;
  features: Features;
  view: View | null;
  notice: string | null;
}) {
  const { navigate } = useRouter();
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [confirmCreate, setConfirmCreate] = useState(false);
  const [ranking, setRanking] = useState<RankedPlayer[] | null>(null);
  // Set after signing in, so a returning player whose seat shows up in the
  // next view is taken back to the table (REQ-001-AC4).
  const [entered, setEntered] = useState(false);

  const signUps = features["sign-ups"];
  const history = features["public-history"] || session.canPlay; // REQ-013-AC10
  useEffect(() => {
    if (!history) return;
    api
      .ranking()
      .then((r) => setRanking(r.players))
      .catch(() => setRanking([]));
  }, [view?.lastGame, history]);

  const seated = !!view?.you;
  const status = homeStatus(view, seated);
  const me = session.account;

  // After signing in: join if the game is waiting, then go to the table.
  useEffect(() => {
    if (entered && seated) navigate("/play");
  }, [entered, seated, navigate]);

  const enter = async (a: Account | null) => {
    if (a) {
      session.signedIn(a, password);
      setPassword("");
      // Others see Waiting for an admin or Choose a password instead.
      if (!canPlay(a)) return;
    }
    setEntered(true);
    if (seated) {
      navigate("/play");
      return;
    }
    if (!view || view.state === "waiting") {
      await api.join();
      navigate("/play");
    }
  };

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

  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (me) {
      run(() => enter(null));
      return;
    }
    run(async () => {
      try {
        await enter(await api.signIn(name.trim(), password));
      } catch (err) {
        if (err instanceof ApiError && err.code === "unknown_name") {
          if (signUps) setConfirmCreate(true);
          else setError(`Nobody is called ${name.trim()}. ${text.signUpsClosed}`);
          return;
        }
        throw err;
      }
    });
  };

  const create = () => {
    setConfirmCreate(false);
    run(async () => enter(await api.createPlayer(name.trim(), password)));
  };

  const showButton = me ? seated || !view || view.state === "waiting" : true;

  return (
    <section id="home" className="on">
      <form className="form" onSubmit={onSubmit} noValidate>
        <h1>Play cards with friends</h1>
        {notice && (
          <p className="notice" role="status">
            {notice}
          </p>
        )}
        <p>{status.line}</p>
        {me ? (
          <div>
            <p>
              Signed in as <b>{me.name}</b>.
            </p>
            <p className="row links">
              <button type="button" className="link" onClick={() => run(session.signOut)} disabled={busy || seated}>
                Sign out
              </button>
              <Link to="/password">Change password</Link>
              {me.admin && <Link to="/admin">Admin area</Link>}
            </p>
          </div>
        ) : (
          <>
            <div>
              <label htmlFor="name">Name</label>
              <input
                id="name"
                autoComplete="username"
                maxLength={20}
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <div>
              <label htmlFor="password">Password</label>
              <input
                id="password"
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
              />
            </div>
          </>
        )}
        {showButton && (
          <button className="main" type="submit" disabled={busy || (!me && (!name.trim() || !password))}>
            {me && status.button === "Sign in" ? "Join the game" : status.button}
          </button>
        )}
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        {!me && (
          <small>
            {signUps
              ? "New here? Choose any name and a password of at least 8 characters. An admin accepts new players before they can play."
              : text.signUpsClosed}{" "}
            Your name and results can be seen by{" "}
            {features["public-history"] ? "anyone who visits this site" : "the players of this site"}.
            <br />
            <br />
            Still have a PIN? Enter it as your password once, then choose a password. {text.forgotPassword}
          </small>
        )}
      </form>
      <div className="side">
        <h2>Ranking</h2>
        {!history ? (
          <p>Sign in to see the ranking and past games.</p>
        ) : ranking === null ? (
          <p>Loading...</p>
        ) : ranking.length === 0 ? (
          <p>Nobody has finished a game yet.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Rank</th>
                <th>Player</th>
                <th>Won</th>
                <th>Played</th>
              </tr>
            </thead>
            <tbody>
              {ranking.map((r) => (
                <tr key={r.id}>
                  <td className="num">{r.rank}</td>
                  <td>
                    <Link to={`/players/${r.id}`}>{r.name}</Link>
                  </td>
                  <td>{r.won}</td>
                  <td>{r.played}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        {history && <Link to="/games">See all past games</Link>}
      </div>
      {confirmCreate && (
        <Dialog label="Create a new player" onCancel={() => setConfirmCreate(false)}>
          <h2>New player</h2>
          <p>{text.createPlayer(name.trim())}</p>
          <span className="row center">
            <button className="main" onClick={create}>
              Create
            </button>
            <button onClick={() => setConfirmCreate(false)}>Cancel</button>
          </span>
        </Dialog>
      )}
    </section>
  );
}
