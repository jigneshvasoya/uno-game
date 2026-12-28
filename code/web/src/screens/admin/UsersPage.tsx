// Users: accept, decline, block and reset (REQ-012-AC6 to AC10).
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { adminApi, ApiError, type UserAction } from "../../api";
import { Dialog } from "../../components/Dialog";
import { shortDate } from "../../format";
import type { User, UserPage } from "../../types";
import { Confirm, type PageProps } from "./page";

type Asked = "decline" | "block" | "reset";

const questions: Record<Asked, { title: (n: string) => string; action: string; body: (n: string) => string }> = {
  decline: {
    title: (n) => `Decline ${n}?`,
    action: "Decline",
    body: (n) => `The sign-up is deleted. Anyone can sign up as ${n} again.`,
  },
  block: {
    title: (n) => `Block ${n}?`,
    action: "Block",
    body: (n) => `${n} is signed out everywhere and can't sign in. A game with ${n} in it pauses.`,
  },
  reset: {
    title: (n) => `Reset the password of ${n}?`,
    action: "Reset password",
    body: (n) => `${n} is signed out everywhere. You get a temporary password to give to ${n}.`,
  },
};

const done: Record<UserAction, (n: string) => string> = {
  accept: (n) => `${n} can play now.`,
  decline: (n) => `The sign-up of ${n} was declined.`,
  block: (n) => `${n} is blocked.`,
  unblock: (n) => `${n} can sign in again.`,
};

export function waitingLine(n: number): string {
  if (n === 0) return "Nobody is waiting for you";
  return n === 1 ? "1 person is waiting for you" : `${n} people are waiting for you`;
}

export function UsersPage({ me, run, busy }: PageProps) {
  const [page, setPage] = useState<UserPage | null>(null);
  const [typed, setTyped] = useState("");
  const [search, setSearch] = useState("");
  const [asked, setAsked] = useState<{ what: Asked; user: User } | null>(null);
  const [temporary, setTemporary] = useState<{ name: string; password: string } | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);

  const load = useCallback(async () => setPage(await adminApi.users(search)), [search]);
  useEffect(() => {
    run(load);
  }, [run, load]);

  const onSearch = (e: FormEvent) => {
    e.preventDefault();
    if (typed.trim() === search) run(load);
    else setSearch(typed.trim());
  };

  // Runs a change, then shows the list as it is now. The button that was
  // pressed may be gone, so the focus goes to the heading. It goes there
  // before a dialog opens, which holds the focus and then gives it back.
  const focusHeading = () => heading.current?.focus();
  const changeThenLoad = (work: () => Promise<string | void>) =>
    run(async () => {
      try {
        return await work();
      } catch (e) {
        focusHeading();
        if (!(e instanceof ApiError) || e.code !== "already_changed") throw e;
        return e.message;
      } finally {
        await load().catch(() => {});
      }
    });
  const change = (user: User, action: UserAction) =>
    changeThenLoad(async () => {
      await adminApi.change(user.id, action);
      focusHeading();
      return done[action](user.name);
    });

  const confirm = () => {
    const { what, user } = asked!;
    setAsked(null);
    if (what !== "reset") change(user, what);
    else
      changeThenLoad(async () => {
        const { password } = await adminApi.resetPassword(user.id);
        focusHeading();
        setTemporary({ name: user.name, password });
      });
  };

  const more = () =>
    run(async () => {
      const next = await adminApi.users(search, page!.next);
      setPage((p) => ({ ...next, users: [...p!.users, ...next.users] }));
    });

  return (
    <>
      <form className="find" onSubmit={onSearch} role="search">
        <div>
          <label htmlFor="find">Find a user</label>
          <input id="find" value={typed} placeholder="Name" maxLength={20} onChange={(e) => setTyped(e.target.value)} />
        </div>
        <button type="submit" disabled={busy}>
          Search
        </button>
      </form>
      {page && (
        <>
          <h2 ref={heading} tabIndex={-1}>
            {waitingLine(page.waiting)}
          </h2>
          {page.users.length === 0 ? (
            <p>No user has {search} in their name.</p>
          ) : (
            <table>
              <thead>
                <tr>
                  <th>Name</th>
                  <th>State</th>
                  <th>Signed up</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {page.users.map((u) => (
                  <tr key={u.id}>
                    <td>
                      <b>{u.id === me.id ? `${u.name} (you)` : u.name}</b>
                    </td>
                    <td>
                      <State user={u} /> {u.sample && <span className="tag">Sample user</span>}
                    </td>
                    <td>{shortDate(u.createdAt)}</td>
                    <td>
                      {u.admin ? null : u.state === "waiting" ? (
                        <>
                          <Act user={u} name="Accept" main busy={busy} onClick={() => change(u, "accept")} />
                          <Act user={u} name="Decline" busy={busy} onClick={() => setAsked({ what: "decline", user: u })} />
                        </>
                      ) : (
                        <>
                          <Act user={u} name="Reset password" busy={busy} onClick={() => setAsked({ what: "reset", user: u })} />
                          {u.state === "blocked" ? (
                            <Act user={u} name="Unblock" busy={busy} onClick={() => change(u, "unblock")} />
                          ) : (
                            <Act user={u} name="Block" busy={busy} onClick={() => setAsked({ what: "block", user: u })} />
                          )}
                        </>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {page.next && (
            <div>
              <button disabled={busy} onClick={more}>
                Show more users
              </button>
            </div>
          )}
        </>
      )}
      {asked && (
        <Confirm
          title={questions[asked.what].title(asked.user.name)}
          action={questions[asked.what].action}
          onConfirm={confirm}
          onCancel={() => setAsked(null)}
        >
          {questions[asked.what].body(asked.user.name)}
        </Confirm>
      )}
      {temporary && <Temporary {...temporary} onDone={() => setTemporary(null)} />}
    </>
  );
}

function State({ user }: { user: User }) {
  if (user.admin) return <span className="tag">Admin</span>;
  if (user.state === "waiting") return <span className="tag w">Waiting</span>;
  if (user.state === "blocked") return <span className="tag b">Blocked</span>;
  return <span className="tag">Accepted</span>;
}

function Act({ user, name, main, busy, onClick }: { user: User; name: string; main?: boolean; busy: boolean; onClick: () => void }) {
  return (
    <button className={main ? "main" : ""} disabled={busy} aria-label={`${name}: ${user.name}`} onClick={onClick}>
      {name}
    </button>
  );
}

/** The temporary password, shown once. Escape does not close it, so that it
    is not lost by accident. */
function Temporary({ name, password, onDone }: { name: string; password: string; onDone: () => void }) {
  const [copied, setCopied] = useState("");
  const copy = () =>
    navigator.clipboard.writeText(password).then(
      () => setCopied("Copied."),
      () => setCopied("Your browser did not allow copying. Select the password instead."),
    );
  return (
    <Dialog label="Temporary password">
      <h2>New password for {name}</h2>
      <p className="code">{password}</p>
      <p>
        Give this to {name} yourself. It is shown only once. It works for 3 days. {name} must choose a new password after signing in.
      </p>
      <span className="row center">
        {navigator.clipboard && <button onClick={copy}>Copy</button>}
        <button className="main" onClick={onDone}>
          Done
        </button>
      </span>
      <small role="status">{copied}</small>
    </Dialog>
  );
}
