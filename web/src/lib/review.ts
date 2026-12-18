import type { Algorithm, Grade, ReviewSession } from "./api";

export const GRADES: readonly { grade: Grade; label: string; key: string }[] = [
  { grade: "again", label: "не знаю", key: "1" },
  { grade: "good", label: "знаю", key: "2" },
];

const KEYS: Record<string, Grade> = {
  "1": "again",
  ArrowLeft: "again",
  "2": "good",
  ArrowRight: "good",
  Enter: "good",
  " ": "good",
};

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

export function sessionProgress(session: ReviewSession): number {
  const total = session.reviewed + session.due + session.new + session.repeats;
  return total === 0 ? 0 : session.reviewed / total;
}

export function isUndoKey(e: Pick<KeyboardEvent, "key" | "ctrlKey" | "metaKey">): boolean {
  if (e.key === "Backspace") return !e.ctrlKey && !e.metaKey;
  return (e.ctrlKey || e.metaKey) && (e.key === "z" || e.key === "Z" || e.key === "я" || e.key === "Я");
}

export function pileDepth(remaining: number): number {
  return Math.max(0, Math.min(3, remaining - 1));
}

export const ALGORITHMS: { id: Algorithm; label: string; hint: string }[] = [
  { id: "auto", label: "за замовчуванням", hint: "система обирає сама" },
  { id: "fsrs", label: "FSRS", hint: "модель пам'яті: стабільність і складність кожної картки, найточніші інтервали" },
  { id: "sm2", label: "SM-2", hint: "класика SuperMemo та Anki: коефіцієнт легкості й зростаючі інтервали" },
  { id: "leitner", label: "Лейтнер", hint: "коробки 1, 3, 7, 14, 30… днів: «знаю» — далі, «не знаю» — на початок" },
];

export function algorithmLabel(id: Algorithm): string {
  return ALGORITHMS.find((a) => a.id === id)?.label ?? id;
}
