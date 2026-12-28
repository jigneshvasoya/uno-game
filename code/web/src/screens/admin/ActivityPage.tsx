// Activity: what admins did, newest first (REQ-012-AC12).
import { useCallback, useEffect, useState } from "react";
import { adminApi } from "../../api";
import { shortDate } from "../../format";
import type { Activity } from "../../types";
import type { PageProps } from "./page";

const sentences: Record<string, (target: string) => string> = {
  accept: (t) => `Accepted ${t}`,
  decline: (t) => `Declined ${t}`,
  block: (t) => `Blocked ${t}`,
  unblock: (t) => `Unblocked ${t}`,
  "reset-password": (t) => `Reset the password of ${t}`,
  "end-game": (t) => (t ? `Ended the game started by ${t}` : "Ended the game"),
  "feature-on": (t) => `Turned on ${t}`,
  "feature-off": (t) => `Turned off ${t}`,
  "set-admin": (t) => `Made ${t} an admin, or changed their password`,
  "remove-admin": (t) => `Made ${t} an ordinary player`,
};

export function activityText(a: Activity): string {
  return sentences[a.action]?.(a.target) ?? `${a.action} ${a.target}`;
}

export function ActivityPage({ run, busy }: PageProps) {
  const [list, setList] = useState<Activity[] | null>(null);
  const [more, setMore] = useState(false);
  const load = useCallback(async (before?: number) => {
    const page = await adminApi.activity(before);
    setList((l) => (before ? [...(l ?? []), ...page.activity] : page.activity));
    setMore(page.more);
  }, []);
  useEffect(() => {
    run(() => load());
  }, [run, load]);
  if (!list) return null;
  if (list.length === 0) return <p>Nothing has happened yet.</p>;
  return (
    <>
      <table className="log">
        <thead>
          <tr>
            <th>When</th>
            <th>Who</th>
            <th>What</th>
          </tr>
        </thead>
        <tbody>
          {list.map((a) => (
            <tr key={a.id}>
              <td>{shortDate(a.at)}</td>
              <td>{a.actor}</td>
              <td>{activityText(a)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {more && (
        <div>
          <button disabled={busy} onClick={() => run(() => load(list[list.length - 1].id))}>
            Show older activity
          </button>
        </div>
      )}
    </>
  );
}
