import type { AiUsage } from "../lib/api";
import { resetText } from "../lib/usage";
import "../usage.css";

export function AiUsageMeter({ usage }: { usage: AiUsage | null }) {
  if (!usage) return null;
  return (
    <span className={usage.exhausted ? "ai-usage exhausted" : "ai-usage"} title={resetText(usage.resetsAt)}>
      <span className="ai-usage-bar" role="meter" aria-label="ШІ використано сьогодні" aria-valuemin={0} aria-valuemax={100} aria-valuenow={usage.percent}>
        <span className="ai-usage-fill" style={{ width: `${usage.percent}%` }} />
      </span>
      <span className="small ai-usage-value">{usage.exhausted ? "на сьогодні все" : `${usage.percent}%`}</span>
    </span>
  );
}
