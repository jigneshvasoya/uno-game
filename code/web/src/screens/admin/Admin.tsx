// The admin area (REQ-012, REQ-013; DES-006, Screens): its frame, its five
// pages, and the password dialog that opens over them.
import { useCallback, useRef, useState, type FormEvent } from "react";
import { adminApi, ApiError } from "../../api";
import { Dialog } from "../../components/Dialog";
import { messageFor } from "../../messages";
import { Link, useRouter } from "../../router";
import type { Account } from "../../types";
import { ActivityPage } from "./ActivityPage";
import { FeaturesPage } from "./FeaturesPage";
import { GamePage } from "./GamePage";
import type { PageProps } from "./page";
import { SecurityPage } from "./SecurityPage";
import { UsersPage } from "./UsersPage";

const pages: { path: string; name: string; Page: (p: PageProps) => React.ReactNode }[] = [
  { path: "/admin", name: "Users", Page: UsersPage },
  { path: "/admin/game", name: "Current game", Page: GamePage },
  { path: "/admin/features", name: "Features", Page: FeaturesPage },
  { path: "/admin/activity", name: "Activity", Page: ActivityPage },
  { path: "/admin/security", name: "Security", Page: SecurityPage },
];

export default function Admin({ path, me }: { path: string; me: Account }) {
  const { navigate } = useRouter();
  const [asking, setAsking] = useState(false);
  const [message, setMessage] = useState<{ text: string; bad: boolean } | null>(null);
  const [busy, setBusy] = useState(false);
  // What to do again once the password is entered.
  const again = useRef<(() => void) | null>(null);

  const run = useCallback(
    async (work: () => Promise<string | void>) => {
      setBusy(true);
      setMessage(null);
      try {
        const done = await work();
        if (done) setMessage({ text: done, bad: false });
      } catch (e) {
        const code = e instanceof ApiError ? e.code : "";
        if (code === "admin_password_needed") {
          again.current = () => run(work);
          setAsking(true);
        } else if (code === "not_admin" || code === "no_session") {
          navigate("/");
        } else {
          setMessage({ text: messageFor(e), bad: true });
        }
      } finally {
        setBusy(false);
      }
    },
    [navigate],
  );

  const { path: at, Page } = pages.find((p) => p.path === path) ?? pages[0];
  return (
    <section id="admin" className="on">
      <div className="wide">
        <div className="top">
          <h1>Admin area</h1>
          <Link to="/">Back to the site</Link>
        </div>
        <nav className="tabs" aria-label="Admin pages">
          {pages.map((p) => (
            <Link key={p.path} to={p.path} className={p.path === at ? "at" : ""} current={p.path === at}>
              {p.name}
            </Link>
          ))}
        </nav>
        <p className={message ? (message.bad ? "error" : "notice") : "sr-only"} role="status">
          {message?.text}
        </p>
        <Page key={at} me={me} run={run} busy={busy} />
      </div>
      {asking && (
        <PasswordDialog
          name={me.name}
          onOpened={() => {
            setAsking(false);
            again.current?.();
          }}
          onCancel={() => navigate("/")}
        />
      )}
    </section>
  );
}

function PasswordDialog({ name, onOpened, onCancel }: { name: string; onOpened: () => void; onCancel: () => void }) {
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await adminApi.open(password);
      onOpened();
    } catch (err) {
      setError(messageFor(err));
      setBusy(false);
    }
  };
  return (
    <Dialog label="Enter your password" onCancel={onCancel}>
      <form onSubmit={submit} noValidate>
        <h2>Enter your password</h2>
        <p>The admin area asks again after 30 minutes without use, and after 4 hours.</p>
        <div className="field">
          <label htmlFor="admin-password">Password for {name}</label>
          <input
            id="admin-password"
            type="password"
            autoComplete="current-password"
            autoFocus
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </div>
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        <span className="row center">
          <button className="main" type="submit" disabled={busy || !password}>
            Open admin area
          </button>
          <button type="button" onClick={onCancel}>
            Cancel
          </button>
        </span>
      </form>
    </Dialog>
  );
}
