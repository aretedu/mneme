import { useMemo, type CSSProperties } from "react";

const CLOUD_COUNT = 24;
const CLOUD_SIZE = 240;
const SIZE_VARIANCE = 0.6;
const PUFFS = 7;
const SPEED = 180;

type Puff = { x: number; y: number; w: number; h: number; rot: number; o: number };

type Cloud = {
  top: number;
  width: number;
  opacity: number;
  duration: number;
  delay: number;
  bob: number;
  puffs: Puff[];
};

function rng(seed: number) {
  let s = seed * 9973 + 1;
  return () => {
    s = (s * 16807) % 2147483647;
    return (s - 1) / 2147483646;
  };
}

export function makeClouds(seed = 7, count = CLOUD_COUNT): Cloud[] {
  const r = rng(seed);
  return Array.from({ length: count }, (_, i) => {
    const width = CLOUD_SIZE * (1 + (r() * 2 - 1) * SIZE_VARIANCE);
    const duration = SPEED * (0.7 + r() * 0.6);
    return {
      top: -10 + ((i + r()) / count) * 105,
      width,
      opacity: 0.35 + r() * 0.4,
      duration,
      delay: -r() * duration,
      bob: 14 + r() * 14,
      puffs: Array.from({ length: PUFFS + Math.round((r() - 0.5) * 4) }, () => {
        const base = 14 + r() * 30;
        return {
          x: 5 + r() * 90,
          y: 15 + r() * 70,
          w: base * (0.7 + r() * 0.9),
          h: base * (0.5 + r() * 0.6),
          rot: r() * 180,
          o: 0.3 + r() * 0.6,
        };
      }),
    };
  });
}

export function Sky() {
  const clouds = useMemo(() => makeClouds(), []);
  return (
    <div className="sky" aria-hidden>
      <div className="sky-glow" />
      {clouds.map((c, i) => (
        <div
          key={i}
          className="cloud"
          style={
            {
              top: `${c.top}vh`,
              width: c.width,
              height: c.width / 2,
              opacity: c.opacity,
              "--w": `${c.width}px`,
              "--dur": `${c.duration}s`,
              "--delay": `${c.delay}s`,
              "--bob-dur": `${c.bob}s`,
            } as CSSProperties
          }
        >
          <div className="cloud-body">
            {c.puffs.map((p, j) => (
              <span
                key={j}
                className="cloud-puff"
                style={{
                  left: `${p.x}%`,
                  top: `${p.y}%`,
                  width: (c.width * p.w * 2) / 100,
                  height: (c.width * p.h * 2) / 100,
                  opacity: p.o,
                  transform: `translate(-50%, -50%) rotate(${p.rot}deg)`,
                }}
              />
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
