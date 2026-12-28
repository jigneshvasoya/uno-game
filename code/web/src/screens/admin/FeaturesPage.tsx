// Features: one switch for each feature flag (REQ-013-AC1).
import { useCallback, useEffect, useState } from "react";
import { adminApi } from "../../api";
import { dayAndTime } from "../../format";
import type { FeatureState } from "../../types";
import type { PageProps } from "./page";

export function FeaturesPage({ run, busy }: PageProps) {
  const [features, setFeatures] = useState<FeatureState[]>([]);
  const load = useCallback(async () => setFeatures((await adminApi.features()).features), []);
  useEffect(() => {
    run(load);
  }, [run, load]);

  const flip = (f: FeatureState) =>
    run(async () => {
      await adminApi.setFeature(f.id, !f.on);
      await load();
      return `${f.name} is ${f.on ? "off" : "on"} now${f.nextGame ? ", from the next game" : ""}.`;
    });

  return (
    <div>
      {features.map((f) => (
        <div className="flag" key={f.id}>
          <b>{f.name}</b>
          {/* Not disabled while saving, which would lose the focus. */}
          <button
            className={f.on ? "sw on" : "sw"}
            role="switch"
            aria-checked={f.on}
            aria-label={f.name}
            onClick={() => !busy && flip(f)}
          >
            <i aria-hidden="true" />
            {f.on ? "On" : "Off"}
          </button>
          <p>
            {f.description}
            {f.nextGame ? " Applies from the next game." : ""}
          </p>
          <small>
            {f.changedAt ? `Turned ${f.on ? "on" : "off"} by ${f.changedBy}, ${dayAndTime(f.changedAt)}` : "Never changed"}
          </small>
        </div>
      ))}
    </div>
  );
}
