import { describe, expect, it } from "vitest";
import { diffLines, diffStats, hunks } from "./diff";

const apply = (lines: ReturnType<typeof diffLines>) => lines.filter((l) => l.kind !== "del").map((l) => l.text).join("\n");
const revert = (lines: ReturnType<typeof diffLines>) => lines.filter((l) => l.kind !== "add").map((l) => l.text).join("\n");

describe("diff", () => {
  it("finds no changes in equal texts", () => {
    const lines = diffLines("a\nb", "a\nb");
    expect(diffStats(lines)).toEqual({ added: 0, removed: 0 });
    expect(hunks(lines)).toEqual([]);
  });

  it("marks changed lines with line numbers", () => {
    const lines = diffLines("a\nb\nc", "a\nB\nc\nd");
    expect(lines).toEqual([
      { kind: "same", text: "a", oldLine: 1, newLine: 1 },
      { kind: "del", text: "b", oldLine: 2 },
      { kind: "add", text: "B", newLine: 2 },
      { kind: "same", text: "c", oldLine: 3, newLine: 3 },
      { kind: "add", text: "d", newLine: 4 },
    ]);
  });

  it.each([
    ["", "a\nb"],
    ["a\nb", ""],
    ["x\ny\nz", "z\ny\nx"],
    ["1\n2\n3\n4\n5\n6", "0\n1\n3\n4\n4.5\n6\n7"],
    ['{\n  "a": 1\n}', '{\n  "a": 2,\n  "b": 3\n}'],
  ])("reconstructs both sides of %j -> %j", (before, after) => {
    const lines = diffLines(before, after);
    expect(apply(lines)).toBe(after);
    expect(revert(lines)).toBe(before);
  });

  it("keeps a minimal edit script", () => {
    const before = Array.from({ length: 200 }, (_, i) => `line ${i}`).join("\n");
    const after = before.replace("line 100", "changed");
    expect(diffStats(diffLines(before, after))).toEqual({ added: 1, removed: 1 });
  });

  it("falls back to replacing everything when the texts are too different", () => {
    const before = Array.from({ length: 4000 }, (_, i) => `a${i}`).join("\n");
    const after = Array.from({ length: 4000 }, (_, i) => `b${i}`).join("\n");
    const lines = diffLines(before, after);
    expect(diffStats(lines)).toEqual({ added: 4000, removed: 4000 });
    expect(apply(lines)).toBe(after);
  });

  it("collapses unchanged regions into hunks", () => {
    const before = Array.from({ length: 30 }, (_, i) => `${i}`).join("\n");
    const after = before.replace("\n5\n", "\nfive\n").replace("\n25\n", "\ntwenty five\n");
    const result = hunks(diffLines(before, after), 2);
    expect(result).toHaveLength(2);
    expect(result[0]!.hiddenBefore).toBe(3);
    expect(result[0]!.lines.map((l) => l.text)).toEqual(["3", "4", "5", "five", "6", "7"]);
    expect(result[1]!.hiddenBefore).toBe(15);
  });
});
