import type { ChatPage, ChatPending } from "./api";
import type { Route } from "./route";

export function chatPage(route: Route): ChatPage {
  switch (route.page) {
    case "deck":
      return { route: `deck/${route.tab}`, deckId: route.deck };
    case "registry":
      return { route: `registry/${route.section}` };
    case "library":
      return { route: `library/${route.section}` };
    case "poem":
      return { route: `poem/${route.tab}` };
    case "decks":
      return { route: route.folder ? "decks/folder" : "decks" };
    default:
      return { route: route.page };
  }
}

export function pendingQuestion(p: ChatPending): string {
  return p.kind === "delete_deck" ? `Видалити набір «${p.deck}»?` : `Видалити ${p.cards} ${cardsWord(p.cards)} з набору «${p.deck}»?`;
}

export function cardsWord(n: number): string {
  const tens = n % 100;
  const ones = n % 10;
  if (tens >= 11 && tens <= 14) return "карток";
  if (ones === 1) return "картку";
  if (ones >= 2 && ones <= 4) return "картки";
  return "карток";
}

export function expired(p: ChatPending, now: Date): boolean {
  return Date.parse(p.expiresAt) <= now.getTime();
}
