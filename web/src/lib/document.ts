import type { DocumentPlan } from "./api";

export function jsonProblem(text: string): string | null {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    const offset = syntaxErrorAt(text);
    const before = text.slice(0, offset);
    const line = before.split("\n").length;
    const column = offset - before.lastIndexOf("\n");
    return `Помилка JSON у рядку ${line}, позиції ${column}.`;
  }
  if (!value || typeof value !== "object" || Array.isArray(value)) return "Документ має бути об'єктом { … }.";
  return null;
}

export function syntaxErrorAt(text: string): number {
  let i = 0;
  const fail = (): never => {
    throw i;
  };
  const space = () => {
    while (i < text.length && " \t\n\r".includes(text[i]!)) i++;
  };
  const literal = (word: string) => {
    for (const ch of word) {
      if (text[i] !== ch) fail();
      i++;
    }
  };
  const string = () => {
    i++;
    while (i < text.length && text[i] !== '"') {
      if (text.charCodeAt(i) < 0x20) fail();
      if (text[i] === "\\") {
        i++;
        if (text[i] === "u") {
          for (let k = 0; k < 4; k++) {
            i++;
            if (!/[0-9a-fA-F]/.test(text[i] ?? "")) fail();
          }
        } else if (!'"\\/bfnrt'.includes(text[i] ?? "x")) fail();
      }
      i++;
    }
    if (text[i] !== '"') fail();
    i++;
  };
  const number = () => {
    const match = /^-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?/.exec(text.slice(i));
    if (!match) fail();
    i += match![0].length;
  };
  const value = (): void => {
    space();
    const ch = text[i];
    if (ch === "{") {
      i++;
      space();
      if (text[i] === "}") {
        i++;
        return;
      }
      for (;;) {
        space();
        if (text[i] !== '"') fail();
        string();
        space();
        if (text[i] !== ":") fail();
        i++;
        value();
        space();
        if (text[i] === ",") {
          i++;
          continue;
        }
        if (text[i] === "}") {
          i++;
          return;
        }
        fail();
      }
    }
    if (ch === "[") {
      i++;
      space();
      if (text[i] === "]") {
        i++;
        return;
      }
      for (;;) {
        value();
        space();
        if (text[i] === ",") {
          i++;
          continue;
        }
        if (text[i] === "]") {
          i++;
          return;
        }
        fail();
      }
    }
    if (ch === '"') return string();
    if (ch === "t") return literal("true");
    if (ch === "f") return literal("false");
    if (ch === "n") return literal("null");
    number();
  };
  try {
    value();
    space();
    if (i < text.length) fail();
  } catch (at) {
    if (typeof at === "number") return Math.min(at, text.length);
    throw at;
  }
  return text.length;
}

export function isEmptyPlan(plan: DocumentPlan): boolean {
  return (
    !plan.renamed &&
    !plan.descriptionChanged &&
    plan.created === 0 &&
    plan.updated === 0 &&
    plan.deleted.length === 0 &&
    plan.imagesRemoved === 0 &&
    plan.imagesAdded === 0
  );
}

export function planLines(plan: DocumentPlan): string[] {
  const lines: string[] = [];
  if (plan.renamed) lines.push("назва набору зміниться");
  if (plan.descriptionChanged) lines.push("опис набору зміниться");
  if (plan.created > 0) lines.push(`доданих карток: ${plan.created}`);
  if (plan.updated > 0) lines.push(`змінених карток: ${plan.updated}`);
  if (plan.deleted.length > 0) lines.push(`видалених карток: ${plan.deleted.length}`);
  if (plan.imagesRemoved > 0) lines.push(`фото прибрано: ${plan.imagesRemoved}`);
  if (plan.imagesAdded > 0) lines.push(`фото додано або замінено: ${plan.imagesAdded}`);
  return lines;
}
