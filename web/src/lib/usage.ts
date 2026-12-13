import { useCallback, useEffect, useState } from "react";
import type { Api, AiUsage } from "./api";

export function resetText(resetsAt: string, timeZone?: string): string {
  const time = new Date(resetsAt).toLocaleTimeString("uk-UA", { hour: "2-digit", minute: "2-digit", timeZone });
  return `оновиться о ${time}`;
}

export function usageText(usage: AiUsage): string {
  return usage.exhausted ? "ШІ на сьогодні вичерпано" : `ШІ сьогодні: ${usage.percent}%`;
}

export function exhaustedHint(usage: AiUsage, timeZone?: string): string {
  return `ШІ на сьогодні вичерпано, ${resetText(usage.resetsAt, timeZone)}`;
}

export function useAiUsage(api: Api, enabled = true) {
  const [usage, setUsage] = useState<AiUsage | null>(null);

  const refresh = useCallback(() => {
    if (!enabled) return;
    api.assistant
      .usage()
      .then(setUsage)
      .catch(() => undefined);
  }, [api, enabled]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return { usage, refresh };
}
