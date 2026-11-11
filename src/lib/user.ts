const KEY = "mneme.userId";
const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const NIL = "00000000-0000-0000-0000-000000000000";

export function isValidUserId(id: string): boolean {
  return UUID_RE.test(id) && id !== NIL;
}

export function loadUserId(): string {
  try {
    const saved = localStorage.getItem(KEY);
    if (saved && isValidUserId(saved)) return saved;
  } catch {
    // storage unavailable: fall through to a fresh id
  }
  const id = crypto.randomUUID();
  saveUserId(id);
  return id;
}

export function saveUserId(id: string): void {
  try {
    localStorage.setItem(KEY, id);
  } catch {
    // ignore
  }
}
