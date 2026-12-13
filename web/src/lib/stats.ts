const MONTHS = ["січ", "лют", "бер", "кві", "тра", "чер", "лип", "сер", "вер", "жов", "лис", "гру"];

export function dayLabel(date: string): string {
  const [, month, day] = date.split("-").map(Number);
  if (!month || !day) return date;
  return `${day} ${MONTHS[month - 1] ?? ""}`.trim();
}

export function percent(value: number | null): string {
  if (value === null) return "—";
  return `${Math.round(value * 100)}%`;
}

export function niceMax(value: number): number {
  if (value <= 0) return 4;
  const step = 10 ** Math.floor(Math.log10(value));
  for (const factor of [1, 2, 2.5, 5, 10]) {
    const candidate = factor * step;
    if (candidate >= value) return candidate;
  }
  return 10 * step;
}

export function ticks(max: number): number[] {
  const top = niceMax(max);
  return [0, top / 2, top];
}
