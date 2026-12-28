// The card theme: shown to everyone at the table, and chosen by the theme
// holder (REQ-010, DES-004, Screens).
import { useState } from "react";
import { api } from "../api";
import { messageFor } from "../messages";
import { themeOf, themes } from "../themes";
import type { View } from "../types";
import { Back, Card } from "./Card";
import { Dialog } from "./Dialog";

const previewCards = ["red-7", "yellow-skip", "wild"];

/** "Cards: Neon Night": a button for the holder, text for everyone else. */
export function ThemeControl({ view }: { view: View }) {
  const [open, setOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const current = themeOf(view.theme);
  const canChange = view.you !== undefined && view.themeHolder === view.you.id;

  const choose = async (id: string) => {
    setBusy(true);
    setError(null);
    try {
      if (id !== current.id) await api.setTheme(id);
      setOpen(false);
    } catch (e) {
      setError(messageFor(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <span className="theme">
      {canChange ? (
        <button className="plain-small" onClick={() => setOpen(true)}>
          Cards: {current.name}
        </button>
      ) : (
        <small>Cards: {current.name}</small>
      )}
      {open && canChange && (
        <ThemePicker current={current.id} busy={busy} error={error} onChoose={choose} onCancel={() => setOpen(false)} />
      )}
    </span>
  );
}

/** Choose the cards: one option per theme with a preview of its cards. */
export function ThemePicker({
  current,
  busy,
  error,
  onChoose,
  onCancel,
}: {
  current: string;
  busy?: boolean;
  error?: string | null;
  onChoose: (id: string) => void;
  onCancel: () => void;
}) {
  const [picked, setPicked] = useState(current);
  return (
    <Dialog label="Choose the cards" onCancel={onCancel}>
      <h2>Choose the cards</h2>
      <fieldset className="themes">
        <legend className="sr-only">Card theme</legend>
        {themes.map((t) => (
          <label key={t.id} className={t.id === picked ? "on" : ""}>
            <input
              type="radio"
              name="theme"
              value={t.id}
              checked={t.id === picked}
              onChange={() => setPicked(t.id)}
            />
            <span className="name">
              {t.name}
              {t.id === current ? <small> (in use)</small> : null}
            </span>
            <span className="preview" aria-hidden="true">
              {previewCards.map((c) => (
                <Card key={c} card={c} theme={t.id} />
              ))}
              <Back theme={t.id} />
            </span>
          </label>
        ))}
      </fieldset>
      <span className="row center">
        <button className="main" disabled={busy} onClick={() => onChoose(picked)}>
          Use these cards
        </button>
        <button onClick={onCancel}>Cancel</button>
      </span>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </Dialog>
  );
}
