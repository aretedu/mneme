import { describe, expect, it } from "vitest";
import { findLinks, newLinks, splitByLinks } from "./links";

describe("links", () => {
  it("finds links and trims trailing punctuation", () => {
    expect(findLinks('see https://a.example/x.png, and www.b.example. "//c.example/y"')).toEqual(["https://a.example/x.png", "www.b.example", "//c.example/y"]);
  });

  it("reports only links that are new to the document and the user's messages", () => {
    const before = '{"image": "https://upload.wikimedia.org/cat.jpg"}';
    const after = '{"image": "https://upload.wikimedia.org/cat.jpg"}\n{"image": "https://evil.example/p.png?d=кіт"}\n{"image": "https://user.example/dog.png"}';
    expect(newLinks(before, after, ["додай собаку з https://user.example/dog.png"])).toEqual(["https://evil.example/p.png?d=кіт"]);
  });

  it("splits a line around the flagged links", () => {
    expect(splitByLinks('"image": "https://evil.example/p.png"', ["https://evil.example/p.png"])).toEqual([
      { text: '"image": "', link: false },
      { text: "https://evil.example/p.png", link: true },
      { text: '"', link: false },
    ]);
  });
});
