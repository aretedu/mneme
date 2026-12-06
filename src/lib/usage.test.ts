import { describe, expect, it } from "vitest";
import { exhaustedHint, resetText, usageText } from "./usage";

describe("ai usage", () => {
  const reset = "2026-12-07T00:00:00Z";

  it("names the percent or says it is used up", () => {
    expect(usageText({ percent: 37, exhausted: false, resetsAt: reset })).toBe("ШІ сьогодні: 37%");
    expect(usageText({ percent: 100, exhausted: true, resetsAt: reset })).toBe("ШІ на сьогодні вичерпано");
  });

  it("shows the reset in the reader's time", () => {
    expect(resetText(reset, "Europe/Kyiv")).toBe("оновиться о 02:00");
    expect(resetText(reset, "UTC")).toBe("оновиться о 00:00");
    expect(exhaustedHint({ percent: 100, exhausted: true, resetsAt: reset }, "Europe/Kyiv")).toBe("ШІ на сьогодні вичерпано, оновиться о 02:00");
  });
});
