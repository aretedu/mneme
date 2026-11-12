import Lenis from "lenis";
import "lenis/dist/lenis.css";

export function startSmoothScroll(): void {
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  new Lenis({ autoRaf: true, lerp: 0.11, allowNestedScroll: true });
}
