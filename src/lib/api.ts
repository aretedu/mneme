export type Deck = {
  id: string;
  userId: string;
  name: string;
  description: string;
  createdAt: string;
  updatedAt: string;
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

export function createApi(
  getUserId: () => string,
  fetchFn: Fetch = (...a) => fetch(...a),
  getTimezone: () => string = browserTimezone,
) {
  async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const headers: Record<string, string> = { "X-User-ID": getUserId(), "X-Timezone": getTimezone() };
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

  const id = encodeURIComponent;

  return {
    decks: {
      list: async () => (await request<{ decks: Deck[] }>("GET", "/decks")).decks,
      create: (input: DeckInput) => request<Deck>("POST", "/decks", input),
      update: (deckId: string, input: DeckInput) => request<Deck>("PUT", `/decks/${id(deckId)}`, input),
      remove: (deckId: string) => request<void>("DELETE", `/decks/${id(deckId)}`),
    },
    cards: {
      list: async (deckId?: string) => {
        const query = deckId ? `?deckId=${id(deckId)}` : "";
        return (await request<{ cards: Card[] }>("GET", `/cards${query}`)).cards;
      },
      create: (input: CardInput) => request<Card>("POST", "/cards", input),
      update: (cardId: string, input: CardInput) => request<Card>("PUT", `/cards/${id(cardId)}`, input),
      remove: (cardId: string) => request<void>("DELETE", `/cards/${id(cardId)}`),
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
