import type { Grade, Queue, QueueItem } from "./api";

export const GRADES: readonly { grade: Grade; label: string; key: string }[] = [
  { grade: "again", label: "знову", key: "1" },
  { grade: "hard", label: "важко", key: "2" },
  { grade: "good", label: "добре", key: "3" },
  { grade: "easy", label: "легко", key: "4" },
];

export function gradeForKey(key: string): Grade | null {
  if (key === "Enter" || key === " ") return "good";
  return GRADES.find((g) => g.key === key)?.grade ?? null;
}

export type Session = {
  items: QueueItem[];
  due: number;
  fresh: number;
  waiting: number;
  reviewed: number;
};

export function startSession(queue: Queue, reviewed = 0): Session {
  return {
    items: queue.cards,
    due: queue.due,
    fresh: queue.new,
    waiting: Math.max(0, queue.newTotal - queue.new),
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

// Shuffles the cards still waiting in the session. Order inside one batch does not
// change scheduling: every card is already due, so this only breaks rote sequence.
export function shuffleSession(session: Session, random: () => number = Math.random): Session {
  const items = session.items.slice();
  for (let i = items.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [items[i], items[j]] = [items[j]!, items[i]!];
  }
  return { ...session, items };
}

// Share of the session already answered, 0..1; due and fresh count what is left.
export function sessionProgress(session: Session): number {
  const total = session.reviewed + session.due + session.fresh;
  return total === 0 ? 0 : session.reviewed / total;
}

// How many cards to draw behind the current one: the visible thickness of the pile.
export function pileDepth(remaining: number): number {
  return Math.max(0, Math.min(3, remaining - 1));
}
