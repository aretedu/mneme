import { describe, expect, it } from "vitest";
import { DEFAULT_DISPLAY, DEFAULT_FONT, FONTS, fontById, parseChoice, stack, step } from "./fonts";

describe("fonts", () => {
  it("has unique ids and at least thirty fonts", () => {
    expect(new Set(FONTS.map((f) => f.id)).size).toBe(FONTS.length);
    expect(FONTS.length).toBeGreaterThanOrEqual(30);
  });

  it("parses stored choices and falls back on unknown ids", () => {
    expect(parseChoice(null)).toEqual({ text: DEFAULT_FONT, display: DEFAULT_DISPLAY });
    expect(parseChoice("{oops")).toEqual({ text: DEFAULT_FONT, display: DEFAULT_DISPLAY });
    expect(parseChoice('{"text":"lora","display":"nope"}')).toEqual({ text: "lora", display: DEFAULT_DISPLAY });
  });

  it("cycles through the list", () => {
    const last = FONTS[FONTS.length - 1]!.id;
    expect(step(FONTS[0]!.id, -1)).toBe(last);
    expect(step(last, 1)).toBe(FONTS[0]!.id);
    expect(step("unknown", 1)).toBe(FONTS[1]!.id);
  });

  it("builds a css stack with a fallback of the same kind", () => {
    expect(stack(fontById("lora"))).toBe('"Lora Variable", Georgia, "Times New Roman", serif');
    expect(fontById("missing").id).toBe(FONTS[0]!.id);
  });
});
