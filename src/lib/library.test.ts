import { describe, expect, it } from "vitest";
import { formatBytes, kindOf, serviceLabel, usageLevel, usageShare } from "./library";

const nbsp = (s: string) => s.replace(/ /g, " ");

describe("library helpers", () => {
  it.each([
    [0, "0 Б"],
    [-5, "0 Б"],
    [826, "826 Б"],
    [1024, "1 КБ"],
    [1536, "1,5 КБ"],
    [134217728, "128 МБ"],
    [1288490189, "1,2 ГБ"],
  ])("formatBytes(%d) = %s", (bytes, text) => {
    expect(nbsp(formatBytes(bytes))).toBe(text);
  });

  it("measures usage", () => {
    expect(usageShare(0, 100)).toBe(0);
    expect(usageShare(50, 100)).toBe(0.5);
    expect(usageShare(150, 100)).toBe(1);
    expect(usageShare(1, 0)).toBe(1);
    expect(usageLevel(10, 100)).toBe("ok");
    expect(usageLevel(90, 100)).toBe("warn");
    expect(usageLevel(100, 100)).toBe("full");
  });

  it("names services and kinds", () => {
    expect(serviceLabel("cards")).toBe("картки");
    expect(serviceLabel("audio")).toBe("озвучка");
    expect(serviceLabel("maps")).toBe("maps");
    expect(kindOf("image/jpeg")).toBe("image");
    expect(kindOf("audio/wav")).toBe("audio");
    expect(kindOf("application/pdf")).toBe("other");
  });
});
