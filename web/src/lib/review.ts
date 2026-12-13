import type { Algorithm, Grade, Queue, QueueItem } from "./api";

export const GRADES: readonly { grade: Grade; label: string; key: string }[] = [
  { grade: "again", label: "ще раз", key: "1" },
  { grade: "good", label: "знаю", key: "2" },
];

const KEYS: Record<string, Grade> = { "1": "again", ArrowLeft: "again", "2": "good", ArrowRight: "good", Enter: "good", " ": "good" };

export function gradeForKey(key: string): Grade | null {
  return KEYS[key] ?? null;
}

export const SWIPE_RATIO = 0.28;

export function swipeGrade(dx: number, width: number): Grade | null {
  const limit = Math.max(72, width * SWIPE_RATIO);
  if (dx <= -limit) return "again";
  if (dx >= limit) return "good";
  return null;
}

export type Session = {
  items: QueueItem[];
  due: number;
  fresh: number;
  waiting: number;
  retired: number;
  reviewed: number;
};

export function startSession(queue: Queue, reviewed = 0): Session {
  return {
    items: queue.cards,
    due: queue.due,
    fresh: queue.new,
    waiting: Math.max(0, queue.newTotal - queue.new),
    retired: queue.retired ?? 0,
    reviewed,
  };
}

export function advance(session: Session): Session {
  const [current, ...rest] = session.items;
  if (!current) return session;
  return {
    ...session,
    items: rest,
    due: current.state.new ? session.due : Math.max(0, session.due - 1),
    fresh: current.state.new ? Math.max(0, session.fresh - 1) : session.fresh,
    reviewed: session.reviewed + 1,
  };
}

export function formatInterval(days: number): string {
  if (days <= 0) return "за 10 хв";
  if (days < 30) return `через ${days} дн`;
  if (days < 365) return `через ${Math.round(days / 30)} міс`;
  return `через ${(days / 365).toFixed(1).replace(/\.0$/, "")} р`;
}

export function shuffleSession(session: Session, random: () => number = Math.random): Session {
  const items = session.items.slice();
  for (let i = items.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [items[i], items[j]] = [items[j]!, items[i]!];
  }
  return { ...session, items };
}

export function sessionProgress(session: Session): number {
  const total = session.reviewed + session.due + session.fresh;
  return total === 0 ? 0 : session.reviewed / total;
}

export function pileDepth(remaining: number): number {
  return Math.max(0, Math.min(3, remaining - 1));
}

const DAY_MS = 86_400_000;

export function daysSince(iso: string | null, now: Date = new Date()): number | null {
  if (!iso) return null;
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return null;
  return Math.max(0, Math.floor((now.getTime() - t) / DAY_MS));
}

export function formatSeen(iso: string | null, now: Date = new Date()): string {
  const days = daysSince(iso, now);
  if (days === null) return "ще не бачили";
  if (days === 0) return "бачили сьогодні";
  if (days === 1) return "бачили вчора";
  if (days < 30) return `бачили ${days} ${dayWord(days)} тому`;
  if (days < 365) {
    const months = Math.round(days / 30);
    return `бачили ${months} ${monthWord(months)} тому`;
  }
  const years = Math.round(days / 365);
  return `бачили ${years} ${yearWord(years)} тому`;
}

function pick(n: number, one: string, few: string, many: string): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return one;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few;
  return many;
}

const dayWord = (n: number) => pick(n, "день", "дні", "днів");
const monthWord = (n: number) => pick(n, "місяць", "місяці", "місяців");
const yearWord = (n: number) => pick(n, "рік", "роки", "років");

export const ALGORITHMS: { id: Algorithm; label: string; hint: string }[] = [
  { id: "auto", label: "за замовчуванням", hint: "система обирає сама" },
  { id: "fsrs", label: "FSRS", hint: "модель пам'яті: стабільність і складність кожної картки, найточніші інтервали" },
  { id: "sm2", label: "SM-2", hint: "класика SuperMemo та Anki: коефіцієнт легкості й зростаючі інтервали" },
  { id: "leitner", label: "Лейтнер", hint: "коробки 1, 3, 7, 14, 30… днів: «знаю» — далі, «ще раз» — на початок" },
];

export function algorithmLabel(id: Algorithm): string {
  return ALGORITHMS.find((a) => a.id === id)?.label ?? id;
}
