import { describe, expect, it } from "vitest";
import { MAX_ANGLE, drumPose } from "./drum";

describe("drum", () => {
  it("keeps the centre card flat and in place", () => {
    const pose = drumPose(0, 500);
    expect(pose.rotateX).toBeCloseTo(0);
    expect(pose.y).toBeCloseTo(0);
    expect(pose.z).toBeCloseTo(0);
    expect(pose.opacity).toBe(1);
  });

  it("tilts cards below back and pulls them towards the centre", () => {
    const pose = drumPose(300, 500);
    expect(pose.rotateX).toBeLessThan(0);
    expect(pose.y).toBeLessThan(0);
    expect(pose.z).toBeLessThan(0);
    expect(pose.opacity).toBeLessThan(1);
  });

  it("is symmetric above and below", () => {
    const below = drumPose(240, 500);
    const above = drumPose(-240, 500);
    expect(above.rotateX).toBeCloseTo(-below.rotateX);
    expect(above.y).toBeCloseTo(-below.y);
    expect(above.z).toBeCloseTo(below.z);
  });

  it("stops at the back of the drum", () => {
    expect(drumPose(10_000, 500).rotateX).toBeCloseTo((-MAX_ANGLE * 180) / Math.PI);
    expect(drumPose(100, 0)).toEqual({ rotateX: 0, y: 0, z: 0, opacity: 1 });
  });
});
