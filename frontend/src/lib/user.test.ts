import { describe, expect, it } from "vitest";
import { isValidUserId } from "./user";

describe("isValidUserId", () => {
  it.each([
    ["0195f4d2-8b1e-7c3a-9f00-000000000001", true],
    ["0195F4D2-8B1E-7C3A-9F00-000000000001", true],
    ["00000000-0000-0000-0000-000000000000", false],
    ["not-a-uuid", false],
    ["", false],
  ])("%s -> %s", (id, ok) => {
    expect(isValidUserId(id)).toBe(ok);
  });
});
