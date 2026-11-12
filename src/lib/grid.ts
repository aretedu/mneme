const PERM = (() => {
  const p = Array.from({ length: 256 }, (_, i) => i);
  let seed = 1337;
  for (let i = 255; i > 0; i--) {
    seed = (seed * 16807) % 2147483647;
    const j = seed % (i + 1);
    [p[i], p[j]] = [p[j]!, p[i]!];
  }
  return Uint8Array.from([...p, ...p]);
})();

const fade = (t: number) => t * t * t * (t * (t * 6 - 15) + 10);
const lerp = (a: number, b: number, t: number) => a + (b - a) * t;
const corner = (x: number, y: number, z: number) => PERM[PERM[PERM[x]! + y]! + z]! / 255;

export function noise3(x: number, y: number, z: number): number {
  const xi = Math.floor(x);
  const yi = Math.floor(y);
  const zi = Math.floor(z);
  const X = xi & 255;
  const Y = yi & 255;
  const Z = zi & 255;
  const u = fade(x - xi);
  const v = fade(y - yi);
  const w = fade(z - zi);
  return lerp(
    lerp(lerp(corner(X, Y, Z), corner(X + 1, Y, Z), u), lerp(corner(X, Y + 1, Z), corner(X + 1, Y + 1, Z), u), v),
    lerp(
      lerp(corner(X, Y, Z + 1), corner(X + 1, Y, Z + 1), u),
      lerp(corner(X, Y + 1, Z + 1), corner(X + 1, Y + 1, Z + 1), u),
      v,
    ),
    w,
  );
}

export const SURFACE = {
  cell: 26,
  scale: 1 / 520,
  amplitude: 150,
  speed: 0.05,
  swell: 0.32,
  tilt: 0.22,
  focal: 1100,
  distance: 1100,
  overscan: 1.35,
};

export function height(x: number, y: number, time: number): number {
  const s = SURFACE.scale;
  const t = time * SURFACE.speed;
  const broad = noise3(x * s, y * s, t) * 2 - 1;
  const fine = noise3(x * s * 2.1 + 17.3, y * s * 2.1 - 9.1, t * 1.6) * 2 - 1;
  const swell = Math.sin(x * s * 2.4 + y * s * 1.1 + time * SURFACE.swell) * 0.25;
  return SURFACE.amplitude * (broad * 0.7 + fine * 0.3 + swell);
}

export type Projected = { x: number; y: number; depth: number };

export function project(x: number, y: number, z: number, width: number, height: number): Projected {
  const cos = Math.cos(SURFACE.tilt);
  const sin = Math.sin(SURFACE.tilt);
  const ry = y * cos - z * sin;
  const rz = y * sin + z * cos;
  const k = SURFACE.focal / (SURFACE.distance - rz);
  return { x: width / 2 + x * k, y: height / 2 + ry * k, depth: rz };
}

export function surfacePoint(x: number, y: number, time: number, width: number, viewHeight: number): Projected {
  return project(x, y, height(x, y, time), width, viewHeight);
}
