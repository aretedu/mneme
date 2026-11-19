import { describe, expect, it } from "vitest";
import {
  ACUTE,
  fadeMask,
  firstLetter,
  lineKey,
  needsStress,
  replaceInLine,
  segments,
  stanzasOf,
  strokePath,
  toSpeech,
  vowelIndexes,
  withStress,
  words,
} from "./poetry";

describe("stanzasOf", () => {
  it("splits on blank lines with global line indexes and keys", () => {
    const s = stanzasOf("раз\nдва\n\nтри", ["a", "b"]);
    expect(s).toHaveLength(2);
    expect(s[1]).toEqual({ index: 1, key: "b", lines: [{ index: 2, text: "три" }] });
  });
});

describe("words", () => {
  it("keeps apostrophes, hyphens and stress marks inside words", () => {
    const w = words(`П’ять замо${ACUTE}к-бли${ACUTE}скавка — 12, yes!`);
    expect(w.map((x) => x.text)).toEqual(["П’ять", `замо${ACUTE}к-бли${ACUTE}скавка`, "12", "yes"]);
    expect(w[0]).toMatchObject({ start: 0, end: 5 });
  });

  it("segments a line into words and gaps", () => {
    expect(segments("Ой, ти!").map((s) => [s.text, s.order])).toEqual([
      ["Ой", 0],
      [", ", -1],
      ["ти", 1],
      ["!", -1],
    ]);
  });
});

describe("stress", () => {
  it("finds vowels and sets a stress mark", () => {
    expect(vowelIndexes(`за${ACUTE}мок`)).toEqual([1, 3]);
    expect(withStress(`за${ACUTE}мок`, [3])).toBe(`замо${ACUTE}к`);
    expect(needsStress("замок")).toBe(true);
    expect(needsStress("кіт")).toBe(false);
  });

  it("replaces a word inside a line counting only non-blank lines", () => {
    const text = "Старий замок\n\nна горі";
    expect(replaceInLine(text, 1, 3, 7, `горі${ACUTE}`)).toBe(`Старий замок\n\nна горі${ACUTE}`);
    expect(replaceInLine(text, 0, 7, 12, `за${ACUTE}мок`)).toBe(`Старий за${ACUTE}мок\n\nна горі`);
  });

  it("converts stress marks to plus signs for speech", () => {
    expect(toSpeech(`Стари${ACUTE}й за${ACUTE}мок`)).toBe("Стар+ий з+амок");
  });

  it("builds line keys like the server", () => {
    expect(lineKey(`Реве${ACUTE} та стогне, Дніпр!`)).toBe("реве та стогне дніпр");
  });
});

describe("learning helpers", () => {
  it("hides a stable share of words", () => {
    const a = fadeMask(10, 0.35, "k1");
    expect(a.size).toBe(4);
    expect([...fadeMask(10, 0.35, "k1")]).toEqual([...a]);
    expect(fadeMask(1, 0.1, "x").size).toBe(1);
    expect(fadeMask(0, 0.5, "x").size).toBe(0);
    const b = fadeMask(10, 0.7, "k1");
    expect(b.size).toBe(7);
  });

  it("keeps only the first letter", () => {
    expect(firstLetter(`за${ACUTE}мок`)).toBe("з····");
    expect(firstLetter("п’ять")).toBe("п’···");
  });
});

describe("strokePath", () => {
  it("draws dots and smooth curves", () => {
    expect(strokePath([5, 5])).toBe("M5 5h0.01");
    expect(strokePath([0, 0, 10, 10])).toBe("M0 0 L10 10");
    expect(strokePath([0, 0, 10, 0, 10, 10])).toBe("M0 0 Q10 0 10 5 L10 10");
  });
});
