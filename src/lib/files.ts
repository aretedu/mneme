export const IMAGE_TYPES = ["image/jpeg", "image/png", "image/webp"];
export const MAX_IMAGE_BYTES = 10 * 1024 * 1024;

export const MAX_DOCUMENT_BYTES = 2 * 1024 * 1024;

export function documentFileProblem(file: File): string | null {
  if (!/\.json$/i.test(file.name) && file.type !== "application/json") return "Підходять лише файли .json.";
  if (file.size > MAX_DOCUMENT_BYTES) return "Файл більший за 2 МБ.";
  return null;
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
