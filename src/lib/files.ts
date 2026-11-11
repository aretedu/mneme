import type { TransferFormat } from "./api";

export const IMAGE_TYPES = ["image/jpeg", "image/png", "image/webp"];
export const MAX_IMAGE_BYTES = 10 * 1024 * 1024;

const FORMATS: Record<string, TransferFormat> = {
  csv: "csv",
  tsv: "tsv",
  txt: "tsv",
  json: "json",
  yaml: "yaml",
  yml: "yaml",
  zip: "zip",
};

export function formatOf(filename: string): TransferFormat | null {
  const dot = filename.lastIndexOf(".");
  if (dot < 0) return null;
  return FORMATS[filename.slice(dot + 1).toLowerCase()] ?? null;
}

export function baseName(filename: string): string {
  const dot = filename.lastIndexOf(".");
  const base = (dot > 0 ? filename.slice(0, dot) : filename).replace(/[_-]+/g, " ").trim();
  return base.slice(0, 200);
}

export function imageProblem(file: File): string | null {
  if (!IMAGE_TYPES.includes(file.type)) return "Підходять лише JPEG, PNG або WebP.";
  if (file.size > MAX_IMAGE_BYTES) return "Фото більше за 10 МБ.";
  return null;
}

export function sharedToken(pathname: string): string | null {
  const match = /^\/shared\/([A-Za-z0-9_-]{20,128})\/?$/.exec(pathname);
  return match ? match[1]! : null;
}

export function shareLink(origin: string, token: string): string {
  return `${origin}/shared/${encodeURIComponent(token)}`;
}
