import { describe, expect, it } from "vitest";
import { baseName, formatOf, imageProblem, shareLink, sharedToken } from "./files";

describe("files", () => {
  it.each([
    ["deck.csv", "csv"],
    ["Deck.TSV", "tsv"],
    ["notes.txt", "tsv"],
    ["a.b.json", "json"],
    ["x.yml", "yaml"],
    ["export.zip", "zip"],
    ["virus.exe", null],
    ["noext", null],
  ])("formatOf(%s) = %s", (name, format) => {
    expect(formatOf(name)).toBe(format);
  });

  it("derives a deck name from a file name", () => {
    expect(baseName("english_b2-verbs.csv")).toBe("english b2 verbs");
    expect(baseName(".hidden")).toBe(".hidden");
  });

  it("checks images before upload", () => {
    expect(imageProblem(new File(["x"], "a.svg", { type: "image/svg+xml" }))).toMatch(/JPEG/);
    expect(imageProblem(new File(["x"], "a.png", { type: "image/png" }))).toBeNull();
  });

  it("reads share tokens only from well-formed paths", () => {
    expect(sharedToken("/shared/ABCDEFGHIJKLMNOPQRSTUVWXYZ")).toBe("ABCDEFGHIJKLMNOPQRSTUVWXYZ");
    expect(sharedToken("/shared/short")).toBeNull();
    expect(sharedToken("/shared/../../etc/passwd")).toBeNull();
    expect(sharedToken("/decks")).toBeNull();
    expect(shareLink("http://localhost", "TOKEN")).toBe("http://localhost/shared/TOKEN");
  });
});
