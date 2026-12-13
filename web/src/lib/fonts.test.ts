import { describe, expect, it } from "vitest";
import { DEFAULT_DISPLAY, DEFAULT_FONT, FONTS, allFonts, customFont, fontById, googleFont, parseChoice, parsePrefs, stack, step, visibleFonts } from "./fonts";

describe("fonts", () => {
  it("has unique ids and at least thirty fonts", () => {
    expect(new Set(FONTS.map((f) => f.id)).size).toBe(FONTS.length);
    expect(FONTS.length).toBeGreaterThanOrEqual(30);
  });

  it("parses stored choices and falls back on unknown ids", () => {
    expect(parseChoice(null)).toEqual({ text: DEFAULT_FONT, display: DEFAULT_DISPLAY });
    expect(parseChoice("{oops")).toEqual({ text: DEFAULT_FONT, display: DEFAULT_DISPLAY });
    expect(parseChoice('{"text":"lora","display":"nope"}')).toEqual({ text: "lora", display: DEFAULT_DISPLAY });
  });

  it("cycles through the list", () => {
    const last = FONTS[FONTS.length - 1]!.id;
    expect(step(FONTS[0]!.id, -1)).toBe(last);
    expect(step(last, 1)).toBe(FONTS[0]!.id);
    expect(step("unknown", 1)).toBe(FONTS[1]!.id);
  });

  it("builds a css stack with a fallback of the same kind", () => {
    expect(stack(fontById("lora"))).toBe('"Lora Variable", Georgia, "Times New Roman", serif');
    expect(fontById("missing").id).toBe(DEFAULT_FONT);
  });

  it("defaults to Geologica text and Playfair Display headings", () => {
    expect(DEFAULT_FONT).toBe("geologica");
    expect(DEFAULT_DISPLAY).toBe("playfair-display");
  });

  it("reads Google Fonts links and plain names", () => {
    const url = "https://fonts.googleapis.com/css2?family=Fira+Sans:wght@400;700&display=swap";
    expect(googleFont("https://fonts.google.com/specimen/Fira+Sans")).toEqual({ family: "Fira Sans", url });
    expect(googleFont("https://fonts.google.com/specimen/Fira+Sans?query=fira")?.family).toBe("Fira Sans");
    expect(googleFont("https://fonts.googleapis.com/css2?family=Fira+Sans:ital,wght@0,400&display=swap")?.family).toBe("Fira Sans");
    expect(googleFont("  Fira   Sans ")?.url).toBe(url);
    expect(googleFont("https://evil.example/specimen/Fira+Sans")).toBeNull();
    expect(googleFont("Fira\"; } body {")).toBeNull();
    expect(googleFont("")).toBeNull();
  });

  it("orders starred fonts first and drops hidden ones", () => {
    const prefs = { custom: [customFont("Fira Sans", googleFont("Fira Sans")!.url)], starred: ["google:fira-sans", "lora"], hidden: ["inter"] };
    const ids = visibleFonts(prefs).map((f) => f.id);
    expect(ids.slice(0, 2)).toEqual(["lora", "google:fira-sans"]);
    expect(ids).not.toContain("inter");
    expect(ids).toHaveLength(FONTS.length);
    expect(parseChoice('{"text":"google:fira-sans","display":"lora"}', allFonts(prefs))).toEqual({ text: "google:fira-sans", display: "lora" });
  });

  it("parses stored preferences defensively", () => {
    const prefs = parsePrefs('[{"family":"Fira Sans","kind":"serif"},{"family":"<x>"},7]', '["lora",3]', "nope");
    expect(prefs.custom).toEqual([customFont("Fira Sans", googleFont("Fira Sans")!.url, "serif")]);
    expect(prefs.starred).toEqual(["lora"]);
    expect(prefs.hidden).toEqual([]);
  });
});
