// The client's shell: session, the table view, routes, the reconnecting
// banner and screen-reader announcements (DES-003).
import { lazy, Suspense, useCallback, useEffect, useRef, useState } from "react";
import { text } from "./messages";
import { describe, isMyTurn } from "./play";
import { match, RouterProvider, useRouter } from "./router";
import { ChoosePassword, Waiting } from "./screens/Account";
import { Home } from "./screens/Home";
import { ClosedHistory, PastGames, PlayerPage, Results } from "./screens/History";
import { Lobby } from "./screens/Lobby";
import { Table } from "./screens/Table";
import { ThemeContext, themeOf } from "./themes";
import type { View } from "./types";
import { useTableView } from "./useTableView";
import { useSession } from "./useSession";

// Loaded only when an admin opens it (DES-006, Components).
const Admin = lazy(() => import("./screens/admin/Admin"));

export function App() {
  return (
    <RouterProvider>
      <Shell />
    </RouterProvider>
  );
}

/** What to tell a player whose seat has gone, comparing two views. */
export function afterSeat(before: View, now: View, leftOnPurpose: boolean): { go: string; notice: string | null } | null {
  if (!before.you || now.you) return null;
  const name = (id: number) => before.players.find((p) => p.id === id)?.name ?? "Someone";
  if (now.lastGame !== before.lastGame && now.ended?.reason === "won") return { go: `/games/${now.lastGame}`, notice: null };
  if (now.ended?.reason === "ended" && before.state !== "waiting") return { go: "/", notice: text.endedEarly(name(now.ended.by)) };
  if (now.ended?.reason === "admin" && before.state !== "waiting") return { go: "/", notice: text.endedByAdmin };
  if (now.ended?.reason === "expired" && before.state !== "waiting") return { go: "/", notice: text.expired };
  if (before.state === "waiting" && !leftOnPurpose) return { go: "/", notice: text.removed };
  return { go: "/", notice: null };
}

const isAdminPath = (path: string) => path === "/admin" || path.startsWith("/admin/");

function Shell() {
  const { account, setAccount, features, view, connected, receivedAt } = useTableView();
  const { path, navigate } = useRouter();
  const [notice, setNotice] = useState<string | null>(null);
  const [announcement, setAnnouncement] = useState("");
  const previous = useRef<View | null>(null);
  const leaving = useRef(false);
  // Runs before the effect below, so that a view for another account is not
  // compared with the last one.
  const session = useSession(
    account,
    setAccount,
    useCallback((message: string | null) => {
      previous.current = null;
      setNotice(message);
    }, []),
  );
  const me = session.account;

  useEffect(() => {
    const before = previous.current;
    previous.current = view;
    if (!view || !before) return;
    if (view.you && view.lastAction && view.lastAction.at !== before.lastAction?.at) {
      let say = describe(view, view.lastAction);
      if (isMyTurn(view) && !isMyTurn(before)) say += " It's your turn.";
      setAnnouncement(say);
    }
    if (view.you && before.you && view.theme !== before.theme) {
      setAnnouncement(text.themeChanged(themeOf(view.theme).name)); // DES-004, Screens
    }
    const next = afterSeat(before, view, leaving.current);
    if (next) {
      leaving.current = false;
      // The admin area stays open: it may show a temporary password, or say
      // that this admin just ended the game (DES-006, Screens).
      if (!isAdminPath(window.location.pathname)) {
        setNotice(next.notice);
        navigate(next.go);
      }
    }
    if (view.you) setNotice(null);
  }, [view, navigate]);

  // /play is only for a seated player. The view can lag a request by a
  // moment, so wait before sending anyone else home.
  useEffect(() => {
    if (path !== "/play" || !view || view.you) return;
    const t = window.setTimeout(() => navigate("/", true), 2500);
    return () => window.clearTimeout(t);
  }, [path, view, navigate]);

  const needsAccount = path === "/password" || isAdminPath(path);
  const sendHome = !session.loading && needsAccount && !(path === "/password" ? session.canPlay : session.canPlay && me?.admin);
  useEffect(() => {
    if (sendHome) navigate("/", true);
  }, [sendHome, navigate]);

  const isHistory = path === "/games" || !!match("/games/:id", path) || !!match("/players/:id", path);
  let screen;
  let m: Record<string, string> | null;
  if (session.loading || !features || sendHome) {
    screen = (
      <section className="page on">
        <p>Loading...</p>
      </section>
    );
  } else if (me?.mustChoosePassword) {
    screen = <ChoosePassword session={session} account={me} onDone={() => navigate("/")} />;
  } else if (isHistory && !features["public-history"] && !session.canPlay) {
    screen = <ClosedHistory waiting={!!me} />;
  } else if (me && !session.canPlay && !isHistory) {
    screen = <Waiting session={session} features={features} />;
  } else if (path === "/password" && me) {
    screen = (
      <ChoosePassword
        session={session}
        account={me}
        onDone={() => {
          setNotice(text.passwordChanged);
          navigate("/");
        }}
      />
    );
  } else if (needsAccount && me) {
    screen = (
      <Suspense
        fallback={
          <section className="page on">
            <p>Loading...</p>
          </section>
        }
      >
        <Admin path={path} me={me} />
      </Suspense>
    );
  } else if (path === "/play") {
    if (!view?.you) screen = <section className="page on"><p>Loading the table...</p></section>;
    else if (view.state === "waiting") screen = <Lobby view={view} onLeave={() => (leaving.current = true)} />;
    else screen = <Table view={view} receivedAt={receivedAt} connected={connected} />;
  } else if (path === "/games") {
    screen = <PastGames />;
  } else if ((m = match("/games/:id", path))) {
    screen = <Results id={Number(m.id)} me={me?.id} />;
  } else if ((m = match("/players/:id", path))) {
    screen = <PlayerPage id={Number(m.id)} />;
  } else {
    screen = <Home session={session} features={features} view={view} notice={notice} />;
  }

  return (
    <>
      {view && !connected && (
        <div className="banner" role="status">
          {view.you ? text.reconnecting : "Reconnecting..."}
        </div>
      )}
      <ThemeContext.Provider value={themeOf(view?.theme).id}>{screen}</ThemeContext.Provider>
      <div className="sr-only" aria-live="polite" aria-atomic="true">
        {announcement}
      </div>
    </>
  );
}
