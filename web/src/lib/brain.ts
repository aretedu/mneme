export type Vec = { x: number; y: number; z: number };
export type Tri = [number, number, number];
export type Brain = {
  positions: Float32Array;
  folds: Float32Array;
  faces: Uint16Array;
  lifted: Float32Array;
  normals: Float32Array;
  paths: Uint16Array;
  stride: number;
};

type Ellipsoid = { c: Vec; r: Vec; shear: number };
type Graph = { start: Int32Array; list: Int32Array; weight: Float32Array };
type Anchor = { low: number; high: number; fissure: number; front: number; temporal: number; around: number; y: number; side: number };

const DEPTH = 0.042;
const FISSURE = 0.04;
const WAVELENGTH = 0.15;
const LIFT = 0.006;

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));
const smooth = (e0: number, e1: number, v: number) => {
  const t = clamp((v - e0) / (e1 - e0), 0, 1);
  return t * t * (3 - 2 * t);
};
const sub = (a: Vec, b: Vec): Vec => ({ x: a.x - b.x, y: a.y - b.y, z: a.z - b.z });
const cross = (a: Vec, b: Vec): Vec => ({ x: a.y * b.z - a.z * b.y, y: a.z * b.x - a.x * b.z, z: a.x * b.y - a.y * b.x });
const unit = (v: Vec): Vec => {
  const l = Math.hypot(v.x, v.y, v.z) || 1;
  return { x: v.x / l, y: v.y / l, z: v.z / l };
};
const smin = (a: number, b: number, k: number) => {
  const h = Math.max(k - Math.abs(a - b), 0) / k;
  return Math.min(a, b) - h * h * k * 0.25;
};
const smax = (a: number, b: number, k: number) => -smin(-a, -b, k);

