const ERRORS: Record<string, string> = {
  cancelled: "Вхід скасовано.",
  expired: "Сторінка входу застаріла, спробуйте ще раз.",
  rejected: "Google не підтвердив вхід, спробуйте ще раз.",
  failed: "Не вдалося увійти, спробуйте пізніше.",
};

export function authErrorMessage(search: string): string | null {
  const reason = new URLSearchParams(search).get("auth_error");
  if (!reason) return null;
  return ERRORS[reason] ?? ERRORS.failed!;
}

export function withoutAuthError(url: string): string {
  const parsed = new URL(url, "http://local");
  parsed.searchParams.delete("auth_error");
  const query = parsed.searchParams.toString();
  return parsed.pathname + (query ? `?${query}` : "") + parsed.hash;
}

export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  const letters = parts.slice(0, 2).map((p) => Array.from(p)[0] ?? "");
  return letters.join("").toUpperCase() || "?";
}
