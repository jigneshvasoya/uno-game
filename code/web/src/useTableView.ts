// Everything the server sends on /api/events (ADR-002; DES-005, Two new
// events): the signed-in account, the features that are on, and the table.
// The stream is reopened after signing in or out, so that the server sends
// that player's own view.
import { useCallback, useEffect, useRef, useState } from "react";
import type { Account, Features, View } from "./types";

export interface TableView {
  /** null for a visitor, undefined until the server has said. */
  account: Account | null | undefined;
  /** undefined until the server has said, just after the account. */
  features: Features | undefined;
  view: View | null;
  connected: boolean;
  /** When the latest view arrived, for counting playing time on screen. */
  receivedAt: number;
}

const start: TableView = {
  account: undefined,
  features: undefined,
  view: null,
  connected: false,
  receivedAt: 0,
};

/** How long to wait when the browser itself gives up on the stream: twice as
    long after each failure in a row, so that a refused page does not add to a
    flood (DES-005, Limits against floods). */
const firstRetryMs = 3000;
const lastRetryMs = 30_000;

export function useTableView(): TableView & { setAccount: (a: Account | null) => void } {
  const [live, setLive] = useState(start);
  const [opened, setOpened] = useState(0);
  const retryMs = useRef(firstRetryMs);
  useEffect(() => {
    const events = new EventSource("/api/events");
    let retry: number | undefined;
    const on = (name: string, use: (data: never) => Partial<TableView>) =>
      events.addEventListener(name, (e) => {
        const data = JSON.parse((e as MessageEvent<string>).data) as never;
        setLive((s) => ({ ...s, ...use(data) }));
      });
    on("account", (account: Account | null) => {
      retryMs.current = firstRetryMs;
      return { account };
    });
    on("features", (features: Features) => ({ features }));
    on("view", (view: View) => ({ view, connected: true, receivedAt: Date.now() }));
    events.onerror = () => {
      setLive((s) => ({ ...s, connected: false }));
      // The browser reconnects by itself, except after an error page.
      if (events.readyState === EventSource.CLOSED) {
        window.clearTimeout(retry);
        retry = window.setTimeout(() => setOpened((n) => n + 1), retryMs.current);
        retryMs.current = Math.min(2 * retryMs.current, lastRetryMs);
      }
    };
    return () => {
      window.clearTimeout(retry);
      events.close();
    };
  }, [opened]);
  const setAccount = useCallback((account: Account | null) => {
    setLive((s) => ({ ...s, account }));
    setOpened((n) => n + 1);
  }, []);
  return { ...live, setAccount };
}
