// What the admin pages share.
import type { ReactNode } from "react";
import { Dialog } from "../../components/Dialog";
import type { Account } from "../../types";

export interface PageProps {
  me: Account;
  /** Runs a request and shows its result. When the area has closed, it asks
      for the password and then runs the request again. */
  run: (work: () => Promise<string | void>) => void;
  busy: boolean;
}

export function Confirm({
  title,
  action,
  onConfirm,
  onCancel,
  children,
}: {
  title: string;
  action: string;
  onConfirm: () => void;
  onCancel: () => void;
  children: ReactNode;
}) {
  return (
    <Dialog label={title} onCancel={onCancel}>
      <h2>{title}</h2>
      <p>{children}</p>
      <span className="row center">
        <button className="main" onClick={onConfirm}>
          {action}
        </button>
        <button onClick={onCancel}>Cancel</button>
      </span>
    </Dialog>
  );
}
