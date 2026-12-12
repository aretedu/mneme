import Lenis from "lenis";
import "lenis/dist/lenis.css";
import { setScrollReset } from "./route";

export function startSmoothScroll(): void {
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  const lenis = new Lenis({ autoRaf: true, lerp: 0.11, allowNestedScroll: true });
  setScrollReset(() => lenis.scrollTo(0, { immediate: true, force: true }));
}
