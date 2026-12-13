import { describe, expect, it } from "vitest";
import css from "../styles.css?raw";

function rules(selector: string): string[] {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  return [...css.matchAll(new RegExp(`(?:^|\\n)${escaped}\\s*\\{([^}]*)\\}`, "g"))].map((m) => m[1] ?? "");
}

describe("page layout", () => {
  it("keeps the body at least as tall as the viewport so a shorter page never leaves the previous one painted", () => {
    expect(rules("body").some((body) => /min-height:\s*100dvh/.test(body))).toBe(true);
  });
});
