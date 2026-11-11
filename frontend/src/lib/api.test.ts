import { describe, expect, it, vi } from "vitest";
import { ApiError, createApi } from "./api";

const USER = "0195f4d2-8b1e-7c3a-9f00-000000000001";
const DECK = "0195f4d2-8b1e-7c3a-9f00-0000000000d1";

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function setup(response: Response | (() => Response)) {
  const fetchFn = vi.fn().mockImplementation(() =>
    Promise.resolve(typeof response === "function" ? response() : response),
  );
  return { fetchFn, api: createApi(() => USER, fetchFn, () => "Europe/Kyiv") };
}

function call(fetchFn: ReturnType<typeof vi.fn>, n = 0) {
  const [url, init] = fetchFn.mock.calls[n]!;
  return { url, method: init.method, headers: init.headers, body: init.body && JSON.parse(init.body) };
}

describe("createApi", () => {
  it("lists decks with the user header", async () => {
    const { fetchFn, api } = setup(json(200, { decks: [{ id: DECK }] }));

    expect(await api.decks.list()).toEqual([{ id: DECK }]);
    const req = call(fetchFn);
    expect(req.url).toBe("/api/decks");
    expect(req.method).toBe("GET");
    expect(req.headers["X-User-ID"]).toBe(USER);
    expect(req.headers["X-Timezone"]).toBe("Europe/Kyiv");
    expect(req.headers["Content-Type"]).toBeUndefined();
  });

  it("creates, renames and deletes decks", async () => {
    const { fetchFn, api } = setup(() => json(200, { id: DECK }));

    await api.decks.create({ name: "Go", description: "" });
    await api.decks.update(DECK, { name: "Rust", description: "x" });

    expect(call(fetchFn, 0)).toMatchObject({ url: "/api/decks", method: "POST", body: { name: "Go", description: "" } });
    expect(call(fetchFn, 1)).toMatchObject({ url: `/api/decks/${DECK}`, method: "PUT", body: { name: "Rust", description: "x" } });
  });

  it("lists cards of a deck or all cards", async () => {
    const { fetchFn, api } = setup(() => json(200, { cards: [] }));

    await api.cards.list(DECK);
    await api.cards.list();

    expect(call(fetchFn, 0).url).toBe(`/api/cards?deckId=${DECK}`);
    expect(call(fetchFn, 1).url).toBe("/api/cards");
  });

  it("sends the deck with a card", async () => {
    const { fetchFn, api } = setup(json(201, { id: "1" }));

    await api.cards.create({ deckId: DECK, title: "Q", content: "A" });

    const req = call(fetchFn);
    expect(req).toMatchObject({ url: "/api/cards", method: "POST", body: { deckId: DECK, title: "Q", content: "A" } });
    expect(req.headers["Content-Type"]).toBe("application/json");
  });

  it("handles 204 on delete", async () => {
    const { fetchFn, api } = setup(() => new Response(null, { status: 204 }));

    await expect(api.cards.remove("abc")).resolves.toBeUndefined();
    await expect(api.decks.remove(DECK)).resolves.toBeUndefined();
    expect(call(fetchFn, 0)).toMatchObject({ url: "/api/cards/abc", method: "DELETE" });
    expect(call(fetchFn, 1)).toMatchObject({ url: `/api/decks/${DECK}`, method: "DELETE" });
  });

  it("fetches the review queue and posts grades", async () => {
    const { fetchFn, api } = setup(() => json(200, { due: 0, new: 0, cards: [] }));

    await api.review.queue(DECK, 20);
    await api.review.answer("c1", "hard");

    expect(call(fetchFn, 0)).toMatchObject({ url: `/api/review/queue?deckId=${DECK}&limit=20`, method: "GET" });
    expect(call(fetchFn, 1)).toMatchObject({ url: "/api/review/cards/c1", method: "POST", body: { grade: "hard" } });
  });

  it("fetches stats for a deck or for everything", async () => {
    const { fetchFn, api } = setup(() => json(200, { today: {}, retention: null, days: [] }));

    await api.review.stats(DECK, 30);
    await api.review.stats(null, 7);

    expect(call(fetchFn, 0).url).toBe(`/api/review/stats?days=30&deckId=${DECK}`);
    expect(call(fetchFn, 1).url).toBe("/api/review/stats?days=7");
  });

  it("encodes path segments", async () => {
    const { fetchFn, api } = setup(json(200, {}));

    await api.cards.update("a/b", { deckId: DECK, title: "Q", content: "A" });

    expect(call(fetchFn).url).toBe("/api/cards/a%2Fb");
  });

  it("surfaces the server error message", async () => {
    const { api } = setup(json(422, { error: "deck not found" }));

    const err = await api.cards.create({ deckId: DECK, title: "Q", content: "A" }).catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 422, message: "deck not found" });
  });

  it("falls back when the error body is not JSON", async () => {
    const { api } = setup(new Response("boom", { status: 502 }));

    await expect(api.decks.list()).rejects.toMatchObject({ status: 502, message: "помилка 502" });
  });

  it("maps network failures to status 0", async () => {
    const fetchFn = vi.fn().mockRejectedValue(new TypeError("Failed to fetch"));
    const api = createApi(() => USER, fetchFn);

    await expect(api.decks.list()).rejects.toMatchObject({ status: 0 });
  });

  it("reads the user id on every request", async () => {
    let user = USER;
    const fetchFn = vi.fn().mockImplementation(() => Promise.resolve(json(200, { decks: [] })));
    const api = createApi(() => user, fetchFn);

    await api.decks.list();
    user = "0195f4d2-8b1e-7c3a-9f00-000000000002";
    await api.decks.list();

    expect(call(fetchFn, 1).headers["X-User-ID"]).toBe(user);
  });
});