export function random(seed: number): () => number {
  let s = seed >>> 0;
  return () => {
    s = (s + 0x6d2b79f5) >>> 0;
    let t = s;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export function icosphere(level: number): { vertices: Vec[]; faces: Tri[]; between: Map<number, number> } {
  const t = (1 + Math.sqrt(5)) / 2;
  const corners: [number, number, number][] = [
    [-1, t, 0],
    [1, t, 0],
    [-1, -t, 0],
    [1, -t, 0],
    [0, -1, t],
    [0, 1, t],
    [0, -1, -t],
    [0, 1, -t],
    [t, 0, -1],
    [t, 0, 1],
    [-t, 0, -1],
    [-t, 0, 1],
  ];
  const vertices: Vec[] = corners.map(([x, y, z]) => unit({ x, y, z }));
  let faces: Tri[] = [
    [0, 11, 5],
    [0, 5, 1],
    [0, 1, 7],
    [0, 7, 10],
    [0, 10, 11],
    [1, 5, 9],
    [5, 11, 4],
    [11, 10, 2],
    [10, 7, 6],
    [7, 1, 8],
    [3, 9, 4],
    [3, 4, 2],
    [3, 2, 6],
    [3, 6, 8],
    [3, 8, 9],
    [4, 9, 5],
    [2, 4, 11],
    [6, 2, 10],
    [8, 6, 7],
    [9, 8, 1],
  ];
  const between = new Map<number, number>();
  for (let i = 0; i < level; i++) {
    const middle = (a: number, b: number) => {
      const key = a < b ? a * 0x100000 + b : b * 0x100000 + a;
      const known = between.get(key);
      if (known !== undefined) return known;
      const p = vertices[a]!;
      const q = vertices[b]!;
      vertices.push(unit({ x: (p.x + q.x) / 2, y: (p.y + q.y) / 2, z: (p.z + q.z) / 2 }));
      between.set(key, vertices.length - 1);
      return vertices.length - 1;
    };
    faces = faces.flatMap(([a, b, c]) => {
      const ab = middle(a, b);
      const bc = middle(b, c);
      const ca = middle(c, a);
      const split: Tri[] = [
        [a, ab, ca],
        [b, bc, ab],
        [c, ca, bc],
        [ab, bc, ca],
      ];
      return split;
    });
  }
  return { vertices, faces, between };
}

const lobe = (c: [number, number, number], r: [number, number, number], shear = 0): Ellipsoid => ({
  c: { x: c[0], y: c[1], z: c[2] },
  r: { x: r[0], y: r[1], z: r[2] },
  shear,
});
const FRONTAL = lobe([0.12, 0.1, 0.42], [0.62, 0.5, 0.58]);
const PARIETAL = lobe([0.14, 0.2, -0.18], [0.68, 0.5, 0.55]);
const OCCIPITAL = lobe([0.1, 0.02, -0.62], [0.55, 0.4, 0.4]);
const TEMPORAL = lobe([0.45, -0.28, 0.02], [0.3, 0.25, 0.56], 0.18);
const CENTRE = { x: 0.38, y: 0.02, z: -0.05 };
const STRETCH = { x: 0.42, y: 0.62, z: 1 };
const SYLVIAN: [[number, number], [number, number]] = [
  [0.42, -0.13],
  [-0.28, 0.17],
];
const CENTRAL: [[number, number], [number, number]] = [
  [-0.08, 0.78],
  [0.14, 0.06],
];

function ellipsoid(x: number, y: number, z: number, e: Ellipsoid): number {
  const qz = z - e.c.z;
  const px = (x - e.c.x) / e.r.x;
  const py = (y - e.c.y + e.shear * qz) / e.r.y;
  const pz = qz / e.r.z;
  const k0 = Math.hypot(px, py, pz);
  const k1 = Math.hypot(px / e.r.x, py / e.r.y, pz / e.r.z);
  return k1 < 1e-9 ? -e.r.y : (k0 * (k0 - 1)) / k1;
}

export function hemisphere(x: number, y: number, z: number): number {
  const frontal = smax(ellipsoid(x, y, z, FRONTAL), -0.16 + 0.15 * (z - 0.3) - y, 0.08);
  let d = smin(frontal, ellipsoid(x, y, z, PARIETAL), 0.25);
  d = smin(d, ellipsoid(x, y, z, OCCIPITAL), 0.2);
  d = smin(d, ellipsoid(x, y, z, TEMPORAL), 0.06);
  return smax(d, 0.02 - x, 0.12);
}

function project(d: Vec): Vec {
  const e = unit({ x: d.x * STRETCH.x, y: d.y * STRETCH.y, z: d.z * STRETCH.z });
  const at = (t: number) => hemisphere(CENTRE.x + e.x * t, CENTRE.y + e.y * t, CENTRE.z + e.z * t);
  let outside = 1.4;
  let t = outside;
  while (t > 0 && at(t) > 0) {
    outside = t;
    t -= 0.04;
  }
  let inside = Math.max(t, 0);
  for (let i = 0; i < 14; i++) {
    const mid = (inside + outside) / 2;
    if (at(mid) > 0) outside = mid;
    else inside = mid;
  }
  const r = (inside + outside) / 2;
  return { x: CENTRE.x + e.x * r, y: CENTRE.y + e.y * r, z: CENTRE.z + e.z * r };
}

function gradient(p: Vec): Vec {
  const h = 0.002;
  return unit({
    x: hemisphere(p.x + h, p.y, p.z) - hemisphere(p.x - h, p.y, p.z),
    y: hemisphere(p.x, p.y + h, p.z) - hemisphere(p.x, p.y - h, p.z),
    z: hemisphere(p.x, p.y, p.z + h) - hemisphere(p.x, p.y, p.z - h),
  });
}

function line(z: number, y: number, [a, b]: [[number, number], [number, number]]) {
  const dz = b[0] - a[0];
  const dy = b[1] - a[1];
  const length = Math.hypot(dz, dy);
  const along = clamp(((z - a[0]) * dz + (y - a[1]) * dy) / (length * length), 0, 1);
  return {
    side: (dz * (y - a[1]) - dy * (z - a[0])) / length,
    dist: Math.hypot(z - (a[0] + dz * along), y - (a[1] + dy * along)),
  };
}

function anchor(b: Vec, n: Vec): Anchor {
  const syl = line(b.z, b.y, SYLVIAN);
  const cen = line(b.z, b.y, CENTRAL);
  const lateral = smooth(0.05, 0.35, n.x);
  const above = smooth(0, 0.05, -syl.side);
  const fissure = Math.exp(-((syl.dist / 0.03) ** 2)) * lateral;
  const central = Math.exp(-((cen.dist / 0.024) ** 2)) * smooth(-0.35, 0, n.x) * smooth(0.02, 0.06, -syl.side);
  return {
    low: Math.max(fissure, central),
    high: smooth(-0.35, -0.7, n.x),
    fissure,
    front: smooth(0.1, 0.35, b.z) * above,
    temporal: (1 - above) * lateral,
    around: Math.exp(-((cen.dist / 0.18) ** 2)) * above,
    y: b.y,
    side: cen.side,
  };
}

function graph(points: Vec[], faces: Tri[]): Graph {
  const near: Set<number>[] = points.map(() => new Set());
  for (const [a, b, c] of faces) {
    near[a]!.add(b).add(c);
    near[b]!.add(a).add(c);
    near[c]!.add(a).add(b);
  }
  const start = new Int32Array(points.length + 1);
  near.forEach((s, i) => {
    start[i + 1] = start[i]! + s.size;
  });
  const list = new Int32Array(start[points.length]!);
  const weight = new Float32Array(list.length);
  near.forEach((s, i) => {
    const p = points[i]!;
    let k = start[i]!;
    let total = 0;
    for (const j of s) {
      const q = points[j]!;
      const w = 1 / Math.max(1e-6, (p.x - q.x) ** 2 + (p.y - q.y) ** 2 + (p.z - q.z) ** 2);
      list[k] = j;
      weight[k] = w;
      total += w;
      k++;
    }
    for (let m = start[i]!; m < k; m++) weight[m] = weight[m]! / total;
  });
  return { start, list, weight };
}

function blur(g: Graph, src: Float32Array, dst: Float32Array) {
  for (let i = 0; i < src.length; i++) {
    let s = 0;
    for (let k = g.start[i]!; k < g.start[i + 1]!; k++) s += g.weight[k]! * src[g.list[k]!]!;
    dst[i] = 0.5 * src[i]! + 0.5 * s;
  }
}

function cortex(g: Graph, anchors: Anchor[], seed: number): Float32Array {
  const n = anchors.length;
  const rnd = random(seed);
  const k = (2 * Math.PI) / WAVELENGTH;
  const phase = rnd() * Math.PI * 2;
  let x = new Float32Array(n);
  anchors.forEach((a, i) => {
    const bias = a.front * Math.sin(k * a.y + phase) + a.temporal * Math.sin(k * a.y + phase * 2) - a.around * Math.cos(k * a.side);
    x[i] = (rnd() * 2 - 1) * 0.8 + 0.25 * bias;
  });
  let a = new Float32Array(n);
  let b = new Float32Array(n);
  const near = new Float32Array(n);
  for (let it = 0; it < 20; it++) {
    a.set(x);
    for (let s = 0; s < 3; s++) {
      blur(g, a, b);
      [a, b] = [b, a];
    }
    near.set(a);
    for (let s = 0; s < 10; s++) {
      blur(g, a, b);
      [a, b] = [b, a];
    }
    let rms = 0;
    for (let i = 0; i < n; i++) rms += (near[i]! - a[i]!) ** 2;
    rms = Math.sqrt(rms / n) || 1;
    const next = new Float32Array(n);
    for (let i = 0; i < n; i++) {
      let v = Math.tanh((2.4 * (near[i]! - a[i]!)) / rms + 0.2);
      v += (-1 - v) * anchors[i]!.low;
      v += (1 - v) * anchors[i]!.high;
      next[i] = v;
    }
    x = next;
  }
  return x;
}

export function buildBrain(level = 5): Brain {
  const sphere = icosphere(level);
  const count = sphere.vertices.length;
  const base = sphere.vertices.map(project);
  const baseNormals = base.map(gradient);
  const g = graph(base, sphere.faces);
  const anchors = base.map((b, i) => anchor(b, baseNormals[i]!));

  const positions = new Float32Array(count * 6);
  const folds = new Float32Array(count * 2);
  const faces = new Uint16Array(sphere.faces.length * 6);
  [1, -1].forEach((side, s) => {
    const pattern = cortex(g, anchors, s ? 2027 : 1741);
    for (let i = 0; i < count; i++) {
      const a = anchors[i]!;
      const h = a.high + (1 - a.high) * (0.5 + 0.5 * Math.tanh(2.6 * (pattern[i]! + 0.5)));
      const disp = DEPTH * (h - 1 + 0.45 * (1 - a.high)) - FISSURE * a.fissure;
      const b = base[i]!;
      const n = baseNormals[i]!;
      const o = (s * count + i) * 3;
      positions[o] = (b.x + n.x * disp) * side;
      positions[o + 1] = b.y + n.y * disp;
      positions[o + 2] = b.z + n.z * disp;
      folds[s * count + i] = h;
    }
    sphere.faces.forEach(([a, b, c], f) => {
      const o = (s * sphere.faces.length + f) * 3;
      faces[o] = a + s * count;
      faces[o + 1] = (s ? c : b) + s * count;
      faces[o + 2] = (s ? b : c) + s * count;
    });
  });

  let minY = Infinity;
  let maxY = -Infinity;
  let minZ = Infinity;
  let maxZ = -Infinity;
  for (let i = 0; i < positions.length; i += 3) {
    minY = Math.min(minY, positions[i + 1]!);
    maxY = Math.max(maxY, positions[i + 1]!);
    minZ = Math.min(minZ, positions[i + 2]!);
    maxZ = Math.max(maxZ, positions[i + 2]!);
  }
  const midY = (minY + maxY) / 2;
  const midZ = (minZ + maxZ) / 2;
  for (let i = 0; i < positions.length; i += 3) {
    positions[i + 1] = positions[i + 1]! - midY;
    positions[i + 2] = positions[i + 2]! - midZ;
  }

  const total = count * 2;
  const vertexNormals = new Float32Array(total * 3);
  for (let f = 0; f < faces.length; f += 3) {
    const [a, b, c] = [faces[f]!, faces[f + 1]!, faces[f + 2]!];
    const at = (v: number): Vec => ({ x: positions[v * 3]!, y: positions[v * 3 + 1]!, z: positions[v * 3 + 2]! });
    const pa = at(a);
    const normal = cross(sub(at(b), pa), sub(at(c), pa));
    for (const v of [a, b, c]) {
      vertexNormals[v * 3] = vertexNormals[v * 3]! + normal.x;
      vertexNormals[v * 3 + 1] = vertexNormals[v * 3 + 1]! + normal.y;
      vertexNormals[v * 3 + 2] = vertexNormals[v * 3 + 2]! + normal.z;
    }
  }

  const lifted = new Float32Array(total * 3);
  for (let v = 0; v < total; v++) {
    const n = unit({ x: vertexNormals[v * 3]!, y: vertexNormals[v * 3 + 1]!, z: vertexNormals[v * 3 + 2]! });
    vertexNormals[v * 3] = n.x;
    vertexNormals[v * 3 + 1] = n.y;
    vertexNormals[v * 3 + 2] = n.z;
    lifted[v * 3] = positions[v * 3]! + n.x * LIFT;
    lifted[v * 3 + 1] = positions[v * 3 + 1]! + n.y * LIFT;
    lifted[v * 3 + 2] = positions[v * 3 + 2]! + n.z * LIFT;
  }

  const netLevel = Math.max(1, level - 2);
  const depth = level - netLevel;
  const key = (a: number, b: number) => (a < b ? a * 0x100000 + b : b * 0x100000 + a);
  const chain = (a: number, b: number, d: number): number[] => {
    if (d === 0) return [a, b];
    const m = sphere.between.get(key(a, b))!;
    return [...chain(a, m, d - 1), ...chain(m, b, d - 1).slice(1)];
  };
  const pairs = new Set<number>();
  for (const [a, b, c] of icosphere(netLevel).faces) for (const k of [key(a, b), key(b, c), key(c, a)]) pairs.add(k);
  const paths: number[] = [];
  for (const k of pairs) {
    const route = chain(Math.floor(k / 0x100000), k % 0x100000, depth);
    if (route.every((v) => anchors[v]!.high > 0.5)) continue;
    for (let s = 0; s < 2; s++) paths.push(...route.map((v) => v + s * count));
  }

  return { positions, folds, faces, lifted, normals: vertexNormals, paths: new Uint16Array(paths), stride: 2 ** depth + 1 };
}
