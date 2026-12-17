import { describe, expect, it } from "vitest";
import { buildBrain, hemisphere, icosphere, random } from "./brain";

describe("icosphere", () => {
  it("subdivides the icosahedron onto the unit sphere", () => {
    const { vertices, faces } = icosphere(2);
    expect(vertices).toHaveLength(162);
    expect(faces).toHaveLength(320);
    expect(vertices.every((v) => Math.abs(Math.hypot(v.x, v.y, v.z) - 1) < 1e-9)).toBe(true);
  });
});

describe("hemisphere", () => {
  it("is solid inside the right half and empty past the midline", () => {
    expect(hemisphere(0.4, 0.1, 0)).toBeLessThan(0);
    expect(hemisphere(-0.2, 0.1, 0)).toBeGreaterThan(0);
    expect(hemisphere(0.4, 0.1, 1.4)).toBeGreaterThan(0);
  });
});

describe("random", () => {
  it("repeats for the same seed", () => {
    const a = random(7);
    const b = random(7);
    expect([a(), a(), a()]).toEqual([b(), b(), b()]);
  });
});

describe("buildBrain", () => {
  const brain = buildBrain(4);
  const count = brain.positions.length / 3;
  const half = count / 2;

  it("builds two hemispheres on either side of the midline", () => {
    for (let i = 0; i < count; i++) {
      const x = brain.positions[i * 3]!;
      expect(i < half ? x > 0 : x < 0).toBe(true);
    }
    expect(brain.folds.every((h) => h >= 0 && h <= 1)).toBe(true);
  });

  it("closes each hemisphere so every edge borders two faces", () => {
    const uses = new Map<number, number>();
    for (let f = 0; f < brain.faces.length; f += 3) {
      const tri = [brain.faces[f]!, brain.faces[f + 1]!, brain.faces[f + 2]!];
      expect(tri.every((v) => v < count)).toBe(true);
      expect(tri.every((v) => v < half) || tri.every((v) => v >= half)).toBe(true);
      for (let k = 0; k < 3; k++) {
        const a = tri[k]!;
        const b = tri[(k + 1) % 3]!;
        const key = Math.min(a, b) * count + Math.max(a, b);
        uses.set(key, (uses.get(key) ?? 0) + 1);
      }
    }
    expect([...uses.values()].every((n) => n === 2)).toBe(true);
  });

  it("lays the net along mesh edges within one hemisphere", () => {
    const edges = new Set<number>();
    for (let f = 0; f < brain.faces.length; f += 3) {
      for (let k = 0; k < 3; k++) {
        const a = brain.faces[f + k]!;
        const b = brain.faces[f + ((k + 1) % 3)]!;
        edges.add(Math.min(a, b) * count + Math.max(a, b));
      }
    }
    expect(brain.lifted.length).toBe(brain.positions.length);
    expect(brain.normals.length).toBe(brain.positions.length);
    expect(brain.paths.length % brain.stride).toBe(0);
    expect(brain.paths.length / brain.stride).toBeGreaterThan(200);
    for (let p = 0; p < brain.paths.length; p += brain.stride) {
      const route = Array.from(brain.paths.subarray(p, p + brain.stride));
      expect(route.every((v) => v < half) || route.every((v) => v >= half)).toBe(true);
      for (let k = 0; k + 1 < route.length; k++) {
        const a = route[k]!;
        const b = route[k + 1]!;
        expect(edges.has(Math.min(a, b) * count + Math.max(a, b))).toBe(true);
      }
    }
  });

  it("gives the same brain every time", () => {
    const again = buildBrain(4);
    expect(again.positions).toEqual(brain.positions);
    expect(again.paths).toEqual(brain.paths);
  });
});
