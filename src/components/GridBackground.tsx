import { useEffect, useRef } from "react";
import { SURFACE, surfacePoint } from "../lib/grid";

const LEVELS = 10;
const LIGHT = { rgb: "30, 36, 39", alpha: 0.11 };
const DARK = { rgb: "227, 231, 233", alpha: 0.12 };

const smoothstep = (a: number, b: number, x: number) => {
  const t = Math.min(1, Math.max(0, (x - a) / (b - a)));
  return t * t * (3 - 2 * t);
};

export function GridBackground() {
  const canvas = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const el = canvas.current;
    const ctx = el?.getContext("2d");
    if (!el || !ctx) return;

    const calm = window.matchMedia("(prefers-reduced-motion: reduce)");
    const dark = window.matchMedia("(prefers-color-scheme: dark)");

    let width = 0;
    let height = 0;
    let cols = 0;
    let rows = 0;
    let xs = new Float32Array(0);
    let ys = new Float32Array(0);
    let shade = new Float32Array(0);

    const resize = () => {
      const ratio = Math.min(window.devicePixelRatio || 1, 2);
      width = window.innerWidth;
      height = window.innerHeight;
      el.width = Math.round(width * ratio);
      el.height = Math.round(height * ratio);
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
      cols = Math.ceil((width * SURFACE.overscan) / SURFACE.cell) + 1;
      rows = Math.ceil((height * SURFACE.overscan * 1.25) / SURFACE.cell) + 1;
      xs = new Float32Array(cols * rows);
      ys = new Float32Array(cols * rows);
      shade = new Float32Array(cols * rows);
    };

    const draw = (time: number) => {
      const x0 = -((cols - 1) * SURFACE.cell) / 2;
      const y0 = -((rows - 1) * SURFACE.cell) / 2;
      for (let r = 0; r < rows; r++) {
        for (let c = 0; c < cols; c++) {
          const i = r * cols + c;
          const p = surfacePoint(x0 + c * SURFACE.cell, y0 + r * SURFACE.cell, time, width, height);
          xs[i] = p.x;
          ys[i] = p.y;
          const near = 0.3 + 0.7 * smoothstep(-SURFACE.amplitude, SURFACE.amplitude, p.depth);
          const ex = (p.x - width / 2) / (width * 0.5);
          const ey = (p.y - height / 2) / (height * 0.5);
          const edge = 1 - smoothstep(0.8, 1.35, Math.hypot(ex * 0.85, ey));
          shade[i] = near * edge;
        }
      }

      const paths = Array.from({ length: LEVELS }, () => new Path2D());
      const segment = (a: number, b: number) => {
        const level = Math.min(LEVELS - 1, Math.floor(((shade[a]! + shade[b]!) / 2) * LEVELS));
        if (level <= 0) return;
        const path = paths[level]!;
        path.moveTo(xs[a]!, ys[a]!);
        path.lineTo(xs[b]!, ys[b]!);
      };
      for (let r = 0; r < rows; r++) {
        for (let c = 0; c < cols; c++) {
          const i = r * cols + c;
          if (c + 1 < cols) segment(i, i + 1);
          if (r + 1 < rows) segment(i, i + cols);
        }
      }

      const colors = dark.matches ? DARK : LIGHT;
      ctx.clearRect(0, 0, width, height);
      ctx.lineWidth = 1;
      for (let level = 1; level < LEVELS; level++) {
        ctx.strokeStyle = `rgba(${colors.rgb}, ${((level + 0.5) / LEVELS) * colors.alpha})`;
        ctx.stroke(paths[level]!);
      }
    };

    let frame = 0;
    const loop = (now: number) => {
      draw(now / 1000);
      frame = requestAnimationFrame(loop);
    };
    const start = () => {
      cancelAnimationFrame(frame);
      if (calm.matches) {
        draw(0);
        return;
      }
      if (!document.hidden) frame = requestAnimationFrame(loop);
    };
    const onResize = () => {
      resize();
      if (calm.matches) draw(0);
    };

    resize();
    start();
    window.addEventListener("resize", onResize);
    document.addEventListener("visibilitychange", start);
    calm.addEventListener("change", start);
    dark.addEventListener("change", start);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("resize", onResize);
      document.removeEventListener("visibilitychange", start);
      calm.removeEventListener("change", start);
      dark.removeEventListener("change", start);
    };
  }, []);

  return <canvas ref={canvas} className="grid-ground" aria-hidden />;
}
