import { readEvents } from "./sse";
import type { Drawing } from "./poetry";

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
  folderId: string | null;
  aiLocked: boolean;
  createdAt: string;
  updatedAt: string;
};

export type Folder = {
  id: string;
  parentId: string | null;
  name: string;
  createdAt: string;
  updatedAt: string;
};

export type Params = Record<string, unknown>;

export type InlineNode =
  | { type: "text"; text: string }
  | { type: "plugin"; plugin: string; version: number; params: Params };

export type BlockNode =
  | { type: "paragraph"; content: InlineNode[] }
  | { type: "plugin"; plugin: string; version: number; params: Params };

export type Doc = { blocks: BlockNode[] };

export type FieldType = "string" | "text" | "integer" | "number" | "boolean" | "enum";

export type PluginField = {
  name: string;
  type: FieldType;
  label: string;
  hint?: string;
  required?: boolean;
  default?: unknown;
  maxLength?: number;
  min?: number;
  max?: number;
  values?: string[];
  labels?: string[];
  pattern?: string;
  keepSpaces?: boolean;
  widget?: string;
};

export type Placement = "inline" | "block";

export type PluginManifest = {
  id: string;
  version: number;
  name: string;
  description: string;
  author: string;
  builtin: boolean;
  placements: Placement[];
  fields?: PluginField[];
  installed?: boolean;
};

export type Voice = {
  id: string;
  name: string;
  language: string;
  gender: string;
  license: string;
  attribution?: string;
  source: string;
};

export type VoiceParams = {
  speed: number;
  pitch: number;
  pause: number;
  expressiveness: number;
};

export type Character = {
  id: string;
  name: string;
  voice: string;
  params: VoiceParams;
  public: boolean;
  publishedAt: string | null;
  copies: number;
  origin: { characterId: string; authorId: string } | null;
  authorId?: string;
  createdAt: string;
  updatedAt: string;
};

export type LessonStep = { say?: "front" | "back"; pause?: number; voice?: string; repeat?: number };

export type LessonScript = {
  title: string;
  order: "deck" | "shuffle" | "reverse";
  limit: number;
  repeat: number;
  gap: number;
  front?: string;
  back?: string;
  steps: LessonStep[];
  cards?: string[];
};

export type LessonCard = { id: string; front: string };

export type AudioJob = {
  id: string;
  kind: "lesson";
  deckId: string;
  title: string;
  status: "queued" | "running" | "done" | "failed" | "canceled";
  progress: number;
  fileId: string | null;
  url?: string;
  durationMs: number;
  error?: string;
  cards: LessonCard[];
  createdAt: string;
  finishedAt: string | null;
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
  front: Doc;
  back: Doc;
  createdAt: string;
  updatedAt: string;
  image: CardImage | null;
};

export type CardInput = {
  deckId: string;
  title?: string;
  content?: string;
  front?: Doc;
  back?: Doc;
};

export type Grade = "again" | "hard" | "good" | "easy";

export type ReviewState = {
  cardId: string;
  new: boolean;
  ease: number;
  intervalDays: number;
  repetitions: number;
  lapses: number;
  stability: number;
  difficulty: number;
  streak: number;
  reviews: number;
  retired: boolean;
  dueAt: string | null;
  reviewedAt: string | null;
  retiredAt: string | null;
};

export type Algorithm = "auto" | "fsrs" | "sm2" | "leitner";

export type ReviewSettings = {
  algorithm: Algorithm;
  effective: Exclude<Algorithm, "auto">;
  retireAfter: number;
  retention: number;
  custom: boolean;
  algorithms: Algorithm[];
};

export type QueueMode = "due" | "stale";

export type QueueItem = {
  id: string;
  deckId: string;
  title: string;
  content: string;
  front: Doc;
  back: Doc;
  image: CardImage | null;
  state: ReviewState;
};

export type Queue = {
  due: number;
  new: number;
  newTotal: number;
  retired: number;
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
  front: Doc;
  back: Doc;
  image: CardImage | null;
};

export type RegistryDetail = RegistryDeck & {
  cardList: RegistryCard[];
  truncated: boolean;
};


