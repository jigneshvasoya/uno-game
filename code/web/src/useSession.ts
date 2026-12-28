// Who is signed in, and what changed about them (DES-005).
import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "./api";
import { text } from "./messages";
import type { Account } from "./types";

export interface Session {
  account: Account | null;
  loading: boolean;
  /** May play: accepted by an admin, with a password they chose. */
  canPlay: boolean;
  /** The PIN or temporary password just typed, so that Choose a password
      need not ask for it again. Kept in memory only. */
  typed: string | null;
  signedIn: (a: Account, typed: string) => void;
  choosePassword: (current: string, next: string) => Promise<void>;
  signOut: () => Promise<void>;
}

export function canPlay(a: Account | null | undefined): boolean {
  return !!a && a.state === "accepted" && !a.mustChoosePassword;
}

/** What to tell someone whose account changed on an open page. */
export function accountNotice(before: Account | null | undefined, now: Account | null | undefined): string | null {
  if (!before || now === undefined) return null;
  if (!now) return before.state === "waiting" ? text.declined : text.signedOut;
  if (now.id === before.id && before.state === "waiting" && now.state === "accepted") return text.accepted;
  return null;
}

const signedOutKey = "signed-out-at";

/** Whether this browser signed out by itself just now, in any of its tabs. */
function signedOutHere(): boolean {
  try {
    return Date.now() - Number(localStorage.getItem(signedOutKey)) < 10_000;
  } catch {
    return false;
  }
}

export function useSession(
  account: Account | null | undefined,
  setAccount: (a: Account | null) => void,
  onChange: (notice: string | null) => void,
): Session {
  const [typed, setTyped] = useState<string | null>(null);
  const previous = useRef(account);
  useEffect(() => {
    const before = previous.current;
    previous.current = account;
    if (account === undefined || before === undefined || (before?.id === account?.id && before?.state === account?.state)) return;
    const onPurpose = !account && signedOutHere();
    onChange(onPurpose ? null : accountNotice(before, account));
  }, [account, onChange]);

  const signedIn = useCallback(
    (a: Account, secret: string) => {
      setTyped(a.mustChoosePassword ? secret : null);
      setAccount(a);
    },
    [setAccount],
  );
  const choosePassword = async (current: string, next: string) => {
    await api.choosePassword(current, next);
    setTyped(null);
    if (account) setAccount({ ...account, mustChoosePassword: false });
  };
  const signOut = useCallback(async () => {
    try {
      localStorage.setItem(signedOutKey, String(Date.now()));
    } catch {
      // Storage is off: other tabs then say that they were signed out.
    }
    await api.signOut();
    setTyped(null);
    setAccount(null);
  }, [setAccount]);
  return { account: account ?? null, loading: account === undefined, canPlay: canPlay(account), typed, signedIn, choosePassword, signOut };
}
