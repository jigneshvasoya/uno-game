// Security: who signed up and in, who failed to, and which games were played,
// newest first (REQ-012-AC18).
import { useCallback, useEffect, useState } from "react";
import { adminApi } from "../../api";
import { shortDate } from "../../format";
import type { SecurityEvent } from "../../types";
import type { PageProps } from "./page";

const texts: Record<string, string> = {
  "sign-up": "Signed up",
  "sign-in": "Signed in",
  "wrong-password": "Entered a wrong password",
  locked: "Locked for 15 minutes after wrong passwords",
  "password-changed": "Changed their password",
  "admin-opened": "Opened the admin area",
  "admin-wrong-password": "Entered a wrong password for the admin area",
  "game-started": "Started a game",
  "game-finished": "Won a game",
  "game-ended": "Game ended without a winner",
};

export function eventText(e: SecurityEvent): string {
  return texts[e.event] ?? e.event;
}

export function SecurityPage({ run, busy }: PageProps) {
  const [list, setList] = useState<SecurityEvent[] | null>(null);
  const [more, setMore] = useState(false);
  const load = useCallback(async (before?: number) => {
    const page = await adminApi.security(before);
    setList((l) => (before ? [...(l ?? []), ...page.events] : page.events));
    setMore(page.more);
  }, []);
  useEffect(() => {
    run(() => load());
  }, [run, load]);
  if (!list) return null;
  return (
    <>
      <p>
        Entries are deleted after 90 days. Accounts that share an address may belong to one person, or to people in the
        same home.
      </p>
      {list.length === 0 ? (
        <p>Nothing has happened yet.</p>
      ) : (
        <table className="log">
          <thead>
            <tr>
              <th>When</th>
              <th>Who</th>
              <th>What</th>
              <th>Address</th>
            </tr>
          </thead>
          <tbody>
            {list.map((e) => (
              <tr key={e.id}>
                <td>{shortDate(e.at)}</td>
                <td>{e.name || "Nobody"}</td>
                <td>{eventText(e)}</td>
                <td>{e.address}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {more && (
        <div>
          <button disabled={busy} onClick={() => run(() => load(list[list.length - 1].id))}>
            Show older entries
          </button>
        </div>
      )}
    </>
  );
}
