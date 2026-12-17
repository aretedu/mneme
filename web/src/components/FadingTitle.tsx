import { useEffect, useRef } from "react";

type Letter = { el: HTMLSpanElement; reviewed: number; halfLife: number; delay: number };

const FLOOR = 0.18;
const REACH = 70;
const SPACING = 2.4;

export function FadingTitle({ text, className }: { text: string; className?: string }) {
  const root = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    const el = root.current;
    if (!el || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const start = performance.now() / 1000;
    const letters: Letter[] = [...el.querySelectorAll<HTMLSpanElement>("[data-letter]")].map((span) => ({
      el: span,
      reviewed: start,
      halfLife: 5 + Math.random() * 9,
      delay: 1.2 + Math.random() * 3,
    }));
    let frame = 0;
    let visible = true;

    const retention = (l: Letter, now: number) => {
      const age = Math.max(0, now - l.reviewed - l.delay);
      return 2 ** (-age / l.halfLife);
    };
    const paint = () => {
      const now = performance.now() / 1000;
      for (const l of letters) {
        const r = retention(l, now);
        l.el.style.opacity = (FLOOR + (1 - FLOOR) * r).toFixed(3);
        l.el.style.filter = r > 0.97 ? "" : `blur(${((1 - r) * 1.6).toFixed(2)}px)`;
      }
      if (visible) frame = requestAnimationFrame(paint);
    };
    const review = (x: number, y: number, reach: number) => {
      const now = performance.now() / 1000;
      for (const l of letters) {
        const box = l.el.getBoundingClientRect();
        const d = Math.hypot(box.left + box.width / 2 - x, box.top + box.height / 2 - y);
        if (d > reach || retention(l, now) > 0.9) continue;
        l.reviewed = now;
        l.delay = 0.6;
        l.halfLife *= SPACING;
        l.el.animate([{ color: "var(--blue)" }, { color: "inherit" }], { duration: 1100, easing: "cubic-bezier(0.2, 0, 0, 1)" });
      }
    };
    const move = (e: PointerEvent) => review(e.clientX, e.clientY, REACH);
    const tap = (e: PointerEvent) => review(e.clientX, e.clientY, e.pointerType === "mouse" ? REACH : Infinity);
    const watch = new IntersectionObserver(([entry]) => {
      const was = visible;
      visible = entry?.isIntersecting ?? true;
      if (visible && !was) frame = requestAnimationFrame(paint);
    });
    watch.observe(el);
    el.addEventListener("pointermove", move);
    el.addEventListener("pointerdown", tap);
    frame = requestAnimationFrame(paint);

    return () => {
      cancelAnimationFrame(frame);
      watch.disconnect();
      el.removeEventListener("pointermove", move);
      el.removeEventListener("pointerdown", tap);
      for (const l of letters) {
        l.el.style.opacity = "";
        l.el.style.filter = "";
      }
    };
  }, [text]);

  const words = text.split(" ");
  return (
    <h1 ref={root} className={className} aria-label={text}>
      {words.map((word, w) => (
        <span key={w} aria-hidden>
          <span className="fading-word">
            {[...word].map((ch, i) => (
              <span key={i} data-letter>
                {ch}
              </span>
            ))}
          </span>
          {w < words.length - 1 ? " " : null}
        </span>
      ))}
    </h1>
  );
}
