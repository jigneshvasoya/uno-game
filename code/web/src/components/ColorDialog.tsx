import { colorName, colors } from "../cards";
import type { Color } from "../types";
import { ColorShape } from "./ColorShape";
import { Dialog } from "./Dialog";

/**
 * Choose a color (DES-002). onCancel is left out for a starting Wild, which
 * must be answered. warning is shown for a Wild Draw 4 that could be
 * challenged.
 */
export function ColorDialog({
  onChoose,
  onCancel,
  warning,
  busy,
}: {
  onChoose: (c: Color) => void;
  onCancel?: () => void;
  warning?: string;
  busy?: boolean;
}) {
  return (
    <Dialog label="Choose a color" onCancel={onCancel}>
      <h2>Choose a color</h2>
      {warning && <p>{warning}</p>}
      <div className="colors">
        {colors.map((c) => (
          <button key={c} className={`swatch ${c}`} onClick={() => onChoose(c)} disabled={busy}>
            <ColorShape color={c} className="on-swatch" />
            {colorName(c)}
          </button>
        ))}
      </div>
      {onCancel && <button onClick={onCancel}>Cancel</button>}
    </Dialog>
  );
}
