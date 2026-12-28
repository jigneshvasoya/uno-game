// A modal dialog over the table. Focus moves into it, Tab stays inside it,
// and Escape closes it when it can be cancelled (DES-003, Accessibility). It
// starts on the first button, or on a field with autoFocus.
import { useEffect, useRef, type KeyboardEvent, type ReactNode } from "react";

export function Dialog({ label, onCancel, children }: { label: string; onCancel?: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  // Read while rendering, before a field takes the focus.
  const before = useRef(document.activeElement as HTMLElement | null);
  useEffect(() => {
    if (!ref.current?.contains(document.activeElement)) ref.current?.querySelector<HTMLElement>("button:not([disabled])")?.focus();
    return () => before.current?.focus?.();
  }, []);
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === "Escape" && onCancel) {
      e.preventDefault();
      onCancel();
      return;
    }
    if (e.key !== "Tab" || !ref.current) return;
    const items = Array.from(ref.current.querySelectorAll<HTMLElement>("button:not([disabled]), a[href], input"));
    if (items.length === 0) return;
    const first = items[0];
    const last = items[items.length - 1];
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  };
  return (
    <div className="veil">
      <div className="pick" role="dialog" aria-modal="true" aria-label={label} ref={ref} onKeyDown={onKeyDown}>
        {children}
      </div>
    </div>
  );
}
