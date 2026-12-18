import { describe, expect, it, vi } from "vitest";
import { ApiError, createApi, failurePath, signInUrl } from "./api";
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
  const onUnauthorized = vi.fn();
  return { fetchFn, onUnauthorized, api: createApi(onUnauthorized, fetchFn, () => "Europe/Kyiv") };
}

function call(fetchFn: ReturnType<typeof vi.fn>, n = 0) {
  const [url, init] = fetchFn.mock.calls[n]!;
  return { url, method: init.method, headers: init.headers, credentials: init.credentials, body: init.body && JSON.parse(init.body) };
}

describe("createApi", () => {
  it("lists decks with cookies and the timezone, never a user header", async () => {
    const { fetchFn, api } = setup(json(200, { decks: [{ id: DECK }] }));

    expect(await api.decks.list()).toEqual([{ id: DECK }]);
    const req = call(fetchFn);
    expect(req.url).toBe("/api/decks");
    expect(req.method).toBe("GET");
    expect(req.credentials).toBe("same-origin");
    expect(req.headers["X-User-ID"]).toBeUndefined();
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
    await api.review.restore("c1");
    await api.review.saveSettings(DECK, { algorithm: "leitner", retireAfter: 3, retention: 0.9 });

    expect(call(fetchFn, 0)).toMatchObject({ url: `/api/review/queue?deckId=${DECK}&limit=20`, method: "GET" });
    expect(call(fetchFn, 1)).toMatchObject({ url: "/api/review/cards/c1", method: "POST", body: { grade: "hard" } });
    expect(call(fetchFn, 2)).toMatchObject({ url: "/api/review/cards/c1/restore", method: "POST" });
    expect(call(fetchFn, 3)).toMatchObject({ url: `/api/review/settings?deckId=${DECK}`, method: "PUT", body: { algorithm: "leitner", retireAfter: 3, retention: 0.9 } });
  });

  it("drives the saved review session", async () => {
    const { fetchFn, api } = setup(() => json(200, { kind: "due", cards: [] }));

    await api.review.session.get(DECK);
    await api.review.session.answer(DECK, "c1", "hard");
    await api.review.session.undo(DECK);
    await api.review.session.round(DECK);
    await api.review.session.restart(DECK);
    await api.review.session.shuffle(DECK);

    expect(call(fetchFn, 0)).toMatchObject({ url: `/api/review/session?deckId=${DECK}`, method: "GET" });
    expect(call(fetchFn, 1)).toMatchObject({ url: `/api/review/session/answer?deckId=${DECK}`, method: "POST", body: { cardId: "c1", grade: "hard" } });
    expect(call(fetchFn, 2)).toMatchObject({ url: `/api/review/session/undo?deckId=${DECK}`, method: "POST" });
    expect(call(fetchFn, 3)).toMatchObject({ url: `/api/review/session/round?deckId=${DECK}`, method: "POST" });
    expect(call(fetchFn, 4)).toMatchObject({ url: `/api/review/session/restart?deckId=${DECK}`, method: "POST" });
    expect(call(fetchFn, 5)).toMatchObject({ url: `/api/review/session/shuffle?deckId=${DECK}`, method: "POST" });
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
    const api = createApi(() => {}, fetchFn);

    await expect(api.decks.list()).rejects.toMatchObject({ status: 0 });
  });

  it("reports 401 so the app can show sign-in", async () => {
    const { api, onUnauthorized } = setup(json(401, { error: "authentication required" }));

    await expect(api.decks.list()).rejects.toMatchObject({ status: 401 });
    expect(onUnauthorized).toHaveBeenCalledOnce();
  });

  it("talks to the auth endpoints outside /api", async () => {
    const { fetchFn, api } = setup(() => json(200, { authenticated: false }));

    await expect(api.auth.status()).resolves.toEqual({ authenticated: false });
    await api.auth.logout();

    expect(call(fetchFn, 0)).toMatchObject({ url: "/auth/status", method: "GET" });
    expect(call(fetchFn, 1)).toMatchObject({ url: "/auth/logout", method: "POST" });
  });

  it("manages the signed-in user", async () => {
    const { fetchFn, api } = setup(() => json(200, { id: "u" }));

    await api.users.me();
    await api.users.rename("Ada");

    expect(call(fetchFn, 0)).toMatchObject({ url: "/api/users/me", method: "GET" });
    expect(call(fetchFn, 1)).toMatchObject({ url: "/api/users/me", method: "PATCH", body: { displayName: "Ada" } });
  });

  it("uploads raw bodies for images and imports", async () => {
    const { fetchFn, api } = setup(() => json(200, { id: "c" }));
    const image = new Blob(["png"], { type: "image/png" });
    const doc = '{"format":"mneme-deck"}';

    await api.cards.setImage("c1", image);
    await api.decks.importDocument(doc, { name: "Слова", folderId: DECK });
    await api.decks.importDocument(doc);

    const upload = fetchFn.mock.calls[0]!;
    expect(upload[0]).toBe("/api/cards/c1/image");
    expect(upload[1].method).toBe("PUT");
    expect(upload[1].headers["Content-Type"]).toBe("image/png");
    expect(upload[1].body).toBe(image);
    const imported = fetchFn.mock.calls[1]!;
    expect(imported[0]).toBe(`/api/decks/import?folderId=${DECK}&name=%D0%A1%D0%BB%D0%BE%D0%B2%D0%B0`);
    expect(imported[1].headers["Content-Type"]).toBe("application/json");
    expect(imported[1].body).toBe(doc);
    expect(fetchFn.mock.calls[2]![0]).toBe("/api/decks/import");
  });

  it("talks to the registry", async () => {
    const { fetchFn, api } = setup(() => json(200, { decks: [], authors: [] }));

    await api.registry.browse("go deep", 20, 40);
    await api.registry.shared("tok/../x");
    await api.registry.copy(DECK);
    await api.registry.authors(["a", "b"]);
    await api.registry.authors([]);

    expect(call(fetchFn, 0).url).toBe("/api/registry/decks?q=go+deep&limit=20&offset=40");
    expect(call(fetchFn, 1).url).toBe("/api/registry/shared/tok%2F..%2Fx");
    expect(call(fetchFn, 2)).toMatchObject({ url: `/api/registry/decks/${DECK}/copy`, method: "POST" });
    expect(call(fetchFn, 3).url).toBe("/api/registry/authors?id=a&id=b");
    expect(fetchFn).toHaveBeenCalledTimes(4);
  });

  it("changes deck visibility and builds export links", async () => {
    const { fetchFn, api } = setup(() => json(200, { id: DECK }));

    await api.decks.setVisibility(DECK, "shared");
    await api.decks.setAILock(DECK, true);

    expect(call(fetchFn)).toMatchObject({ url: `/api/decks/${DECK}/visibility`, method: "PUT", body: { visibility: "shared" } });
    expect(call(fetchFn, 1)).toMatchObject({ url: `/api/decks/${DECK}/ai-lock`, method: "PUT", body: { locked: true } });
    expect(api.decks.exportUrl(DECK)).toBe(`/api/decks/${DECK}/export`);
  });

  it("builds the sign-in url with a return path", () => {
    expect(signInUrl("/decks?x=1")).toBe("/auth/google/login?return_to=%2Fdecks%3Fx%3D1");
  });

  it("talks to the library", async () => {
    const { fetchFn, api } = setup(() => json(200, []));

    await api.drive.files("size", 21, 40);
    await api.drive.usage();
    await api.drive.remove("f1");

    expect(call(fetchFn, 0).url).toBe("/api/drive/files?sort=size&limit=21&offset=40");
    expect(call(fetchFn, 1).url).toBe("/api/drive/usage");
    expect(call(fetchFn, 2)).toMatchObject({ url: "/api/drive/files/f1", method: "DELETE" });
    expect(api.drive.contentUrl("a/b")).toBe("/api/drive/files/a%2Fb/content");
  });

  it("explains a full library", async () => {
    const { api } = setup(json(507, { error: "your library is full" }));

    await expect(api.cards.setImage("c1", new Blob(["x"], { type: "image/png" }))).rejects.toMatchObject({ status: 507, message: expect.stringContaining("Бібліотека заповнена") });
  });

  it("reads and applies the deck document with its version", async () => {
    const fetchFn = vi
      .fn()
      .mockResolvedValueOnce(new Response('{"cards":[]}', { status: 200, headers: { ETag: '"v1"' } }))
      .mockResolvedValueOnce(json(200, { renamed: true, descriptionChanged: false, created: 0, updated: 0, deleted: [], imagesRemoved: 0, imagesAdded: 0, unchanged: 0 }))
      .mockResolvedValueOnce(json(200, { plan: { renamed: true }, document: { cards: [] }, version: '"v2"' }));
    const api = createApi(vi.fn(), fetchFn, () => "UTC");

    const doc = await api.decks.document(DECK);
    expect(doc).toEqual({ text: '{"cards":[]}', version: '"v1"' });
    await api.decks.planDocument(DECK, { text: '{"x":1}', version: doc.version });
    const applied = await api.decks.applyDocument(DECK, { text: '{"x":1}', version: doc.version });

    const [planUrl, planInit] = fetchFn.mock.calls[1]!;
    expect(planUrl).toBe(`/api/decks/${DECK}/document/plan`);
    expect(planInit.method).toBe("POST");
    expect(planInit.body).toBe('{"x":1}');
    expect(planInit.headers["If-Match"]).toBe('"v1"');
    expect(planInit.headers["Content-Type"]).toBe("application/json");
    expect(fetchFn.mock.calls[2]![1].method).toBe("PUT");
    expect(applied.document).toEqual({ text: '{\n  "cards": []\n}\n', version: '"v2"' });
  });

  it("keeps the server message for a stale document", async () => {
    const { api } = setup(json(412, { error: "the deck changed" }));

    await expect(api.decks.applyDocument(DECK, { text: "{}", version: '"v"' })).rejects.toEqual(new ApiError(412, "the deck changed"));
  });

  it("remembers recent failed calls without ids, queries or chat calls", async () => {
    let clock = new Date("2026-12-01T10:00:00Z");
    const fetchFn = vi
      .fn()
      .mockResolvedValueOnce(json(500, { error: "boom" }))
      .mockRejectedValueOnce(new TypeError("offline"))
      .mockResolvedValueOnce(json(503, { error: "off" }))
      .mockResolvedValueOnce(json(401, {}))
      .mockResolvedValueOnce(json(200, { conversationId: "c", reply: { id: "m", role: "assistant", text: "так", createdAt: "" }, reported: false }));
    const api = createApi(vi.fn(), fetchFn, () => "UTC", () => clock);

    await expect(api.decks.remove(DECK)).rejects.toBeInstanceOf(ApiError);
    await expect(api.registry.authors([DECK])).rejects.toBeInstanceOf(ApiError);
    await expect(api.chat.status()).rejects.toBeInstanceOf(ApiError);
    await expect(api.users.me()).rejects.toBeInstanceOf(ApiError);
    expect(api.chat.recentFailures()).toEqual([
      { method: "DELETE", path: "/api/decks/:id", status: 500, at: "2026-12-01T10:00:00.000Z" },
      { method: "GET", path: expect.not.stringContaining("?"), status: 0, at: "2026-12-01T10:00:00.000Z" },
    ]);

    await api.chat.send({ conversationId: null, text: "привіт", page: { route: "decks" }, clientErrors: api.chat.recentFailures(), appVersion: "dev" });
    const req = call(fetchFn, 4);
    expect(req.url).toBe("/api/assistant/chat");
    expect(req.body.clientErrors).toHaveLength(2);

    clock = new Date("2026-12-01T10:11:00Z");
    expect(api.chat.recentFailures()).toEqual([]);
  });

  it("manages chat conversations", async () => {
    const { fetchFn, api } = setup(() => json(200, { conversations: [{ id: DECK, title: "Птахи", updatedAt: "2026-12-17T09:00:00Z" }], messages: [] }));

    expect(await api.chat.conversations()).toEqual([{ id: DECK, title: "Птахи", updatedAt: "2026-12-17T09:00:00Z" }]);
    await api.chat.create();
    await api.chat.rename(DECK, "Мови");
    expect(await api.chat.messages(DECK)).toEqual([]);
    await api.chat.remove(DECK);
    expect(call(fetchFn, 0)).toMatchObject({ url: "/api/assistant/chat/conversations", method: "GET" });
    expect(call(fetchFn, 1)).toMatchObject({ url: "/api/assistant/chat/conversations", method: "POST" });
    expect(call(fetchFn, 2)).toMatchObject({ url: `/api/assistant/chat/conversations/${DECK}`, method: "PATCH", body: { title: "Мови" } });
    expect(call(fetchFn, 3)).toMatchObject({ url: `/api/assistant/chat/conversations/${DECK}/messages`, method: "GET" });
    expect(call(fetchFn, 4)).toMatchObject({ url: `/api/assistant/chat/conversations/${DECK}`, method: "DELETE" });
  });

  it("strips ids and queries from failure paths", () => {
    expect(failurePath(`/api/decks/${DECK}/document?x=1#y`)).toBe("/api/decks/:id/document");
  });

  it("confirms chat actions and filters reports", async () => {
    const { fetchFn, api } = setup(() => json(200, { reports: [] }));

    await api.chat.decide(DECK, true);
    await api.reports.list("new");
    await api.reports.setStatus(DECK, "fixed");
    expect(call(fetchFn, 0)).toMatchObject({ url: `/api/assistant/chat/actions/${DECK}`, method: "POST", body: { approve: true } });
    expect(call(fetchFn, 1)).toMatchObject({ url: "/api/assistant/reports?status=new", method: "GET" });
    expect(call(fetchFn, 2)).toMatchObject({ url: `/api/assistant/reports/${DECK}`, method: "PATCH", body: { status: "fixed" } });
  });
});
