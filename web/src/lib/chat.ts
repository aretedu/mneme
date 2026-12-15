import type { AskMode, ChatPage, ChatPending } from "./api";
import type { Route } from "./route";

export function chatPage(route: Route): ChatPage {
  switch (route.page) {
    case "deck":
      return { route: `deck/${route.tab}`, deckId: route.deck };
    case "registry":
      return { route: `registry/${route.section}` };
    case "library":
      return { route: `library/${route.section}` };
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

export const ASK_MODES: { id: AskMode; label: string; hint: string }[] = [
  { id: "guess", label: "одразу роби", hint: "асистент сам обере обсяг і рівень, а ви виправите набір" },
  { id: "brief", label: "мінімум питань", hint: "спитає лише тему чи кількість карток, якщо їх немає" },
  { id: "detailed", label: "детально", hint: "один раз спитає до трьох речей: рівень, обсяг, мову" },
];

const ASK_KEY = "mneme.chat.ask";

export function loadAsk(storage: Pick<Storage, "getItem"> | undefined = globalThis.localStorage): AskMode {
  const v = storage?.getItem(ASK_KEY);
  return ASK_MODES.some((m) => m.id === v) ? (v as AskMode) : "guess";
}

export function saveAsk(mode: AskMode, storage: Pick<Storage, "setItem"> | undefined = globalThis.localStorage): void {
  storage?.setItem(ASK_KEY, mode);
}

const PRIVACY_KEY = "mneme.chat.privacy-seen";

export function privacySeen(storage: Pick<Storage, "getItem"> | undefined = globalThis.localStorage): boolean {
  return storage?.getItem(PRIVACY_KEY) === "1";
}

export function markPrivacySeen(storage: Pick<Storage, "setItem"> | undefined = globalThis.localStorage): void {
  storage?.setItem(PRIVACY_KEY, "1");
}
