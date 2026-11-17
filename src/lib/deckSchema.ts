export type JsonPath = (string | number)[];

export type Issue = {
  path: JsonPath;
  message: string;
  key?: boolean;
};

export type DeckMode = "edit" | "import";

export const LIMITS = {
  cards: 5000,
  field: 5000,
  name: 200,
  description: 5000,
  links: 100,
};

const ROOT_KEYS = ["format", "version", "deck", "cards"];
const DECK_KEYS = ["name", "description"];
const CARD_KEYS = ["id", "question", "answer", "front", "back", "image"];
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const NIL = "00000000-0000-0000-0000-000000000000";

type Json = null | boolean | number | string | Json[] | { [key: string]: Json };

function isObject(value: unknown): value is Record<string, Json> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function length(text: string): number {
  return [...text].length;
}

export function imageProblem(raw: string): string | null {
  const value = raw.trim();
  if (value === "") return null;
  if (UUID.test(value)) return value === NIL ? "id файлу не може бути нульовим" : null;
  if (value.length > 2048) return "посилання задовге";
  let url: URL;
  try {
    url = new URL(value);
  } catch {
    return "фото — це id файлу з бібліотеки або https-посилання";
  }
  if (url.protocol !== "https:") return "посилання має починатися з https://";
  if (url.username || url.password) return "посилання не може містити логін чи пароль";
  if (url.port && url.port !== "443") return "посилання не може мати порт";
  const host = url.hostname.toLowerCase();
  if (host === "localhost" || host.endsWith(".localhost") || host.endsWith(".internal") || host.endsWith(".local")) {
    return "посилання веде у приватну мережу";
  }
  return null;
}

function unknownKeys(value: Record<string, Json>, allowed: string[], path: JsonPath, issues: Issue[]) {
  for (const key of Object.keys(value)) {
    if (!allowed.includes(key)) issues.push({ path: [...path, key], key: true, message: `невідоме поле «${key}»` });
  }
}

function text(value: Json | undefined, path: JsonPath, issues: Issue[], max: number): string | null {
  if (value === undefined) return null;
  if (typeof value !== "string") {
    issues.push({ path, message: "має бути рядком" });
    return null;
  }
  if (value.includes("\u0000")) issues.push({ path, message: "містить недопустимий символ" });
  if (length(value.trim()) > max) issues.push({ path, message: `довше за ${max} символів` });
  return value;
}

function side(card: Record<string, Json>, textKey: string, docKey: string, path: JsonPath, issues: Issue[], empty: string) {
  const plain = text(card[textKey], [...path, textKey], issues, LIMITS.field);
  const doc = card[docKey];
  if (doc !== undefined && doc !== null) {
    if (!isObject(doc) || !Array.isArray(doc.blocks)) {
      issues.push({ path: [...path, docKey], message: "має бути документом { \"blocks\": [ … ] }" });
    }
    return;
  }
  if (!plain || plain.trim() === "") {
    issues.push({ path: card[textKey] === undefined ? path : [...path, textKey], message: empty });
  }
}

export function validateDeck(value: unknown, mode: DeckMode): Issue[] {
  const issues: Issue[] = [];
  if (!isObject(value)) return [{ path: [], message: "документ має бути об'єктом { … }" }];
  unknownKeys(value, ROOT_KEYS, [], issues);
  if (value.format !== "mneme-deck") issues.push({ path: value.format === undefined ? [] : ["format"], message: 'format має бути "mneme-deck"' });
  if (value.version !== 1) issues.push({ path: value.version === undefined ? [] : ["version"], message: "version має бути 1" });

  const deck = value.deck;
  if (!isObject(deck)) {
    issues.push({ path: deck === undefined ? [] : ["deck"], message: 'потрібен об\'єкт deck з полем "name"' });
  } else {
    unknownKeys(deck, DECK_KEYS, ["deck"], issues);
    const name = text(deck.name, ["deck", "name"], issues, LIMITS.name);
    if (mode === "edit" && (name === null || name.trim() === "")) {
      issues.push({ path: deck.name === undefined ? ["deck"] : ["deck", "name"], message: "назва колоди порожня" });
    }
    text(deck.description, ["deck", "description"], issues, LIMITS.description);
  }

  const cards = value.cards;
  if (!Array.isArray(cards)) {
    issues.push({ path: cards === undefined ? [] : ["cards"], message: "cards має бути масивом [ … ]" });
    return issues;
  }
  if (cards.length > LIMITS.cards) issues.push({ path: ["cards"], message: `більше ніж ${LIMITS.cards} карток` });
  if (mode === "import" && cards.length === 0) issues.push({ path: ["cards"], message: "немає жодної картки" });

  const ids = new Map<string, number>();
  const links = new Set<string>();
  cards.forEach((card, i) => {
    const path: JsonPath = ["cards", i];
    if (!isObject(card)) {
      issues.push({ path, message: `картка ${i + 1} має бути об'єктом` });
      return;
    }
    unknownKeys(card, CARD_KEYS, path, issues);
    side(card, "question", "front", path, issues, "питання порожнє");
    side(card, "answer", "back", path, issues, "відповідь порожня");
    if (card.id !== undefined && mode === "edit") {
      const id = typeof card.id === "string" ? card.id.trim().toLowerCase() : "";
      if (!UUID.test(id) || id === NIL) {
        issues.push({ path: [...path, "id"], message: "id не схожий на id картки; приберіть його, щоб створити нову" });
      } else if (ids.has(id)) {
        issues.push({ path: [...path, "id"], message: `цей id уже має картка ${ids.get(id)! + 1}` });
      } else {
        ids.set(id, i);
      }
    }
    if (card.image !== undefined) {
      if (typeof card.image !== "string") {
        issues.push({ path: [...path, "image"], message: "має бути рядком" });
      } else {
        const problem = imageProblem(card.image);
        if (problem) issues.push({ path: [...path, "image"], message: problem });
        else if (!UUID.test(card.image.trim()) && card.image.trim()) links.add(card.image.trim());
      }
    }
  });
  if (links.size > LIMITS.links) issues.push({ path: ["cards"], message: `більше ніж ${LIMITS.links} різних посилань на фото` });
  return issues;
}

export function formatJson(text: string): string | null {
  try {
    return JSON.stringify(JSON.parse(text), null, 2) + "\n";
  } catch {
    return null;
  }
}
