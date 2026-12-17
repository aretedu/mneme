import type { Doc } from "./api";

export type Int64 = string | number;

export type AdminIdentity = { provider: string; subject: string; email: string; createdAt: string | null; lastSignInAt: string | null };

export type AdminAccount = {
  id: string;
  displayName: string;
  avatarUrl: string;
  role: string;
  createdAt: string | null;
  updatedAt: string | null;
  blockedAt: string | null;
  blockedReason: string;
  identities: AdminIdentity[];
  lastSeenAt: string | null;
  activeSessions: number;
  agentTokens: number;
};

export type AdminSession = { id: string; createdAt: string | null; lastSeenAt: string | null; expiresAt: string | null };

export type AdminAgentToken = {
  id: string;
  kind: string;
  name: string;
  clientId: string;
  clientName: string;
  scope: string;
  prefix: string;
  accessExpiresAt: string | null;
  refreshExpiresAt: string | null;
  createdAt: string | null;
  lastUsedAt: string | null;
};

export type DayCount = { day: string; count: Int64 };

export type LibrarySummary = {
  folders: Int64;
  decks: Int64;
  cards: Int64;
  publicDecks: Int64;
  sharedDecks: Int64;
  reviewsTotal: Int64;
  lastReviewAt: string | null;
  dailyReviews: DayCount[];
  installedPlugins: string[];
};

export type AdminFolder = { id: string; parentId: string; name: string; createdAt: string | null; updatedAt: string | null };

export type AdminDeck = {
  id: string;
  folderId: string;
  name: string;
  description: string;
  visibility: string;
  aiLocked: boolean;
  cards: Int64;
  originDeckId: string;
  originAuthorId: string;
  copies: Int64;
  publishedAt: string | null;
  createdAt: string | null;
  updatedAt: string | null;
  algorithm: string;
};

export type ReviewState = {
  dueAt: string | null;
  reviewedAt: string | null;
  reviews: number;
  lapses: number;
  streak: number;
  intervalDays: number;
  retiredAt: string | null;
};

export type AdminCard = {
  id: string;
  frontJson: string;
  backJson: string;
  imageFileId: string;
  createdAt: string | null;
  updatedAt: string | null;
  review: ReviewState | null;
};

export type ReviewEntry = { id: string; cardId: string; grade: number; wasNew: boolean; intervalDays: number; algorithm: string; reviewedAt: string | null };

export type Storage = { usedBytes: Int64; fileCount: Int64; quotaBytes: Int64; hasOverride: boolean; overrideBytes: Int64 };

export type StoredFile = { id: string; service: string; name: string; contentType: string; sizeBytes: Int64; createdAt: string | null };

export type Entitlements = { plan: string; storageBytes: Int64; aiDailyMicros: Int64 };

export type Subscription = {
  plan: string;
  period: string;
  status: string;
  periodStart: string | null;
  periodEnd: string | null;
  cancelAtPeriodEnd: boolean;
  nextPlan: string;
  nextPeriod: string;
  retries: number;
  createdAt: string | null;
};

export type BillingPayment = {
  id: string;
  kind: string;
  plan: string;
  period: string;
  amount: Int64;
  currency: string;
  status: string;
  provider: string;
  failure: string;
  createdAt: string | null;
  settledAt: string | null;
};

export type BillingCheckout = {
  id: string;
  plan: string;
  period: string;
  amount: Int64;
  currency: string;
  status: string;
  failure: string;
  createdAt: string | null;
  completedAt: string | null;
};

export type BillingAccount = {
  plan: string;
  entitlements: Entitlements | null;
  subscription: Subscription | null;
  paymentMethod: string;
  payments: BillingPayment[];
  checkouts: BillingCheckout[];
};

export type AiUsageReport = { days: { day: string; spentMicros: Int64 }[]; todayMicros: Int64; dailyLimitMicros: Int64; inputTokens30d: Int64; outputTokens30d: Int64 };

export type AiCall = { id: string; at: string | null; model: string; feature: string; inputTokens: Int64; outputTokens: Int64; micros: Int64 };

export type Conversation = { id: string; createdAt: string | null; updatedAt: string | null; messages: Int64 };

export type ChatMessage = { id: string; conversationId: string; role: string; text: string; createdAt: string | null; route: string };

export type ChatReport = { id: string; conversationId: string; kind: string; status: string; title: string; summary: string; createdAt: string | null };

