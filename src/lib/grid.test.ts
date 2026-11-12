import { describe, expect, it } from "vitest";
import { SURFACE, height, noise3, project } from "./grid";

describe("noise", () => {
  it("stays in 0..1 and is deterministic", () => {
    for (let i = 0; i < 500; i++) {
      const v = noise3(i * 0.37, i * 0.11, i * 0.05);
      expect(v).toBeGreaterThanOrEqual(0);
      expect(v).toBeLessThanOrEqual(1);
      expect(noise3(i * 0.37, i * 0.11, i * 0.05)).toBe(v);
    }
  });
});

describe("surface", () => {
  it("keeps heights within the amplitude", () => {
    for (let i = 0; i < 300; i++) {
      expect(Math.abs(height((i * 97) % 1900, (i * 53) % 1000, i * 0.7))).toBeLessThanOrEqual(SURFACE.amplitude * 1.25);
    }
  });

  it("moves slowly", () => {
    expect(Math.abs(height(400, 300, 10) - height(400, 300, 10 + 1 / 60))).toBeLessThan(1);
  });

  it("projects the flat centre to the middle of the screen", () => {
    const p = project(0, 0, 0, 1920, 1000);
    expect(p.x).toBeCloseTo(960);
    expect(p.y).toBeCloseTo(500);
  });

  it("brings raised points closer, so they spread further from the centre", () => {
    const flat = project(300, 0, 0, 1920, 1000);
    const raised = project(300, 0, 120, 1920, 1000);
    expect(raised.x).toBeGreaterThan(flat.x);
    expect(raised.depth).toBeGreaterThan(flat.depth);
  });
});
