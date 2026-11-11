import { describe, expect, it } from "vitest";
import type { Deck } from "./api";
import { pickDeck } from "./decks";

const deck = (id: string): Deck => ({
  id,
  userId: "u",
  name: id,
  description: "",
  visibility: "private",
  publishedAt: null,
  origin: null,
  copies: 0,
  createdAt: "",
  updatedAt: "",
});

describe("pickDeck", () => {
  it("keeps the preferred deck when it still exists", () => {
    expect(pickDeck([deck("a"), deck("b")], "b")).toBe("b");
  });

  it("falls back to the first deck", () => {
    expect(pickDeck([deck("a"), deck("b")], "gone")).toBe("a");
    expect(pickDeck([deck("a")], null)).toBe("a");
  });

  it("returns null without decks", () => {
    expect(pickDeck([], "a")).toBeNull();
  });
});
