// The latest table view from /api/events (ADR-002). Each view replaces the
// last. The stream is reopened when the signed-in player changes, so the
// server sends that player's own view.
import { useEffect, useState } from "react";
import type { View } from "./types";

export interface TableView {
  view: View | null;
  connected: boolean;
  /** When the latest view arrived, for counting playing time on screen. */
  receivedAt: number;
}

export function useTableView(playerKey: number, enabled = true): TableView {
  const [state, setState] = useState<TableView>({ view: null, connected: false, receivedAt: 0 });
  useEffect(() => {
    if (!enabled) return;
    const events = new EventSource("/api/events");
    events.addEventListener("view", (e) => {
      const view = JSON.parse((e as MessageEvent<string>).data) as View;
      setState({ view, connected: true, receivedAt: Date.now() });
    });
    events.onerror = () => setState((s) => ({ ...s, connected: false }));
    return () => events.close();
  }, [playerKey, enabled]);
  return state;
}
