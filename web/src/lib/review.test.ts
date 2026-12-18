import { describe, expect, it } from "vitest";
import type { ReviewSession } from "./api";
import { gradeForKey, isUndoKey, swipeGrade, pileDepth, sessionProgress } from "./review";

describe("gradeForKey", () => {
  it.each([
    ["1", "again"],
    ["ArrowLeft", "again"],
    ["2", "good"],
    ["3", null],
    ["ArrowDown", null],
    ["ArrowRight", "good"],
    ["Enter", "good"],
    [" ", "good"],
    ["4", null],
    ["a", null],
  ])("%s -> %s", (key, grade) => {
    expect(gradeForKey(key)).toBe(grade);
  });
});

describe("swipeGrade", () => {
  it.each([
    [-200, 400, "again"],
    [200, 400, "good"],
    [-60, 400, null],
    [100, 400, null],
    [80, 200, "good"],
    [-71, 200, null],
  ])("dx %d on width %d -> %s", (dx, width, grade) => {
    expect(swipeGrade(dx, width)).toBe(grade);
  });
});

describe("progress", () => {
  const view = (reviewed: number, due: number, fresh: number, repeats: number): ReviewSession => ({
    kind: "due",
    due,
    new: fresh,
    repeats,
    reviewed,
    waiting: 0,
    canUndo: false,
    cards: [],
  });

  it("is the answered share of the session, repeats included", () => {
    expect(sessionProgress(view(0, 3, 1, 0))).toBe(0);
    expect(sessionProgress(view(1, 2, 1, 0))).toBe(0.25);
    expect(sessionProgress(view(2, 0, 0, 2))).toBe(0.5);
    expect(sessionProgress(view(0, 0, 0, 0))).toBe(0);
  });

  it("draws at most three cards behind the current one", () => {
    expect([0, 1, 2, 4, 40].map(pileDepth)).toEqual([0, 0, 1, 3, 3]);
  });
});

describe("isUndoKey", () => {
  it.each([
    [{ key: "Backspace", ctrlKey: false, metaKey: false }, true],
    [{ key: "z", ctrlKey: true, metaKey: false }, true],
    [{ key: "я", ctrlKey: false, metaKey: true }, true],
    [{ key: "z", ctrlKey: false, metaKey: false }, false],
    [{ key: "Backspace", ctrlKey: true, metaKey: false }, false],
  ])("%o -> %s", (e, undo) => {
    expect(isUndoKey(e)).toBe(undo);
  });
});
