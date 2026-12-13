import { describe, expect, it } from "vitest";
import { MAX_DOCUMENT_BYTES, documentFileProblem, imageProblem, shareLink, sharedToken } from "./files";

describe("files", () => {
  it("accepts only json deck files", () => {
    expect(documentFileProblem(new File(["{}"], "deck.json", { type: "" }))).toBeNull();
    expect(documentFileProblem(new File(["{}"], "Deck.JSON", { type: "" }))).toBeNull();
    expect(documentFileProblem(new File(["{}"], "deck", { type: "application/json" }))).toBeNull();
    expect(documentFileProblem(new File(["a,b"], "deck.csv", { type: "text/csv" }))).toMatch(/json/);
    expect(documentFileProblem(new File([new Uint8Array(MAX_DOCUMENT_BYTES + 1)], "big.json"))).toMatch(/2 МБ/);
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
