// Waiting for an admin, and Choose a password (DES-005, Screens).
import { useState, type FormEvent } from "react";
import { messageFor } from "../messages";
import { useRouter } from "../router";
import type { Account, Features } from "../types";
import type { Session } from "../useSession";

export function Waiting({ session, features }: { session: Session; features: Features }) {
  const { navigate } = useRouter();
  const [error, setError] = useState<string | null>(null);
  return (
    <section id="waiting" className="page on">
      <h1>Waiting for an admin</h1>
      <p className="measure">
        Hi {session.account?.name}. Your sign-up is saved. An admin must accept you before you can play. You can leave
        this page open, or come back and sign in later.
      </p>
      <div className="row">
        {features["public-history"] && <button onClick={() => navigate("/games")}>See past games</button>}
        <button onClick={() => session.signOut().catch((e) => setError(messageFor(e)))}>Sign out</button>
      </div>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </section>
  );
}

/** Forced after a PIN or a temporary password, and opened by choice from Home. */
export function ChoosePassword({ session, account, onDone }: { session: Session; account: Account; onDone: () => void }) {
  const { navigate } = useRouter();
  const [current, setCurrent] = useState("");
  const [first, setFirst] = useState("");
  const [again, setAgain] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const forced = account.mustChoosePassword;
  const askCurrent = !forced || session.typed === null;
  const shortest = account.admin ? 12 : 8;

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (first !== again) {
      setError("The two new passwords are not the same.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await session.choosePassword(askCurrent ? current : session.typed!, first);
      onDone();
    } catch (err) {
      setError(messageFor(err));
      setBusy(false);
    }
  };

  return (
    <section id="password" className="page on">
      <form className="form" onSubmit={onSubmit} noValidate>
        <h1>{forced ? "Choose a password" : "Change password"}</h1>
        <p>
          {forced
            ? `Choose a new password now to keep playing as ${account.name}. A PIN or a temporary password works only once. Your games and ranking stay the same.`
            : "Your other devices are signed out when you save."}
        </p>
        {/* For password managers, which save the name with the password. */}
        <input type="text" className="sr-only" autoComplete="username" value={account.name} readOnly tabIndex={-1} aria-hidden="true" />
        {askCurrent && (
          <div>
            <label htmlFor="current">{forced ? "Your PIN or temporary password" : "Current password"}</label>
            <input
              id="current"
              type="password"
              autoComplete="current-password"
              value={current}
              onChange={(e) => setCurrent(e.target.value)}
            />
          </div>
        )}
        <div>
          <label htmlFor="new">New password</label>
          <input
            id="new"
            type="password"
            autoComplete="new-password"
            aria-describedby="rules"
            value={first}
            onChange={(e) => setFirst(e.target.value)}
          />
          <small id="rules">
            At least {shortest} characters. Spaces are fine. Do not use your name or a common password.
          </small>
        </div>
        <div>
          <label htmlFor="again">New password again</label>
          <input id="again" type="password" autoComplete="new-password" value={again} onChange={(e) => setAgain(e.target.value)} />
        </div>
        <button className="main" type="submit" disabled={busy || !first || !again || (askCurrent && !current)}>
          Save password
        </button>
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        {forced ? (
          <button type="button" className="link" onClick={() => session.signOut().catch((e) => setError(messageFor(e)))}>
            Sign out
          </button>
        ) : (
          <button type="button" className="link" onClick={() => navigate("/")}>
            Back to the start
          </button>
        )}
      </form>
    </section>
  );
}
