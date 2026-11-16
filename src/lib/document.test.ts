import { describe, expect, it } from "vitest";
import type { DocumentPlan } from "./api";
import { indentSelection, isEmptyPlan, jsonProblem, planLines } from "./document";

const empty: DocumentPlan = { renamed: false, descriptionChanged: false, created: 0, updated: 0, deleted: [], imagesRemoved: 0, unchanged: 3 };

describe("document helpers", () => {
  it("accepts an object", () => {
    expect(jsonProblem('{"cards":[]}')).toBeNull();
  });

  it("rejects non objects", () => {
    expect(jsonProblem("[]")).toMatch("об'єктом");
    expect(jsonProblem("null")).toMatch("об'єктом");
  });

  it.each([
    ['{\n  "a": 1,\n  "b": }', 3, 8],
    ['{\n  "a": 1,\n}', 3, 1],
    ['{"a": "x\ny"}', 1, 9],
    ['{"a": tru}', 1, 10],
    ['{"a": 1} x', 1, 10],
    ['{"a": [1, 2', 1, 12],
  ])("points at the broken place of %j", (text, line, column) => {
    expect(jsonProblem(text)).toBe(`Помилка JSON у рядку ${line}, позиції ${column}.`);
  });

  it("summarises a plan", () => {
    expect(isEmptyPlan(empty)).toBe(true);
    const plan = { ...empty, renamed: true, created: 2, deleted: [{ id: "x", question: "q" }], imagesRemoved: 1 };
    expect(isEmptyPlan(plan)).toBe(false);
    expect(planLines(plan)).toEqual(["назва колоди зміниться", "нових карток: 2", "видалених карток: 1", "фото прибрано: 1"]);
  });

  it("indents and outdents lines", () => {
    expect(indentSelection("ab", 1, 1, false)).toEqual({ value: "a  b", start: 3, end: 3 });
    expect(indentSelection("a\nb", 0, 3, false)).toEqual({ value: "  a\n  b", start: 2, end: 7 });
    expect(indentSelection("  a\n  b", 2, 7, true)).toEqual({ value: "a\nb", start: 0, end: 3 });
  });
});
