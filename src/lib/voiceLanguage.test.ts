import { describe, expect, it } from "vitest";
import type { Character, Voice } from "./api";
import { detectLanguage, dominantLanguage, mismatchWarning, voiceLanguage } from "./voiceLanguage";

const voice = (id: string, language: string): Voice => ({ id, name: id, language, gender: "female", license: "", source: "" });
const character = (id: string, voiceId: string): Character =>
  ({ id, name: id, voice: voiceId, params: { speed: 1, pitch: 0, pause: 0, expressiveness: 0.5 }, public: false, publishedAt: null, copies: 0, origin: null }) as Character;

describe("voice language", () => {
  it("detects the script of a text", () => {
    expect(detectLanguage("кіт")).toBe("uk");
    expect(detectLanguage("give up")).toBe("en");
    expect(detectLanguage("1989")).toBeNull();
    expect(detectLanguage("Ньютон (Newton)")).toBe("uk");
  });

  it("finds the dominant language of a deck side", () => {
    expect(dominantLanguage(["cat", "dog", "кіт"])).toBe("en");
    expect(dominantLanguage(["", "42"])).toBeNull();
  });

  it("resolves voices and characters to their language", () => {
    const voices = [voice("uk-lada", "uk"), voice("en-joe", "en")];
    const characters = [character("c1", "en-joe")];
    expect(voiceLanguage("voice:uk-lada", voices, characters)).toBe("uk");
    expect(voiceLanguage("character:c1", voices, characters)).toBe("en");
    expect(voiceLanguage("", voices, characters)).toBeNull();
    expect(voiceLanguage("character:missing", voices, characters)).toBeNull();
  });

  it("warns only on a mismatch", () => {
    expect(mismatchWarning("Питання", "uk", "en", "персонаж «Joe»")).toContain("українською");
    expect(mismatchWarning("Питання", "uk", "uk", "персонаж")).toBeNull();
    expect(mismatchWarning("Питання", null, "en", "персонаж")).toBeNull();
  });
});
