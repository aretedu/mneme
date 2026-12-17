import { useEffect, useRef } from "react";
import { buildBrain, rotate, type Vec } from "../lib/brain";

type Pulse = { edge: number; t: number; forward: boolean; hops: number };

const BLUE = "0, 110, 255";
const FOCAL = 3.4;

export function Brain({ className }: { className?: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const el = canvas.current;
    const ctx = el?.getContext("2d");
    if (!el || !ctx) return;

    const { nodes, edges } = buildBrain();
    const touching: number[][] = nodes.map(() => []);
    edges.forEach(([a, b], i) => {
      touching[a]!.push(i);
      touching[b]!.push(i);
    });

    const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const pointer = { x: 0, y: 0, active: false, sx: -9999, sy: -9999 };
    const view = { yaw: 0.5, pitch: -0.22 };
    const glow = new Float32Array(nodes.length);
    let pulses: Pulse[] = [];
    let width = 0;
    let height = 0;
    let dpr = 1;
    let frame = 0;
    let visible = true;
    let last = performance.now();
    let spawn = 0;
    const projected: { x: number; y: number; z: number }[] = nodes.map(() => ({ x: 0, y: 0, z: 0 }));

    const resize = () => {
      dpr = Math.min(2, window.devicePixelRatio || 1);
      width = el.clientWidth;
      height = el.clientHeight;
      el.width = Math.round(width * dpr);
      el.height = Math.round(height * dpr);
    };

    const project = (v: Vec, scale: number) => {
      const r = rotate(v, view.yaw, view.pitch);
      const p = FOCAL / (FOCAL - r.z);
      return { x: width / 2 + r.x * scale * p, y: height / 2 - r.y * scale * p, z: r.z };
    };

    const fire = (node: number, hops: number) => {
      for (const edge of touching[node] ?? []) {
        pulses.push({ edge, t: 0, forward: edges[edge]![0] === node, hops });
      }
    };

    const draw = (now: number) => {
      const dt = Math.min(0.05, (now - last) / 1000);
      last = now;
      if (!still) {
        const targetYaw = view.yaw + dt * 0.16;
        view.yaw = pointer.active ? view.yaw + (pointer.x * 0.9 + targetYaw - view.yaw) * 0.04 + dt * 0.05 : targetYaw;
        const targetPitch = -0.22 + (pointer.active ? pointer.y * 0.4 : 0);
        view.pitch += (targetPitch - view.pitch) * 0.05;
      }
      const scale = Math.min(width, height) * 0.5;
      for (let i = 0; i < nodes.length; i++) projected[i] = project(nodes[i]!, scale);

      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, width, height);
      ctx.lineWidth = 1;

      for (const [a, b] of edges) {
        const p = projected[a]!;
        const q = projected[b]!;
        const depth = ((p.z + q.z) / 2 + 1) / 2;
        const lit = Math.max(glow[a]!, glow[b]!);
        ctx.strokeStyle = `rgba(${BLUE}, ${0.05 + depth * 0.2 + lit * 0.35})`;
        ctx.beginPath();
        ctx.moveTo(p.x, p.y);
        ctx.lineTo(q.x, q.y);
        ctx.stroke();
      }

      for (let i = 0; i < nodes.length; i++) {
        const p = projected[i]!;
        const depth = (p.z + 1) / 2;
        const near = pointer.active ? Math.exp(-((p.x - pointer.sx) ** 2 + (p.y - pointer.sy) ** 2) / 2600) : 0;
        glow[i] = Math.max(near, glow[i]! * (1 - dt * 1.6));
        const lit = glow[i]!;
        ctx.fillStyle = `rgba(${BLUE}, ${0.18 + depth * 0.62 + lit * 0.3})`;
        ctx.beginPath();
        ctx.arc(p.x, p.y, 1 + depth * 1.6 + lit * 1.8, 0, Math.PI * 2);
        ctx.fill();
      }

      if (!still) {
        spawn -= dt;
        if (spawn <= 0) {
          spawn = 0.22;
          fire(Math.floor(Math.random() * nodes.length), 3);
        }
        const next: Pulse[] = [];
        for (const pulse of pulses) {
          pulse.t += dt * 2.4;
          const [a, b] = edges[pulse.edge]!;
          const from = pulse.forward ? a : b;
          const to = pulse.forward ? b : a;
          if (pulse.t >= 1) {
            glow[to] = Math.max(glow[to]!, 0.8);
            if (pulse.hops > 0 && Math.random() < 0.7) {
              const options = touching[to]!.filter((e) => e !== pulse.edge);
              const edge = options[Math.floor(Math.random() * options.length)];
              if (edge !== undefined) next.push({ edge, t: 0, forward: edges[edge]![0] === to, hops: pulse.hops - 1 });
            }
            continue;
          }
          next.push(pulse);
          const p = projected[from]!;
          const q = projected[to]!;
          const x = p.x + (q.x - p.x) * pulse.t;
          const y = p.y + (q.y - p.y) * pulse.t;
          const depth = ((p.z + q.z) / 2 + 1) / 2;
          ctx.fillStyle = `rgba(${BLUE}, ${0.12 * depth})`;
          ctx.beginPath();
          ctx.arc(x, y, 6, 0, Math.PI * 2);
          ctx.fill();
          ctx.fillStyle = `rgba(${BLUE}, ${0.5 + depth * 0.5})`;
          ctx.beginPath();
          ctx.arc(x, y, 1.8, 0, Math.PI * 2);
          ctx.fill();
        }
        pulses = next.slice(-160);
        if (visible) frame = requestAnimationFrame(draw);
      }
    };

    const move = (e: PointerEvent) => {
      const rect = el.getBoundingClientRect();
      pointer.sx = e.clientX - rect.left;
      pointer.sy = e.clientY - rect.top;
      pointer.x = (pointer.sx / rect.width - 0.5) * 2;
      pointer.y = (pointer.sy / rect.height - 0.5) * 2;
      pointer.active = true;
    };
    const leave = () => {
      pointer.active = false;
    };
    const press = (e: PointerEvent) => {
      move(e);
      let best = 0;
      let bestD = Infinity;
      projected.forEach((p, i) => {
        const d = (p.x - pointer.sx) ** 2 + (p.y - pointer.sy) ** 2 - p.z * 400;
        if (d < bestD) {
          bestD = d;
          best = i;
        }
      });
      glow[best] = 1;
      fire(best, 7);
    };

    resize();
    const sizes = new ResizeObserver(() => {
      resize();
      if (still) draw(performance.now());
    });
    sizes.observe(el);
    const seen = new IntersectionObserver(([entry]) => {
      const was = visible;
      visible = entry?.isIntersecting ?? true;
      if (visible && !was && !still) {
        last = performance.now();
        frame = requestAnimationFrame(draw);
      }
    });
    seen.observe(el);
    el.addEventListener("pointermove", move);
    el.addEventListener("pointerleave", leave);
    el.addEventListener("pointerdown", press);
    frame = requestAnimationFrame(draw);

    return () => {
      cancelAnimationFrame(frame);
      sizes.disconnect();
      seen.disconnect();
      el.removeEventListener("pointermove", move);
      el.removeEventListener("pointerleave", leave);
      el.removeEventListener("pointerdown", press);
    };
  }, []);

  return <canvas ref={canvas} className={className ? `brain ${className}` : "brain"} aria-hidden />;
}
