export type Vec = { x: number; y: number; z: number };
export type Brain = { nodes: Vec[]; edges: [number, number][] };

const GOLDEN = Math.PI * (3 - Math.sqrt(5));

function hemisphere(side: -1 | 1, count: number): Vec[] {
  const nodes: Vec[] = [];
  for (let i = 0; i < count; i++) {
    const y = 1 - (2 * (i + 0.5)) / count;
    const ring = Math.sqrt(1 - y * y);
    const theta = GOLDEN * i;
    const dx = Math.cos(theta) * ring;
    const dz = Math.sin(theta) * ring;
    const folds = 1 + 0.055 * Math.sin(7 * theta + 3 * y) * Math.cos(5 * y + 2 * theta);
    let x = dx * 0.46 * folds;
    let height = y * 0.68 * folds;
    const z = dz * 0.92 * folds;
    if (x * side < -0.06) x = -0.06 * side + (x + 0.06 * side) * 0.25;
    if (height < -0.28) height = -0.28 + (height + 0.28) * 0.55;
    const temporal = height < 0 && z > -0.2 ? 0.05 * (1 - Math.abs(z - 0.3)) : 0;
    nodes.push({ x: x + side * (0.5 + temporal), y: height + 0.04 * z, z });
  }
  return nodes;
}

function nearest(nodes: Vec[], from: number, to: number, links: number): [number, number][] {
  const edges: [number, number][] = [];
  const seen = new Set<string>();
  for (let i = from; i < to; i++) {
    const a = nodes[i]!;
    const close: { j: number; d: number }[] = [];
    for (let j = from; j < to; j++) {
      if (j === i) continue;
      const b = nodes[j]!;
      const d = (a.x - b.x) ** 2 + (a.y - b.y) ** 2 + (a.z - b.z) ** 2;
      close.push({ j, d });
    }
    close.sort((p, q) => p.d - q.d);
    for (const { j } of close.slice(0, links)) {
      const key = i < j ? `${i}-${j}` : `${j}-${i}`;
      if (seen.has(key)) continue;
      seen.add(key);
      edges.push(i < j ? [i, j] : [j, i]);
    }
  }
  return edges;
}

export function buildBrain(perSide = 210, links = 3): Brain {
  const left = hemisphere(-1, perSide);
  const right = hemisphere(1, perSide);
  const nodes = [...left, ...right];
  const edges = [...nearest(nodes, 0, perSide, links), ...nearest(nodes, perSide, perSide * 2, links)];
  const bridges: [number, number][] = [];
  for (let i = 0; i < perSide; i += 9) {
    const a = nodes[i]!;
    if (Math.abs(a.x + 0.5) > 0.12 || a.y < -0.1) continue;
    let best = -1;
    let bestD = Infinity;
    for (let j = perSide; j < perSide * 2; j++) {
      const b = nodes[j]!;
      const d = (a.x - b.x) ** 2 + (a.y - b.y) ** 2 + (a.z - b.z) ** 2;
      if (d < bestD) {
        bestD = d;
        best = j;
      }
    }
    if (best >= 0) bridges.push([i, best]);
  }
  return { nodes, edges: [...edges, ...bridges] };
}

export function rotate(v: Vec, yaw: number, pitch: number): Vec {
  const cy = Math.cos(yaw);
  const sy = Math.sin(yaw);
  const x1 = v.x * cy + v.z * sy;
  const z1 = -v.x * sy + v.z * cy;
  const cp = Math.cos(pitch);
  const sp = Math.sin(pitch);
  return { x: x1, y: v.y * cp - z1 * sp, z: v.y * sp + z1 * cp };
}
