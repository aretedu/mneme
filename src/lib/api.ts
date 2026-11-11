export type Visibility = "private" | "shared" | "public";

export type Deck = {
  id: string;
  userId: string;
  name: string;
  description: string;
  visibility: Visibility;
  shareToken?: string;
  publishedAt: string | null;
  origin: { deckId: string; authorId: string } | null;
  copies: number;
  createdAt: string;
  updatedAt: string;
};

export type CardImage = {
  id?: string;
  url: string;
  width: number;
  height: number;
};

export type DeckInput = {
  name: string;
  description: string;
};

export type Card = {
  id: string;
  userId: string;
  deckId: string;
  title: string;
  content: string;
  createdAt: string;
  updatedAt: string;
  image: CardImage | null;
};

export type CardInput = {
  deckId: string;
  title: string;
  content: string;
};

export type Grade = "again" | "hard" | "good" | "easy";

export type ReviewState = {
  cardId: string;
  new: boolean;
  ease: number;
  intervalDays: number;
  repetitions: number;
  lapses: number;
  dueAt: string | null;
  reviewedAt: string | null;
};

export type QueueItem = {
  id: string;
  deckId: string;
  title: string;
  content: string;
  image: CardImage | null;
  state: ReviewState;
};

export type Queue = {
  due: number;
  new: number;
  newTotal: number;
  cards: QueueItem[];
};

export type DayStats = {
  date: string;
  reviews: number;
  again: number;
  newCards: number;
  matureReviews: number;
  matureAgain: number;
};

export type Stats = {
  today: DayStats;
  retention: number | null;
  days: DayStats[];
};

export type User = {
  id: string;
  displayName: string;
  avatarUrl: string;
  createdAt: string;
};

export type AuthStatus = {
  authenticated: boolean;
  userId?: string;
  expiresAt?: string;
};

export type Author = {
  id: string;
  displayName: string;
  avatarUrl: string;
};

export type RegistryDeck = {
  id: string;
  name: string;
  description: string;
  access: "public" | "shared";
  author: Author | null;
  origin: { deckId: string; author: Author | null } | null;
  cards: number;
  copies: number;
  publishedAt: string | null;
};

export type RegistryCard = {
  id: string;
  title: string;
  content: string;
  image: CardImage | null;
};

export type RegistryDetail = RegistryDeck & {
  cardList: RegistryCard[];
  truncated: boolean;
};

export type TransferFormat = "csv" | "tsv" | "json" | "yaml" | "zip";

export type Imported = {
  deckId: string;
  cards: number;
  created: boolean;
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

export function browserTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
  } catch {
    return "UTC";
  }
}

export function signInUrl(returnTo: string): string {
  return `/auth/google/login?return_to=${encodeURIComponent(returnTo)}`;
}

export function createApi(
  onUnauthorized: () => void = () => {},
  fetchFn: Fetch = (...a) => fetch(...a),
  getTimezone: () => string = browserTimezone,
) {
  async function send<T>(method: string, url: string, body?: unknown, raw?: { data: Blob; type: string }): Promise<T> {
    const headers: Record<string, string> = { "X-Timezone": getTimezone() };
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (raw) headers["Content-Type"] = raw.type;

    let res: Response;
    try {
      res = await fetchFn(url, {
        method,
        headers,
        credentials: "same-origin",
        body: raw ? raw.data : body === undefined ? undefined : JSON.stringify(body),
      });
    } catch {
      throw new ApiError(0, "сервер недоступний");
    }

    if (res.status === 401) onUnauthorized();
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

  const request = <T>(method: string, path: string, body?: unknown) => send<T>(method, `/api${path}`, body);

  const id = encodeURIComponent;

  return {
    auth: {
      status: () => send<AuthStatus>("GET", "/auth/status"),
      logout: () => send<void>("POST", "/auth/logout"),
    },
    users: {
      me: () => request<User>("GET", "/users/me"),
      rename: (displayName: string) => request<User>("PATCH", "/users/me", { displayName }),
      remove: () => request<void>("DELETE", "/users/me"),
    },
    decks: {
      list: async () => (await request<{ decks: Deck[] }>("GET", "/decks")).decks,
      create: (input: DeckInput) => request<Deck>("POST", "/decks", input),
      update: (deckId: string, input: DeckInput) => request<Deck>("PUT", `/decks/${id(deckId)}`, input),
      remove: (deckId: string) => request<void>("DELETE", `/decks/${id(deckId)}`),
      setVisibility: (deckId: string, visibility: Visibility) =>
        request<Deck>("PUT", `/decks/${id(deckId)}/visibility`, { visibility }),
      rotateShareLink: (deckId: string) => request<Deck>("POST", `/decks/${id(deckId)}/share-link`),
      exportUrl: (deckId: string, format: TransferFormat) => `/api/decks/${id(deckId)}/export?format=${format}`,
      importFile: (file: Blob, format: TransferFormat, options: { deckId?: string; name?: string } = {}) => {
        const params = new URLSearchParams({ format });
        if (options.deckId) params.set("deckId", options.deckId);
        if (options.name) params.set("name", options.name);
        return send<Imported>("POST", `/api/decks/import?${params}`, undefined, { data: file, type: "application/octet-stream" });
      },
    },
    cards: {
      list: async (deckId?: string) => {
        const query = deckId ? `?deckId=${id(deckId)}` : "";
        return (await request<{ cards: Card[] }>("GET", `/cards${query}`)).cards;
      },
      create: (input: CardInput) => request<Card>("POST", "/cards", input),
      update: (cardId: string, input: CardInput) => request<Card>("PUT", `/cards/${id(cardId)}`, input),
      remove: (cardId: string) => request<void>("DELETE", `/cards/${id(cardId)}`),
      setImage: (cardId: string, file: Blob) =>
        send<Card>("PUT", `/api/cards/${id(cardId)}/image`, undefined, { data: file, type: file.type || "application/octet-stream" }),
      removeImage: (cardId: string) => request<void>("DELETE", `/cards/${id(cardId)}/image`),
    },
    registry: {
      browse: async (query: string, limit: number, offset: number) => {
        const params = new URLSearchParams({ q: query, limit: String(limit), offset: String(offset) });
        return (await request<{ decks: RegistryDeck[] }>("GET", `/registry/decks?${params}`)).decks;
      },
      deck: (deckId: string) => request<RegistryDetail>("GET", `/registry/decks/${id(deckId)}`),
      shared: (token: string) => request<RegistryDetail>("GET", `/registry/shared/${id(token)}`),
      copy: (deckId: string) => request<{ deckId: string; cards: number }>("POST", `/registry/decks/${id(deckId)}/copy`),
      copyShared: (token: string) =>
        request<{ deckId: string; cards: number }>("POST", `/registry/shared/${id(token)}/copy`),
      authors: async (ids: string[]) => {
        if (ids.length === 0) return [];
        const params = new URLSearchParams();
        ids.forEach((authorId) => params.append("id", authorId));
        return (await request<{ authors: Author[] }>("GET", `/registry/authors?${params}`)).authors;
      },
    },
    review: {
      queue: (deckId: string, limit: number) =>
        request<Queue>("GET", `/review/queue?deckId=${id(deckId)}&limit=${limit}`),
      answer: (cardId: string, grade: Grade) =>
        request<ReviewState>("POST", `/review/cards/${id(cardId)}`, { grade }),
      stats: (deckId: string | null, days: number) => {
        const deck = deckId ? `&deckId=${id(deckId)}` : "";
        return request<Stats>("GET", `/review/stats?days=${days}${deck}`);
      },
    },
  };
}

export type Api = ReturnType<typeof createApi>;