export type Imported = {
  deckId: string;
  cards: number;
  created: boolean;
};

export type AgentScope = "read" | "write";

export type ConnectRequest = {
  id: string;
  clientName: string;
  redirectHost: string;
  scope: AgentScope;
  expiresAt: string;
};

export type AgentToken = {
  id: string;
  kind: "personal" | "oauth";
  name: string;
  scope: AgentScope;
  prefix: string;
  createdAt: string;
  lastUsedAt: string | null;
  expiresAt: string | null;
};

export type AssistantStatus = {
  enabled: boolean;
  provider?: "claude" | "gemini";
};

export type AiUsage = {
  percent: number;
  exhausted: boolean;
  resetsAt: string;
};

export type AssistantMessage = {
  role: "user" | "model";
  text: string;
};

export type AssistantAnswer = {
  reply: string;
  document: string | null;
};

export type ChatStatus = {
  enabled: boolean;
  actions: boolean;
  developer: boolean;
};

export type ChatMessage = {
  id: string;
  role: "user" | "assistant";
  text: string;
  createdAt: string;
};

export type ChatPending = {
  id: string;
  kind: "delete_cards" | "delete_deck";
  deck: string;
  cards: number;
  questions?: string[];
  expiresAt: string;
};

export type ChatPage = { route: string; deckId?: string };

export type ApiFailure = { method: string; path: string; status: number; at: string };

export type ChatInput = {
  conversationId: string | null;
  new?: boolean;
  text: string;
  page: ChatPage;
  clientErrors: ApiFailure[];
  appVersion: string;
  ask?: AskMode;
};

export type AskMode = "guess" | "brief" | "detailed";

export type ChatReply = {
  conversationId: string;
  reply: ChatMessage;
  route?: string;
  clarify?: string;
  pending?: ChatPending;
  reported: boolean;
  suggestions?: string[];
  decks?: ChatDeckLink[];
};

export type ChatDeckLink = { id: string; name: string };

export type ChatStep = { stage: string; text: string };

export type ChatHistory = { conversationId: string | null; messages: ChatMessage[] };

export type ReportStatus = "new" | "seen" | "fixed" | "wontfix";

export type Report = {
  id: string;
  userId: string;
  kind: "ui_bug" | "edge_case" | "failed_task" | "feedback";
  status: ReportStatus;
  title: string;
  summary: string;
  context: {
    route: string;
    tone: string;
    scores?: Record<string, number>;
    aboutMneme: number;
    hasTarget: number;
    severity?: number;
    duplicateOf?: string;
    uncertain?: boolean;
    page: ChatPage;
    clientErrors?: ApiFailure[];
    userAgent?: string;
    appVersion?: string;
    toolErrors?: string[];
    messages?: string[];
  };
  createdAt: string;
  updatedAt: string;
};

export type DriveUsage = {
  usedBytes: number;
  quotaBytes: number;
  files: number;
};

export type DriveFile = {
  id: string;
  service: string;
  name: string;
  contentType: string;
  size: number;
  createdAt: string;
};

export type DriveSort = "recent" | "size";

export type DriveDeleted = {
  files: number;
  freedBytes: number;
  usage: DriveUsage;
};

export type DeckDocument = {
  text: string;
  version: string;
};

export type DocumentPlan = {
  renamed: boolean;
  descriptionChanged: boolean;
  created: number;
  updated: number;
  deleted: { id: string; question: string }[];
  imagesRemoved: number;
  imagesAdded: number;
  unchanged: number;
};

export type DocumentApplied = {
  plan: DocumentPlan;
  document: DeckDocument;
};

export type Authorship = "own" | "other";

export type PoemSummary = {
  id: string;
  folderId: string | null;
  title: string;
  author: string;
  authorship: Authorship;
  language: "uk" | "en";
  source: string;
  voice: string;
  firstLine: string;
  stanzas: number;
  lines: number;
  version: number;
  createdAt: string;
  updatedAt: string;
};

export type Poem = PoemSummary & { text: string; stanzaKeys: string[] };

