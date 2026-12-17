import { describe, expect, it } from "vitest";
import {
  cardsWord,
  chatPage,
  conversationTitle,
  expired,
  loadAsk,
  loadConversation,
  markPrivacySeen,
  pendingQuestion,
  pickConversation,
  privacySeen,
  replaceConversation,
  saveAsk,
  saveConversation,
  upsertConversation,
} from "./chat";

const DECK = "0195f4d2-8b1e-7c3a-9f00-0000000000d1";

describe("chat helpers", () => {
  it("describes the page without personal data", () => {
    expect(chatPage({ page: "deck", deck: DECK, tab: "review" })).toEqual({ route: "deck/review", deckId: DECK });
    expect(chatPage({ page: "registry", section: "plugins", q: "моя приватна фраза" })).toEqual({ route: "registry/plugins" });
    expect(chatPage({ page: "decks", folder: DECK })).toEqual({ route: "decks/folder" });
    expect(chatPage({ page: "shared", token: "secret-token-value-123" })).toEqual({ route: "shared" });
  });

  it("names the card count in Ukrainian", () => {
    expect([1, 2, 4, 5, 11, 12, 14, 21, 22, 25, 101, 111].map(cardsWord)).toEqual([
      "картку", "картки", "картки", "карток", "карток", "карток", "карток", "картку", "картки", "карток", "картку", "карток",
    ]);
  });

  it("asks before deleting and notices expiry", () => {
    const pending = { id: "a", kind: "delete_cards" as const, deck: "Слова", cards: 3, expiresAt: "2026-12-01T10:10:00Z" };
    expect(pendingQuestion(pending)).toBe("Видалити 3 картки з набору «Слова»?");
    expect(pendingQuestion({ ...pending, kind: "delete_deck" })).toBe("Видалити набір «Слова»?");
    expect(expired(pending, new Date("2026-12-01T10:09:59Z"))).toBe(false);
    expect(expired(pending, new Date("2026-12-01T10:10:00Z"))).toBe(true);
  });
});

describe("ask mode", () => {
  it("defaults to guess and keeps a valid choice", () => {
    const store = new Map<string, string>();
    const storage = { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v) };
    expect(loadAsk(storage)).toBe("guess");
    saveAsk("detailed", storage);
    expect(loadAsk(storage)).toBe("detailed");
    store.set("mneme.chat.ask", "never");
    expect(loadAsk(storage)).toBe("guess");
  });

  it("remembers that the privacy note was shown", () => {
    const data = new Map<string, string>();
    const storage = { getItem: (k: string) => data.get(k) ?? null, setItem: (k: string, v: string) => void data.set(k, v) };
    expect(privacySeen(storage)).toBe(false);
    markPrivacySeen(storage);
    expect(privacySeen(storage)).toBe(true);
  });
});

describe("conversations", () => {
  const a = { id: "a", title: "Птахи", updatedAt: "2026-12-17T09:00:00Z" };
  const b = { id: "b", title: "", updatedAt: "2026-12-17T08:00:00Z" };

  it("names an untitled conversation", () => {
    expect(conversationTitle(a)).toBe("Птахи");
    expect(conversationTitle(b)).toBe("нова розмова");
    expect(conversationTitle(undefined)).toBe("нова розмова");
  });

  it("moves a touched conversation to the top and renames in place", () => {
    expect(upsertConversation([a, b], { ...b, title: "Мови" }).map((c) => c.id + c.title)).toEqual(["bМови", "aПтахи"]);
    expect(upsertConversation([a], b).map((c) => c.id)).toEqual(["b", "a"]);
    expect(replaceConversation([a, b], { ...b, title: "Мови" }).map((c) => c.title)).toEqual(["Птахи", "Мови"]);
  });

  it("reopens the remembered conversation or the latest one", () => {
    expect(pickConversation([a, b], "b")).toBe("b");
    expect(pickConversation([a, b], "gone")).toBe("a");
    expect(pickConversation([], "gone")).toBeNull();
  });

  it("remembers the open conversation", () => {
    const data = new Map<string, string>();
    const storage = { getItem: (k: string) => data.get(k) ?? null, setItem: (k: string, v: string) => void data.set(k, v), removeItem: (k: string) => void data.delete(k) };
    expect(loadConversation(storage)).toBeNull();
    saveConversation("a", storage);
    expect(loadConversation(storage)).toBe("a");
    saveConversation(null, storage);
    expect(loadConversation(storage)).toBeNull();
  });
});
