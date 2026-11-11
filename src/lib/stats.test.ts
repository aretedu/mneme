import { describe, expect, it } from "vitest";
import { dayLabel, niceMax, percent, ticks } from "./stats";

describe("stats helpers", () => {
  it.each([
    ["2026-11-03", "3 лис"],
    ["2026-01-31", "31 січ"],
    ["garbage", "garbage"],
  ])("dayLabel(%s) = %s", (date, label) => {
    expect(dayLabel(date)).toBe(label);
  });

  it("formats retention", () => {
    expect(percent(null)).toBe("—");
    expect(percent(0.8666)).toBe("87%");
    expect(percent(1)).toBe("100%");
  });

  it.each([
    [0, 4],
    [1, 1],
    [3, 5],
    [7, 10],
    [18, 20],
    [23, 25],
    [140, 200],
  ])("niceMax(%d) = %d", (value, want) => {
    expect(niceMax(value)).toBe(want);
  });

  it("puts ticks at zero, half and top", () => {
    expect(ticks(18)).toEqual([0, 10, 20]);
  });
});