export type PoemInput = {
  title: string;
  author: string;
  authorship: Authorship;
  language: "uk" | "en" | "";
  source: string;
  text: string;
  voice: string;
};

export type StressFinding = {
  line: number;
  start: number;
  end: number;
  word: string;
  options: string[];
  status: "ambiguous" | "unknown";
};

export type StressAnalysis = { text: string; findings: StressFinding[] };

export type StressStatus = { ready: boolean; words: number; loadedAt: string | null };

export type LearningStanza = {
  index: number;
  key: string;
  stage: string;
  started: boolean;
  hasImages: boolean;
  dueAt: string | null;
  repetitions: number;
  lapses: number;
  intervalDays: number;
};

export type LearningStep = { stanza: number; stanzaKey: string; mode: string; stanzas: number[] };

export type Lesson = { stanzas: LearningStanza[]; next: LearningStep | null; nextDueAt: string | null };

export type LearningOverview = { poemId: string; started: number; learned: number; due: number; nextDueAt: string | null };

export type Association = {
  id: string;
  poemId: string;
  lineStart: number;
  lineEnd: number;
  detached: boolean;
  drawing: Drawing;
  createdAt: string;
  updatedAt: string;
};

export type Recording = {
  id: string;
  poemId: string;
  stanzaKey: string | null;
  fileId: string;
  url: string;
  contentType: string;
  size: number;
  durationMs: number;
  createdAt: string;
};

export type PlanId = "free" | "plus" | "pro";
export type BillingPeriod = "month" | "year";

export type PlanLimits = { storageBytes: number; aiDailyMicros: number };

export type Plan = { id: PlanId; limits: PlanLimits; prices: Partial<Record<BillingPeriod, number>> };

export type PlanCatalog = { currency: string; provider: string; plans: Plan[] };

export type SubscriptionStatus = "active" | "past_due";

export type Subscription = {
  plan: Exclude<PlanId, "free">;
  period: BillingPeriod;
  status: SubscriptionStatus;
  periodStart: string;
  periodEnd: string;
  cancelAtPeriodEnd: boolean;
  next: { plan: PlanId; period: BillingPeriod } | null;
  retryAt: string | null;
  retries: number;
};

export type LastPayment = { plan: PlanId; period: BillingPeriod; amount: number; currency: string; paidAt: string };

export type BillingOverview = { plan: PlanId; limits: PlanLimits; subscription: Subscription | null; method: string | null; lastPayment: LastPayment | null };

export type Quote = { price: number; credit: number; amount: number; currency: string };

export type CheckoutStatus = "open" | "paid" | "failed" | "expired";

export type Checkout = {
  id: string;
  url: string;
  plan: PlanId;
  period: BillingPeriod;
  amount: number;
  credit: number;
  currency: string;
  status: CheckoutStatus;
  failure: string;
  expiresAt: string;
};

export type FakeCheckout = Omit<Checkout, "url"> & { cards: { number: string; note: string }[] };

export type Payment = {
  id: string;
  kind: "checkout" | "renewal";
  plan: PlanId;
  period: BillingPeriod;
  amount: number;
  currency: string;
  status: "pending" | "succeeded" | "failed";
  failure: string;
  createdAt: string;
  settledAt: string | null;
};

export const STORAGE_FULL = "Бібліотека заповнена. Видаліть непотрібні файли в бібліотеці або збільште сховище в підписці.";

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

type Fetch = typeof fetch;

const FAILURES_KEPT = 5;
const FAILURE_WINDOW_MS = 10 * 60 * 1000;
const UUID = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi;

