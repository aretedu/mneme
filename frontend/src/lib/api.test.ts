import { describe, expect, it, vi } from "vitest";
import { ApiError, createApi } from "./api";

const USER = "0195f4d2-8b1e-7c3a-9f00-000000000001";

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("createApi", () => {
  it("lists cards with the user header", async () => {
    const fetchFn = vi.fn().mockResolvedValue(json(200, { cards: [{ id: "1" }] }));
    const api = createApi(() => USER, fetchFn);

    const cards = await api.list();

    expect(cards).toEqual([{ id: "1" }]);
    const [url, init] = fetchFn.mock.calls[0]!;
    expect(url).toBe("/api/cards");
    expect(init.method).toBe("GET");
    expect(init.headers["X-User-ID"]).toBe(USER);
    expect(init.headers["Content-Type"]).toBeUndefined();
  });

  it("sends a JSON body on create", async () => {
    const fetchFn = vi.fn().mockResolvedValue(json(201, { id: "1", title: "Q", content: "A" }));
    const api = createApi(() => USER, fetchFn);

    await api.create({ title: "Q", content: "A" });

    const [url, init] = fetchFn.mock.calls[0]!;
    expect(url).toBe("/api/cards");
    expect(init.method).toBe("POST");
    expect(init.headers["Content-Type"]).toBe("application/json");
    expect(JSON.parse(init.body)).toEqual({ title: "Q", content: "A" });
  });

  it("handles 204 on delete", async () => {
    const fetchFn = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
    const api = createApi(() => USER, fetchFn);

    await expect(api.remove("abc")).resolves.toBeUndefined();
    expect(fetchFn.mock.calls[0]![0]).toBe("/api/cards/abc");
  });

  it("surfaces the server error message", async () => {
    const fetchFn = vi.fn().mockResolvedValue(json(422, { error: "title is required" }));
    const api = createApi(() => USER, fetchFn);

    const err = await api.create({ title: "", content: "A" }).catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect((err as ApiError).status).toBe(422);
    expect((err as ApiError).message).toBe("title is required");
  });

  it("falls back when the error body is not JSON", async () => {
    const fetchFn = vi.fn().mockResolvedValue(new Response("boom", { status: 502 }));
    const api = createApi(() => USER, fetchFn);

    await expect(api.list()).rejects.toMatchObject({ status: 502, message: "помилка 502" });
  });

  it("maps network failures to status 0", async () => {
    const fetchFn = vi.fn().mockRejectedValue(new TypeError("Failed to fetch"));
    const api = createApi(() => USER, fetchFn);

    await expect(api.list()).rejects.toMatchObject({ status: 0 });
  });

  it("reads the user id on every request", async () => {
    let user = USER;
    const fetchFn = vi.fn().mockImplementation(() => Promise.resolve(json(200, { cards: [] })));
    const api = createApi(() => user, fetchFn);

    await api.list();
    user = "0195f4d2-8b1e-7c3a-9f00-000000000002";
    await api.list();

    expect(fetchFn.mock.calls[1]![1].headers["X-User-ID"]).toBe(user);
  });
});
