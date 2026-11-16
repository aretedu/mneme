import { describe, expect, it } from "vitest";
import { formatRoute, parseRoute, type Route } from "./route";

const DECK = "0195f4d2-8b1e-7c3a-9f00-0000000000d1";

describe("routes", () => {
  it.each<[string, string, Route]>([
    ["/", "", { page: "decks", folder: null }],
    ["/decks/", "", { page: "decks", folder: null }],
    [`/decks/f/${DECK.toUpperCase()}`, "", { page: "decks", folder: DECK }],
    [`/deck/${DECK}`, "", { page: "deck", deck: DECK, tab: "cards" }],
    [`/deck/${DECK}/review`, "", { page: "deck", deck: DECK, tab: "review" }],
    ["/registry", "?q=%D0%BC%D0%B0", { page: "registry", section: "decks", q: "ма" }],
    ["/registry/characters", "", { page: "registry", section: "characters", q: "" }],
    ["/library/plugins", "", { page: "library", section: "plugins" }],
    ["/shared/abcdefghijklmnopqrstu", "", { page: "shared", token: "abcdefghijklmnopqrstu" }],
    ["/deck/not-an-id", "", { page: "decks", folder: null }],
    ["/anything", "", { page: "decks", folder: null }],
  ])("parses %s%s", (path, search, route) => {
    expect(parseRoute(path, search)).toEqual(route);
  });

  it("formats and parses back", () => {
    const routes: Route[] = [
      { page: "decks", folder: null },
      { page: "decks", folder: DECK },
      { page: "deck", deck: DECK, tab: "cards" },
      { page: "deck", deck: DECK, tab: "stats" },
      { page: "registry", section: "plugins", q: "формула & код" },
      { page: "library", section: "files" },
      { page: "library", section: "characters" },
    ];
    for (const route of routes) {
      const url = new URL(formatRoute(route), "http://x");
      expect(parseRoute(url.pathname, url.search)).toEqual(route);
    }
  });
});
