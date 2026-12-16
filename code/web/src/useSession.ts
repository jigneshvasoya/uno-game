// Who is signed in (DES-003, GET /api/session).
import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "./api";
import type { Player } from "./types";

export interface Session {
  player: Player | null;
  loading: boolean;
  setPlayer: (p: Player | null) => void;
  signOut: () => Promise<void>;
}

export function useSession(): Session {
  const [player, setPlayer] = useState<Player | null>(null);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    api
      .session()
      .then(setPlayer)
      .catch((e) => {
        if (!(e instanceof ApiError) || e.code !== "no_session") console.warn(e);
        setPlayer(null);
      })
      .finally(() => setLoading(false));
  }, []);
  const signOut = useCallback(async () => {
    await api.signOut();
    setPlayer(null);
  }, []);
  return { player, loading, setPlayer, signOut };
}