export type AuditEvent = {
  id: string;
  userId: string;
  at: string | null;
  service: string;
  kind: string;
  actorType: string;
  actorId: string;
  subjectType: string;
  subjectId: string;
  dataJson: string;
};

export type Parts<T> = Partial<T> & { unavailable: string[] };

export type UsersPage = Parts<{ accounts: { accounts: AdminAccount[]; total: Int64 }; plans: { plans: Record<string, string> } }>;
export type Overview = Parts<{ account: AdminAccount | null; library: LibrarySummary; storage: Storage; billing: BillingAccount; ai: AiUsageReport }>;
export type TokensPart = Parts<{ sessions: { sessions: AdminSession[] }; agentTokens: { tokens: AdminAgentToken[] } }>;
export type AiPart = Parts<{ usage: AiUsageReport; calls: { calls: AiCall[] } }>;
export type LibraryPart = Parts<{ summary: LibrarySummary; folders: { folders: AdminFolder[] }; decks: { decks: AdminDeck[] } }>;
export type DeckPart = Parts<{ deck: { deck: AdminDeck | null; cards: AdminCard[] } }>;
export type ReviewsPart = Parts<{ reviews: { entries: ReviewEntry[] } }>;
export type FilesPart = Parts<{ storage: Storage; files: { files: StoredFile[] } }>;
export type BillingPart = Parts<{ billing: BillingAccount }>;
export type ChatPart = Parts<{ conversations: { conversations: Conversation[] }; messages: { messages: ChatMessage[] }; reports: { reports: ChatReport[] } }>;

export type EventsPage = { events: AuditEvent[]; unavailable: string[]; next: { before: string; beforeId: string } | null };

export type JournalAction = {
  id: string;
  adminId: string;
  targetName: string;
  action: string;
  reason: string;
  payload: Record<string, unknown> | null;
  outcome: "pending" | "ok" | "failed";
  error: string;
  at: string;
  finishedAt: string | null;
};

export type Journal = { actions: JournalAction[]; views: { adminId: string; section: string; at: string }[] };

export type AdminAction =
  | "block"
  | "unblock"
  | "revoke_session"
  | "revoke_sessions"
  | "revoke_token"
  | "delete_account"
  | "unpublish_deck"
  | "delete_deck"
  | "set_quota"
  | "delete_file"
  | "grant_plan"
  | "cancel_subscription"
  | "end_subscription"
  | "reset_ai_budget";

export type ActionInput = {
  reason: string;
  confirm?: string;
  sessionId?: string;
  tokenId?: string;
  deckId?: string;
  fileId?: string;
  plan?: string;
  until?: string;
  quotaBytes?: number;
  clearQuota?: boolean;
};

export const ADMIN_TABS = ["overview", "tokens", "events", "visits", "library", "files", "billing", "chat", "journal"] as const;
export type AdminTab = (typeof ADMIN_TABS)[number];

export const TAB_LABELS: Record<AdminTab, string> = {
  overview: "Огляд",
  tokens: "Токени",
  events: "Дії",
  visits: "Візити",
  library: "Набори й картки",
  files: "Файли",
  billing: "Оплата",
  chat: "Чат",
  journal: "Журнал адміна",
};

export const SERVICE_LABELS: Record<string, string> = {
  users: "акаунт",
  cards: "картки",
  drive: "файли",
  billing: "оплата",
  assistant: "асистент",
};

export const ACTION_LABELS: Record<AdminAction, string> = {
  block: "заблокувати",
  unblock: "розблокувати",
  revoke_session: "завершити сесію",
  revoke_sessions: "завершити всі сесії",
  revoke_token: "відкликати токен",
  delete_account: "видалити акаунт",
  unpublish_deck: "зняти з реєстру",
  delete_deck: "видалити набір",
  set_quota: "змінити квоту",
  delete_file: "видалити файл",
  grant_plan: "видати план",
  cancel_subscription: "скасувати підписку",
  end_subscription: "завершити період",
  reset_ai_budget: "скинути ліміт ШІ",
};