export function failurePath(url: string): string {
  return url.split(/[?#]/)[0]!.replace(UUID, ":id").slice(0, 200);
}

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
  now: () => Date = () => new Date(),
) {
  type Raw = { data: Blob | string; type: string };

  const failures: ApiFailure[] = [];

  function remember(method: string, url: string, status: number) {
    if (url.startsWith("/api/assistant/chat")) return;
    failures.push({ method, path: failurePath(url), status, at: now().toISOString() });
    if (failures.length > FAILURES_KEPT) failures.shift();
  }

  function recentFailures(): ApiFailure[] {
    const since = now().getTime() - FAILURE_WINDOW_MS;
    return failures.filter((f) => Date.parse(f.at) >= since);
  }

  async function exchange(method: string, url: string, body?: unknown, raw?: Raw, extra?: Record<string, string>, signal?: AbortSignal): Promise<Response> {
    const headers: Record<string, string> = { "X-Timezone": getTimezone(), ...extra };
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (raw) headers["Content-Type"] = raw.type;

    let res: Response;
    try {
      res = await fetchFn(url, {
        method,
        headers,
        credentials: "same-origin",
        body: raw ? raw.data : body === undefined ? undefined : JSON.stringify(body),
        signal,
      });
    } catch (e) {
      if (signal?.aborted) throw e;
      remember(method, url, 0);
      throw new ApiError(0, "сервер недоступний");
    }
    if (res.status === 401) onUnauthorized();
    if (!res.ok) {
      if (res.status !== 401) remember(method, url, res.status);
      const data: unknown = await res.json().catch(() => null);
      const message =
        res.status === 507
          ? STORAGE_FULL
          : data && typeof data === "object" && "error" in data && typeof data.error === "string"
            ? data.error
            : `помилка ${res.status}`;
      throw new ApiError(res.status, message);
    }
    return res;
  }

  async function send<T>(method: string, url: string, body?: unknown, raw?: Raw, extra?: Record<string, string>): Promise<T> {
    const res = await exchange(method, url, body, raw, extra);
    if (res.status === 204) return undefined as T;
    return (await res.json().catch(() => null)) as T;
  }

  const jsonText = (text: string): Raw => ({ data: text, type: "application/json" });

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
      move: (deckId: string, folderId: string | null) => request<Deck>("PUT", `/decks/${id(deckId)}/folder`, { folderId }),
      setVisibility: (deckId: string, visibility: Visibility) =>
        request<Deck>("PUT", `/decks/${id(deckId)}/visibility`, { visibility }),
      rotateShareLink: (deckId: string) => request<Deck>("POST", `/decks/${id(deckId)}/share-link`),
      setAILock: (deckId: string, locked: boolean) => request<Deck>("PUT", `/decks/${id(deckId)}/ai-lock`, { locked }),
      exportUrl: (deckId: string) => `/api/decks/${id(deckId)}/export`,
      document: async (deckId: string): Promise<DeckDocument> => {
        const res = await exchange("GET", `/api/decks/${id(deckId)}/document`);
        return { text: await res.text(), version: res.headers.get("ETag") ?? "" };
      },
      planDocument: (deckId: string, doc: DeckDocument) =>
        send<DocumentPlan>("POST", `/api/decks/${id(deckId)}/document/plan`, undefined, jsonText(doc.text), { "If-Match": doc.version }),
      applyDocument: async (deckId: string, doc: DeckDocument): Promise<DocumentApplied> => {
        const applied = await send<{ plan: DocumentPlan; document: unknown; version: string }>(
          "PUT",
          `/api/decks/${id(deckId)}/document`,
          undefined,
          jsonText(doc.text),
          { "If-Match": doc.version },
        );
        return { plan: applied.plan, document: { text: JSON.stringify(applied.document, null, 2) + "\n", version: applied.version } };
      },
      importDocument: (text: string, options: { deckId?: string; folderId?: string | null; name?: string } = {}) => {
        const params = new URLSearchParams();
        if (options.deckId) params.set("deckId", options.deckId);
        if (options.folderId) params.set("folderId", options.folderId);
        if (options.name) params.set("name", options.name);
        const query = params.size ? `?${params}` : "";
        return send<Imported>("POST", `/api/decks/import${query}`, undefined, jsonText(text));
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
    drive: {
      usage: () => request<DriveUsage>("GET", "/drive/usage"),
      files: (sort: DriveSort, limit: number, offset: number) => {
        const params = new URLSearchParams({ sort, limit: String(limit), offset: String(offset) });
        return request<DriveFile[]>("GET", `/drive/files?${params}`);
      },
      contentUrl: (fileId: string) => `/api/drive/files/${id(fileId)}/content`,
      remove: (fileId: string) => request<DriveDeleted>("DELETE", `/drive/files/${id(fileId)}`),
    },
    folders: {
      list: async () => (await request<{ folders: Folder[] }>("GET", "/folders")).folders,
      create: (name: string, parentId: string | null) => request<Folder>("POST", "/folders", { name, parentId }),
      update: (folderId: string, name: string, parentId: string | null) =>
        request<Folder>("PUT", `/folders/${id(folderId)}`, { name, parentId }),
      remove: (folderId: string) => request<void>("DELETE", `/folders/${id(folderId)}`),
    },
    poetry: {
      poems: async () => (await request<{ poems: PoemSummary[] }>("GET", "/poetry/poems")).poems,
      poem: (poemId: string) => request<Poem>("GET", `/poetry/poems/${id(poemId)}`),
      create: (input: PoemInput & { folderId: string | null; autoStress: boolean }) => request<Poem>("POST", "/poetry/poems", input),
      update: (poemId: string, input: PoemInput & { version: number; autoStress: boolean }) => request<Poem>("PUT", `/poetry/poems/${id(poemId)}`, input),
      remove: (poemId: string) => request<void>("DELETE", `/poetry/poems/${id(poemId)}`),
      move: (poemId: string, folderId: string | null) => request<PoemSummary>("PUT", `/poetry/poems/${id(poemId)}/folder`, { folderId }),
      folders: async () => (await request<{ folders: Folder[] }>("GET", "/poetry/folders")).folders,
      createFolder: (name: string, parentId: string | null) => request<Folder>("POST", "/poetry/folders", { name, parentId }),
      updateFolder: (folderId: string, name: string, parentId: string | null) =>
        request<Folder>("PUT", `/poetry/folders/${id(folderId)}`, { name, parentId }),
      removeFolder: (folderId: string) => request<void>("DELETE", `/poetry/folders/${id(folderId)}`),
      stressStatus: () => request<StressStatus>("GET", "/poetry/stress/status"),
      analyze: (language: "uk" | "en", text: string) => request<StressAnalysis>("POST", "/poetry/stress/analyze", { language, text }),
      lookup: async (list: string[]) => (await request<{ words: Record<string, number[][]> }>("POST", "/poetry/stress/lookup", { words: list })).words,
      lesson: (poemId: string) => request<Lesson>("GET", `/poetry/poems/${id(poemId)}/learning`),
      answer: (poemId: string, stanzaKey: string, mode: string, grade: Grade) =>
        request<Lesson>("POST", `/poetry/poems/${id(poemId)}/learning/answers`, { stanzaKey, mode, grade }),
      resetLearning: (poemId: string) => request<void>("DELETE", `/poetry/poems/${id(poemId)}/learning`),
      overview: async () => (await request<{ poems: LearningOverview[] }>("GET", "/poetry/learning")).poems,
      associations: async (poemId: string) =>
        (await request<{ associations: Association[] }>("GET", `/poetry/poems/${id(poemId)}/associations`)).associations,
      createAssociation: (poemId: string, lineStart: number, lineEnd: number, drawing: Drawing) =>
        request<Association>("POST", `/poetry/poems/${id(poemId)}/associations`, { lineStart, lineEnd, drawing }),
      updateAssociation: (associationId: string, patch: { lineStart?: number; lineEnd?: number; drawing?: Drawing }) =>
        request<Association>("PUT", `/poetry/associations/${id(associationId)}`, patch),
      removeAssociation: (associationId: string) => request<void>("DELETE", `/poetry/associations/${id(associationId)}`),
      recordings: async (poemId: string) => (await request<{ recordings: Recording[] }>("GET", `/poetry/poems/${id(poemId)}/recordings`)).recordings,
      upload: (poemId: string, audio: Blob, durationMs: number, stanzaKey: string | null) => {
        const params = new URLSearchParams({ durationMs: String(Math.max(0, Math.round(durationMs))) });
        if (stanzaKey) params.set("stanzaKey", stanzaKey);
        return send<Recording>("POST", `/api/poetry/poems/${id(poemId)}/recordings?${params}`, undefined, { data: audio, type: audio.type.split(";")[0] || "audio/webm" });
      },
      removeRecording: (recordingId: string) => request<void>("DELETE", `/poetry/recordings/${id(recordingId)}`),
    },
    plugins: {
      list: async () => (await request<{ plugins: PluginManifest[] }>("GET", "/plugins")).plugins,
      published: async (query = "") =>
        (await request<{ plugins: PluginManifest[] }>("GET", `/registry/plugins?q=${encodeURIComponent(query)}`)).plugins,
      setInstalled: (pluginId: string, installed: boolean) =>
        request<void>("PUT", `/plugins/${id(pluginId)}/installed`, { installed }),
    },
    audio: {
      voices: () => request<{ voices: Voice[]; defaults: Record<string, string> }>("GET", "/audio/voices"),
      characters: async () => (await request<{ characters: Character[] }>("GET", "/audio/characters")).characters,
      createCharacter: (input: { name: string; voice: string; params: VoiceParams }) =>
        request<Character>("POST", "/audio/characters", input),
      updateCharacter: (characterId: string, input: { name: string; voice: string; params: VoiceParams }) =>
        request<Character>("PUT", `/audio/characters/${id(characterId)}`, input),
      removeCharacter: (characterId: string) => request<void>("DELETE", `/audio/characters/${id(characterId)}`),
      publishCharacter: (characterId: string, isPublic: boolean) =>
        request<Character>("PUT", `/audio/characters/${id(characterId)}/public`, { public: isPublic }),
      publicCharacters: async (query: string, limit: number, offset: number) => {
        const params = new URLSearchParams({ q: query, limit: String(limit), offset: String(offset) });
        return (await request<{ characters: Character[] }>("GET", `/audio/registry/characters?${params}`)).characters;
      },
      copyCharacter: (characterId: string) => request<Character>("POST", `/audio/registry/characters/${id(characterId)}/copy`),
      preview: async (input: { text: string; voice?: string; params?: Partial<VoiceParams> }) => {
        const res = await exchange("POST", "/api/audio/preview", input);
        return res.blob();
      },
      jobs: async () => (await request<{ jobs: AudioJob[] }>("GET", "/audio/jobs")).jobs,
      job: (jobId: string) => request<AudioJob>("GET", `/audio/jobs/${id(jobId)}`),
      removeJob: (jobId: string) => request<void>("DELETE", `/audio/jobs/${id(jobId)}`),
      lesson: (deckId: string, script: LessonScript) => request<AudioJob>("POST", "/audio/lessons", { deckId, script }),
      rebuild: (jobId: string, exclude: string[]) => request<AudioJob>("POST", `/audio/lessons/${id(jobId)}/rebuild`, { exclude }),
    },
    review: {
      queue: (deckId: string, limit: number, mode: QueueMode = "due") =>
        request<Queue>("GET", `/review/queue?deckId=${id(deckId)}&limit=${limit}&mode=${mode}`),
      answer: (cardId: string, grade: Grade) =>
        request<ReviewState>("POST", `/review/cards/${id(cardId)}`, { grade }),
      stats: (deckId: string | null, days: number) => {
        const deck = deckId ? `&deckId=${id(deckId)}` : "";
        return request<Stats>("GET", `/review/stats?days=${days}${deck}`);
      },
      states: (deckId: string) => request<ReviewState[]>("GET", `/review/states?deckId=${id(deckId)}`),
      restore: (cardId: string) => request<ReviewState>("POST", `/review/cards/${id(cardId)}/restore`),
      settings: (deckId: string) => request<ReviewSettings>("GET", `/review/settings?deckId=${id(deckId)}`),
      saveSettings: (deckId: string, input: { algorithm: Algorithm; retireAfter: number; retention: number }) =>
        request<ReviewSettings>("PUT", `/review/settings?deckId=${id(deckId)}`, input),
    },
    connect: {
      get: (requestId: string) => request<ConnectRequest>("GET", `/users/connect/${id(requestId)}`),
      decide: (requestId: string, approve: boolean, scope: AgentScope) =>
        request<{ redirect: string }>("POST", `/users/connect/${id(requestId)}`, { approve, scope }),
    },
    billing: {
      plans: () => request<PlanCatalog>("GET", "/billing/plans"),
      overview: () => request<BillingOverview>("GET", "/billing/subscription"),
      quote: (plan: PlanId, period: BillingPeriod) => request<Quote>("POST", "/billing/quote", { plan, period }),
      checkout: (plan: PlanId, period: BillingPeriod) => request<Checkout>("POST", "/billing/checkouts", { plan, period }),
      checkoutStatus: (checkoutId: string) => request<Checkout>("GET", `/billing/checkouts/${id(checkoutId)}`),
      cancel: () => request<BillingOverview>("POST", "/billing/subscription/cancel"),
      resume: () => request<BillingOverview>("POST", "/billing/subscription/resume"),
      schedule: (plan: PlanId, period: BillingPeriod) => request<BillingOverview>("POST", "/billing/subscription/schedule", { plan, period }),
      payments: async (limit = 20) => (await request<{ payments: Payment[] }>("GET", `/billing/payments?limit=${limit}`)).payments,
      fake: {
        show: (checkoutId: string) => request<FakeCheckout>("GET", `/billing/fake/checkouts/${id(checkoutId)}`),
        pay: (checkoutId: string, card: string) => request<FakeCheckout>("POST", `/billing/fake/checkouts/${id(checkoutId)}`, { card }),
        endPeriod: () => request<void>("POST", "/billing/fake/end-period"),
      },
    },
    agentTokens: {
      list: async () => (await request<{ tokens: AgentToken[] }>("GET", "/users/agent-tokens")).tokens,
      create: (name: string, scope: AgentScope) => request<{ secret: string; token: AgentToken }>("POST", "/users/agent-tokens", { name, scope }),
      remove: (tokenId: string) => request<void>("DELETE", `/users/agent-tokens/${id(tokenId)}`),
    },
    assistant: {
      status: () => request<AssistantStatus>("GET", "/assistant/status"),
      usage: () => request<AiUsage>("GET", "/assistant/usage"),
      ask: (mode: "edit" | "import", document: string, messages: AssistantMessage[]) =>
        request<AssistantAnswer>("POST", "/assistant/editor", { mode, document, messages }),
    },
    chat: {
      status: () => request<ChatStatus>("GET", "/assistant/chat/status"),
      history: () => request<ChatHistory>("GET", "/assistant/chat"),
      send: (input: ChatInput) => request<ChatReply>("POST", "/assistant/chat", input),
      stream: async (input: ChatInput, onProgress: (step: ChatStep) => void, signal?: AbortSignal): Promise<ChatReply> => {
        const res = await exchange("POST", "/api/assistant/chat", input, undefined, { Accept: "text/event-stream" }, signal);
        if (!res.body || !(res.headers.get("Content-Type") ?? "").includes("text/event-stream")) return (await res.json()) as ChatReply;
        let reply: ChatReply | null = null;
        let failure: ApiError | null = null;
        await readEvents(res.body, (e) => {
          const data: unknown = JSON.parse(e.data);
          if (e.event === "progress") onProgress(data as ChatStep);
          else if (e.event === "reply") reply = data as ChatReply;
          else if (e.event === "error") {
            const err = data as { status: number; message: string };
            failure = new ApiError(err.status, err.message);
          }
        });
        if (failure) throw failure;
        if (!reply) throw new ApiError(0, "відповідь обірвалась");
        return reply;
      },
      decide: (actionId: string, approve: boolean) => request<ChatReply>("POST", `/assistant/chat/actions/${id(actionId)}`, { approve }),
      recentFailures,
    },
    reports: {
      list: async (status: ReportStatus | "" = "") =>
        (await request<{ reports: Report[] }>("GET", status ? `/assistant/reports?status=${id(status)}` : "/assistant/reports")).reports,
      setStatus: (reportId: string, status: ReportStatus) => request<void>("PATCH", `/assistant/reports/${id(reportId)}`, { status }),
    },
  };
}

export type Api = ReturnType<typeof createApi>;
