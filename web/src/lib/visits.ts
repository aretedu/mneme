import { useEffect } from "react";
import { useRoute } from "./route";

const SKIPPED = [/^\/admin(\/|$)/, /^\/auth\//, /^\/billing\/fake-checkout\//];

export type Beacon = { path: string; referrer: string; automated: boolean };

export function shouldTrack(path: string): boolean {
  return path.startsWith("/") && !SKIPPED.some((re) => re.test(path));
}

export function createTracker(send: (beacon: Beacon) => void, referrer: string, automated: boolean) {
  let last: string | null = null;
  return (path: string) => {
    if (path === last) return;
    const first = last === null;
    last = path;
    if (!shouldTrack(path)) return;
    send({ path, referrer: first ? referrer : "", automated });
  };
}

function post(beacon: Beacon) {
  void fetch("/api/visits", {
    method: "POST",
    credentials: "same-origin",
    keepalive: true,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(beacon),
  }).catch(() => undefined);
}

let tracker: ((path: string) => void) | null = null;

export function usePageViews() {
  const route = useRoute();
  useEffect(() => {
    tracker ??= createTracker(post, document.referrer, navigator.webdriver === true);
    tracker(window.location.pathname);
  }, [route]);
}