const EVENT_LABELS: Record<string, string> = {
  signed_in: "вхід",
  sign_in_rejected: "вхід відхилено",
  signed_out: "вихід",
  profile_updated: "профіль змінено",
  role_changed: "роль змінено",
  blocked: "заблоковано",
  unblocked: "розблоковано",
  sessions_revoked: "сесії завершено",
  session_revoked: "сесію завершено",
  token_created: "токен створено",
  token_revoked: "токен відкликано",
  oauth_authorized: "застосунок під'єднано",
  account_deleted: "акаунт видалено",
  deck_created: "набір створено",
  deck_updated: "набір змінено",
  deck_deleted: "набір видалено",
  deck_copied: "набір скопійовано",
  deck_moved: "набір переміщено",
  deck_visibility_changed: "видимість набору",
  deck_share_link_rotated: "нове посилання",
  deck_ai_lock_changed: "замок від ШІ",
  deck_document_applied: "документ набору застосовано",
  folder_created: "папку створено",
  folder_updated: "папку змінено",
  folder_deleted: "папку видалено",
  card_created: "картку створено",
  card_updated: "картку змінено",
  card_deleted: "картку видалено",
  cards_added: "картки додано",
  card_image_set: "фото картки",
  card_image_removed: "фото прибрано",
  file_uploaded: "файл завантажено",
  file_copied: "файл скопійовано",
  file_deleted: "файл видалено",
  quota_changed: "квоту змінено",
  checkout_started: "оплату почато",
  checkout_paid: "оплачено",
  checkout_failed: "оплата не вдалась",
  cancelled: "підписку скасовано",
  resumed: "підписку відновлено",
  plan_scheduled: "план заплановано",
  plan_granted: "план видано",
  period_ended: "період завершено",
  renewal_charged: "продовжено",
  renewal_failed: "продовження не вдалось",
  chat_message: "повідомлення в чаті",
  action_executed: "дію асистента виконано",
  report_filed: "звернення",
  mcp_tool_called: "виклик MCP",
  ai_budget_reset: "ліміт ШІ скинуто",
};

export function eventLabel(kind: string): string {
  return EVENT_LABELS[kind] ?? kind.replaceAll("_", " ");
}

export function actorLabel(type: string, id: string, self: string): string {
  switch (type) {
    case "user":
      return id === self ? "сам" : `користувач ${short(id)}`;
    case "agent":
      return id === "assistant" ? "асистент" : id ? `агент ${short(id)}` : "агент";
    case "admin":
      return `адмін ${short(id)}`;
    default:
      return "система";
  }
}

export function short(id: string): string {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id) ? id.slice(-8) : id;
}

export function num(value: Int64 | null | undefined): number {
  if (value === null || value === undefined || value === "") return 0;
  const n = typeof value === "number" ? value : Number(value);
  return Number.isFinite(n) ? n : 0;
}

export function formatBytes(value: Int64 | null | undefined): string {
  const bytes = num(value);
  if (bytes < 1024) return `${bytes} Б`;
  const units = ["КБ", "МБ", "ГБ", "ТБ"];
  let size = bytes / 1024;
  let unit = 0;
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024;
    unit++;
  }
  return `${size >= 10 ? Math.round(size) : size.toFixed(1)} ${units[unit]}`;
}

export function formatMicros(value: Int64 | null | undefined): string {
  const dollars = num(value) / 1_000_000;
  if (dollars === 0) return "$0";
  if (dollars < 0.01) return `$${dollars.toFixed(4)}`;
  return `$${dollars.toFixed(2)}`;
}

export function formatCount(value: Int64 | null | undefined): string {
  return num(value).toLocaleString("uk-UA");
}

export function formatMoney(amount: Int64, currency: string): string {
  return `${(num(amount) / 100).toFixed(2)} ${currency}`;
}

export function formatTime(value: string | null | undefined, timeZone?: string): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() < 1971) return "—";
  return date.toLocaleString("uk-UA", { dateStyle: "medium", timeStyle: "short", timeZone });
}

export function percentOf(part: Int64, whole: Int64): number {
  const total = num(whole);
  if (total <= 0) return 0;
  return Math.min(100, Math.round((num(part) * 100) / total));
}

export function parseData(json: string): Record<string, unknown> {
  try {
    const value: unknown = JSON.parse(json || "{}");
    return value && typeof value === "object" && !Array.isArray(value) ? (value as Record<string, unknown>) : {};
  } catch {
    return {};
  }
}

export function dataSummary(data: Record<string, unknown>): string {
  return Object.entries(data)
    .filter(([, v]) => v !== "" && v !== null && v !== undefined)
    .map(([k, v]) => `${k}: ${typeof v === "object" ? JSON.stringify(v) : String(v)}`)
    .join(" · ");
}

