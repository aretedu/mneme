export type Card = {
  id: string;
  userId: string;
  title: string;
  content: string;
  createdAt: string;
  updatedAt: string;
};

export type CardInput = {
  title: string;
  content: string;
};

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

type Fetch = typeof fetch;

export function createApi(getUserId: () => string, fetchFn: Fetch = (...a) => fetch(...a)) {
  async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const headers: Record<string, string> = { "X-User-ID": getUserId() };
    if (body !== undefined) headers["Content-Type"] = "application/json";

    let res: Response;
    try {
      res = await fetchFn(`/api${path}`, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch {
      throw new ApiError(0, "сервер недоступний");
    }

    if (res.status === 204) return undefined as T;

    const data: unknown = await res.json().catch(() => null);
    if (!res.ok) {
      const message =
        data && typeof data === "object" && "error" in data && typeof data.error === "string"
          ? data.error
          : `помилка ${res.status}`;
      throw new ApiError(res.status, message);
    }
    return data as T;
  }

  return {
    list: async () => (await request<{ cards: Card[] }>("GET", "/cards")).cards,
    get: (id: string) => request<Card>("GET", `/cards/${encodeURIComponent(id)}`),
    create: (input: CardInput) => request<Card>("POST", "/cards", input),
    update: (id: string, input: CardInput) =>
      request<Card>("PUT", `/cards/${encodeURIComponent(id)}`, input),
    remove: (id: string) => request<void>("DELETE", `/cards/${encodeURIComponent(id)}`),
  };
}

export type Api = ReturnType<typeof createApi>;
