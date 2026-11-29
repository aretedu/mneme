import type { Character, Voice } from "./api";

export type Language = "uk" | "en";

const NAMES: Record<string, string> = { uk: "українська", en: "англійська" };
const IN: Record<string, string> = { uk: "українською", en: "англійською" };

export function languageName(language: string): string {
  return NAMES[language] ?? language;
}

export function detectLanguage(text: string): Language | null {
  let cyrillic = 0;
  let latin = 0;
  for (const ch of text) {
    if (/\p{Script=Cyrillic}/u.test(ch)) cyrillic++;
    else if (/[a-z]/i.test(ch)) latin++;
  }
  if (cyrillic + latin < 2) return null;
  return cyrillic >= latin ? "uk" : "en";
}

export function dominantLanguage(texts: readonly string[]): Language | null {
  const votes: Record<Language, number> = { uk: 0, en: 0 };
  for (const t of texts) {
    const lang = detectLanguage(t);
    if (lang) votes[lang]++;
  }
  if (votes.uk + votes.en === 0) return null;
  return votes.uk >= votes.en ? "uk" : "en";
}

export function voiceLanguage(value: string, voices: readonly Voice[], characters: readonly Character[]): string | null {
  if (value.startsWith("voice:")) return voices.find((v) => v.id === value.slice(6))?.language ?? null;
  if (value.startsWith("character:")) {
    const character = characters.find((c) => c.id === value.slice(10));
    return character ? (voices.find((v) => v.id === character.voice)?.language ?? null) : null;
  }
  return null;
}

export function characterLanguage(character: Character, voices: readonly Voice[]): string | null {
  return voices.find((v) => v.id === character.voice)?.language ?? null;
}

export function mismatchWarning(side: string, text: Language | null, voice: string | null, who: string): string | null {
  if (!text || !voice || text === voice) return null;
  return `${side} в наборі ${IN[text] ?? text}, а ${who} говорить ${IN[voice] ?? voice}: слова читатимуться з чужою вимовою або пропускатимуться. Оберіть голос ${IN[text] ?? text}.`;
}