export function parseDoc(json: string): Doc {
  try {
    const value: unknown = JSON.parse(json);
    if (value && typeof value === "object" && Array.isArray((value as Doc).blocks)) return value as Doc;
  } catch {
    return { blocks: [] };
  }
  return { blocks: [] };
}

export function primaryEmail(account: Pick<AdminAccount, "identities">): string {
  return account.identities.find((i) => i.email)?.email ?? "";
}

export const MIN_REASON = 3;
export const MAX_REASON = 500;

export function reasonProblem(reason: string): string | null {
  const n = [...reason.trim()].length;
  if (n < MIN_REASON) return `Вкажіть причину: щонайменше ${MIN_REASON} символи.`;
  if (n > MAX_REASON) return `Причина задовга: до ${MAX_REASON} символів.`;
  return null;
}

export function folderPath(folders: AdminFolder[], id: string): string {
  const byId = new Map(folders.map((f) => [f.id, f]));
  const names: string[] = [];
  const seen = new Set<string>();
  let current = byId.get(id);
  while (current && !seen.has(current.id)) {
    seen.add(current.id);
    names.unshift(current.name);
    current = current.parentId ? byId.get(current.parentId) : undefined;
  }
  return names.join(" / ");
}

export const VISITOR_KINDS = ["", "guests", "users", "bots"] as const;
export type VisitorKind = (typeof VISITOR_KINDS)[number];

export const VISITOR_KIND_LABELS: Record<VisitorKind, string> = {
  "": "усі",
  guests: "гості",
  users: "користувачі",
  bots: "боти",
};

export type Visitor = {
  id: string;
  userId: string | null;
  userName: string;
  firstSeenAt: string;
  lastSeenAt: string;
  ip: string;
  country: string;
  userAgent: string;
  bot: boolean;
  views: number;
};

export type PageView = {
  id: string;
  visitorId: string;
  userId: string | null;
  at: string;
  path: string;
  referrer: string;
  ip: string;
  country: string;
  userAgent: string;
  bot: boolean;
};

export type VisitCount = { key: string; n: number };

export type VisitsSummary = {
  days: number;
  visitors: number;
  guests: number;
  users: number;
  views: number;
  bots: number;
  daily: { day: string; visitors: number; views: number }[];
  paths: VisitCount[];
  referrers: VisitCount[];
  countries: VisitCount[];
};

export type VisitorCursor = { before: string; beforeId: string };
export type VisitorsPage = { visitors: Visitor[]; next: VisitorCursor | null };
export type VisitorDetail = { visitor: Visitor; views: PageView[] };
export type UserVisits = { visitors: Visitor[]; views: PageView[] };

export function parseVisitorKind(raw: string | null): VisitorKind {
  const value = raw ?? "";
  return (VISITOR_KINDS as readonly string[]).includes(value) ? (value as VisitorKind) : "";
}

const BROWSERS: [RegExp, string][] = [
  [/Edg\//, "Edge"],
  [/OPR\//, "Opera"],
  [/YaBrowser\//, "Yandex"],
  [/SamsungBrowser\//, "Samsung"],
  [/Firefox\//, "Firefox"],
  [/Chrome\//, "Chrome"],
  [/Safari\//, "Safari"],
];

const SYSTEMS: [RegExp, string][] = [
  [/Android/, "Android"],
  [/iPhone|iPad|iPod/, "iOS"],
  [/Windows/, "Windows"],
  [/Mac OS X|Macintosh/, "macOS"],
  [/CrOS/, "ChromeOS"],
  [/Linux/, "Linux"],
];

export function browserLabel(userAgent: string): string {
  if (!userAgent) return "—";
  const browser = BROWSERS.find(([re]) => re.test(userAgent))?.[1];
  const system = SYSTEMS.find(([re]) => re.test(userAgent))?.[1];
  if (!browser && !system) return userAgent.slice(0, 40);
  return [browser, system].filter(Boolean).join(" · ");
}

export function countryLabel(code: string): string {
  if (!/^[A-Z]{2}$/.test(code)) return code || "—";
  if (code === "XX" || code === "T1") return code;
  try {
    const name = new Intl.DisplayNames(["uk"], { type: "region" }).of(code);
    return name && name !== code ? `${name} (${code})` : code;
  } catch {
    return code;
  }
}

export function referrerLabel(referrer: string): string {
  if (!referrer) return "напряму";
  try {
    const url = new URL(referrer);
    return url.pathname === "/" ? url.host : url.host + url.pathname;
  } catch {
    return referrer;
  }
}
