import { describe, expect, it } from "vitest";
import { formatRoute, parseRoute, type Route } from "./route";

const DECK = "0195f4d2-8b1e-7c3a-9f00-0000000000d1";

describe("routes", () => {
  it.each<[string, string, Route]>([
    ["/", "", { page: "home" }],
    ["/decks/", "", { page: "decks", folder: null }],
    [`/decks/f/${DECK.toUpperCase()}`, "", { page: "decks", folder: DECK }],
    [`/deck/${DECK}`, "", { page: "deck", deck: DECK, tab: "cards" }],
    [`/deck/${DECK}/review`, "", { page: "deck", deck: DECK, tab: "review" }],
    ["/registry", "?q=%D0%BC%D0%B0", { page: "registry", section: "decks", q: "ма" }],
    ["/registry/characters", "", { page: "registry", section: "characters", q: "" }],
    ["/library/plugins", "", { page: "library", section: "plugins" }],
    ["/shared/abcdefghijklmnopqrstu", "", { page: "shared", token: "abcdefghijklmnopqrstu" }],
    ["/deck/not-an-id", "", { page: "home" }],
    ["/anything", "", { page: "home" }],
    ["/agents", "", { page: "agents" }],
    ["/assistant", "", { page: "assistant" }],
    ["/reports", `?id=${DECK.toUpperCase()}`, { page: "reports", id: DECK }],
    ["/reports", "?id=nope", { page: "reports", id: null }],
    ["/connect/X7KUTGIQJIQLJYWHTPCYPYGKCR", "", { page: "connect", request: "X7KUTGIQJIQLJYWHTPCYPYGKCR", error: null }],
    ["/connect", "?error=invalid_client&error_description=unknown%20client_id", { page: "connect", request: null, error: "unknown client_id" }],
    ["/connect/short", "", { page: "home" }],
    ["/billing", "", { page: "billing", checkout: null }],
    ["/billing", `?checkout=${DECK.toUpperCase()}`, { page: "billing", checkout: DECK }],
    ["/billing", "?checkout=nope", { page: "billing", checkout: null }],
    [`/billing/fake-checkout/${DECK}`, "", { page: "fake-checkout", checkout: DECK }],
    ["/billing/fake-checkout/nope", "", { page: "home" }],
  ])("parses %s%s", (path, search, route) => {
    expect(parseRoute(path, search)).toEqual(route);
  });

  it("formats and parses back", () => {
    const routes: Route[] = [
      { page: "home" },
      { page: "decks", folder: null },
      { page: "decks", folder: DECK },
      { page: "deck", deck: DECK, tab: "cards" },
      { page: "deck", deck: DECK, tab: "stats" },
      { page: "registry", section: "plugins", q: "формула & код" },
      { page: "library", section: "files" },
      { page: "library", section: "characters" },
      { page: "agents" },
      { page: "assistant" },
      { page: "reports", id: null },
      { page: "reports", id: DECK },
      { page: "connect", request: "X7KUTGIQJIQLJYWHTPCYPYGKCR", error: null },
      { page: "billing", checkout: null },
      { page: "billing", checkout: DECK },
      { page: "fake-checkout", checkout: DECK },
    ];
    for (const route of routes) {
      const url = new URL(formatRoute(route), "http://x");
      expect(parseRoute(url.pathname, url.search)).toEqual(route);
    }
  });
});

describe("poem routes", () => {
  const id = "0190aaaa-0000-7000-8000-000000000001";
  it("round-trips poem pages", () => {
    const routes = [
      { page: "poems", folder: null },
      { page: "poems", folder: id },
      { page: "poem", poem: id, tab: "text" },
      { page: "poem", poem: id, tab: "learn" },
      { page: "poem", poem: id, tab: "pictures" },
      { page: "poem", poem: id, tab: "audio" },
      { page: "poem-new", folder: null },
      { page: "poem-new", folder: id },
      { page: "poem-edit", poem: id },
    ] as const;
    for (const route of routes) {
      const url = new URL(formatRoute(route), "http://x");
      expect(parseRoute(url.pathname, url.search)).toEqual(route);
    }
  });

  it("ignores a bad folder in the new poem link", () => {
    expect(parseRoute("/poems/new", "?folder=../x")).toEqual({ page: "poem-new", folder: null });
  });
});
