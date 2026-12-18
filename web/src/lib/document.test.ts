import { describe, expect, it } from "vitest";
import type { DocumentPlan } from "./api";
import { isEmptyPlan, jsonProblem, planLines } from "./document";

const empty: DocumentPlan = { renamed: false, descriptionChanged: false, created: 0, updated: 0, deleted: [], imagesRemoved: 0, imagesAdded: 0, unchanged: 3 };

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
    expect(planLines(plan)).toEqual(["назва набору зміниться", "доданих карток: 2", "видалених карток: 1", "фото прибрано: 1"]);
    expect(isEmptyPlan({ ...empty, imagesAdded: 1 })).toBe(false);
    expect(planLines({ ...empty, imagesAdded: 2 })).toEqual(["фото додано або замінено: 2"]);
  });
});
