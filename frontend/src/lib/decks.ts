import type { Deck } from "./api";

const keyFor = (userId: string) => `mneme.deck.${userId}`;

export function loadSelectedDeck(userId: string): string | null {
  try {
    return localStorage.getItem(keyFor(userId));
  } catch {
    return null;
  }
}

export function saveSelectedDeck(userId: string, deckId: string | null): void {
  try {
    if (deckId) localStorage.setItem(keyFor(userId), deckId);
    else localStorage.removeItem(keyFor(userId));
  } catch {
    return;
  }
}

export function pickDeck(decks: readonly Deck[], preferred: string | null): string | null {
  if (preferred && decks.some((d) => d.id === preferred)) return preferred;
  return decks[0]?.id ?? null;
}
