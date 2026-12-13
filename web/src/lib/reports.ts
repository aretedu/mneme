import type { Report } from "./api";

const SEVERITY = ["дрібниця", "незручно", "заважає", "блокує"];

export function severityLabel(score: number | undefined): string | null {
  if (score === undefined || score < 0.5) return null;
  return SEVERITY[Math.min(SEVERITY.length - 1, Math.round(score))] ?? null;
}

export function sortReports(list: Report[], by: "new" | "severe"): Report[] {
  if (by === "new") return list;
  return [...list].sort((a, b) => (b.context.severity ?? 0) - (a.context.severity ?? 0) || b.createdAt.localeCompare(a.createdAt));
}
