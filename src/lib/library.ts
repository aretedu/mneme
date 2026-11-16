const UNITS = ["Б", "КБ", "МБ", "ГБ", "ТБ"];

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 Б";
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < UNITS.length - 1) {
    value /= 1024;
    unit++;
  }
  const digits = unit === 0 || value >= 100 || Number.isInteger(value) ? 0 : 1;
  const text = value.toLocaleString("uk-UA", { maximumFractionDigits: digits, minimumFractionDigits: 0 });
  return `${text} ${UNITS[unit]}`;
}

export function usageShare(used: number, quota: number): number {
  if (quota <= 0) return used > 0 ? 1 : 0;
  return Math.min(1, Math.max(0, used / quota));
}

export type UsageLevel = "ok" | "warn" | "full";

export function usageLevel(used: number, quota: number): UsageLevel {
  const share = usageShare(used, quota);
  if (share >= 1) return "full";
  if (share >= 0.9) return "warn";
  return "ok";
}

const SERVICES: Record<string, string> = {
  cards: "картки",
  audio: "озвучка",
};

export function serviceLabel(service: string): string {
  return SERVICES[service] ?? service;
}

export type FileKind = "image" | "audio" | "other";

export function kindOf(contentType: string): FileKind {
  if (contentType.startsWith("image/")) return "image";
  if (contentType.startsWith("audio/")) return "audio";
  return "other";
}

const dateFormat = new Intl.DateTimeFormat("uk-UA", { day: "numeric", month: "short", year: "numeric" });

export function fileDate(iso: string): string {
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? iso : dateFormat.format(date);
}
