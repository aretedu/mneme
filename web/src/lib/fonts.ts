export type FontKind = "sans" | "serif" | "monospace";

export type Font = {
  id: string;
  name: string;
  family: string;
  kind: FontKind;
  load: () => Promise<unknown>;
};

export const FONTS: readonly Font[] = [
  { id: "golos-text", name: "Golos Text", family: "Golos Text Variable", kind: "sans", load: () => import("@fontsource-variable/golos-text") },
  { id: "inter", name: "Inter", family: "Inter Variable", kind: "sans", load: () => import("@fontsource-variable/inter") },
  { id: "inter-tight", name: "Inter Tight", family: "Inter Tight Variable", kind: "sans", load: () => import("@fontsource-variable/inter-tight") },
  { id: "onest", name: "Onest", family: "Onest Variable", kind: "sans", load: () => import("@fontsource-variable/onest") },
  { id: "geologica", name: "Geologica", family: "Geologica Variable", kind: "sans", load: () => Promise.resolve() },
  { id: "commissioner", name: "Commissioner", family: "Commissioner Variable", kind: "sans", load: () => import("@fontsource-variable/commissioner") },
  { id: "manrope", name: "Manrope", family: "Manrope Variable", kind: "sans", load: () => import("@fontsource-variable/manrope") },
  { id: "rubik", name: "Rubik", family: "Rubik Variable", kind: "sans", load: () => import("@fontsource-variable/rubik") },
  { id: "montserrat", name: "Montserrat", family: "Montserrat Variable", kind: "sans", load: () => import("@fontsource-variable/montserrat") },
  { id: "raleway", name: "Raleway", family: "Raleway Variable", kind: "sans", load: () => import("@fontsource-variable/raleway") },
  { id: "nunito", name: "Nunito", family: "Nunito Variable", kind: "sans", load: () => import("@fontsource-variable/nunito") },
  { id: "open-sans", name: "Open Sans", family: "Open Sans Variable", kind: "sans", load: () => import("@fontsource-variable/open-sans") },
  { id: "roboto", name: "Roboto", family: "Roboto Variable", kind: "sans", load: () => import("@fontsource-variable/roboto") },
  { id: "noto-sans", name: "Noto Sans", family: "Noto Sans Variable", kind: "sans", load: () => import("@fontsource-variable/noto-sans") },
  { id: "source-sans-3", name: "Source Sans 3", family: "Source Sans 3 Variable", kind: "sans", load: () => import("@fontsource-variable/source-sans-3") },
  { id: "ibm-plex-sans", name: "IBM Plex Sans", family: "IBM Plex Sans Variable", kind: "sans", load: () => import("@fontsource-variable/ibm-plex-sans") },
  { id: "jost", name: "Jost", family: "Jost Variable", kind: "sans", load: () => import("@fontsource-variable/jost") },
  { id: "exo-2", name: "Exo 2", family: "Exo 2 Variable", kind: "sans", load: () => import("@fontsource-variable/exo-2") },
  { id: "comfortaa", name: "Comfortaa", family: "Comfortaa Variable", kind: "sans", load: () => import("@fontsource-variable/comfortaa") },
  { id: "unbounded", name: "Unbounded", family: "Unbounded Variable", kind: "sans", load: () => import("@fontsource-variable/unbounded") },
  { id: "oswald", name: "Oswald", family: "Oswald Variable", kind: "sans", load: () => import("@fontsource-variable/oswald") },
  { id: "alumni-sans", name: "Alumni Sans", family: "Alumni Sans Variable", kind: "sans", load: () => import("@fontsource-variable/alumni-sans") },
  { id: "pt-sans", name: "PT Sans", family: "PT Sans", kind: "sans", load: () => Promise.all([import("@fontsource/pt-sans/400.css"), import("@fontsource/pt-sans/700.css")]) },
  { id: "ubuntu", name: "Ubuntu", family: "Ubuntu", kind: "sans", load: () => Promise.all([import("@fontsource/ubuntu/400.css"), import("@fontsource/ubuntu/700.css")]) },
  { id: "arsenal", name: "Arsenal", family: "Arsenal", kind: "sans", load: () => Promise.all([import("@fontsource/arsenal/400.css"), import("@fontsource/arsenal/700.css")]) },
  { id: "philosopher", name: "Philosopher", family: "Philosopher", kind: "sans", load: () => Promise.all([import("@fontsource/philosopher/400.css"), import("@fontsource/philosopher/700.css")]) },
  { id: "lora", name: "Lora", family: "Lora Variable", kind: "serif", load: () => import("@fontsource-variable/lora") },
  { id: "literata", name: "Literata", family: "Literata Variable", kind: "serif", load: () => import("@fontsource-variable/literata") },
  { id: "merriweather", name: "Merriweather", family: "Merriweather Variable", kind: "serif", load: () => import("@fontsource-variable/merriweather") },
  { id: "noto-serif", name: "Noto Serif", family: "Noto Serif Variable", kind: "serif", load: () => import("@fontsource-variable/noto-serif") },
  { id: "pt-serif", name: "PT Serif", family: "PT Serif", kind: "serif", load: () => Promise.all([import("@fontsource/pt-serif/400.css"), import("@fontsource/pt-serif/700.css")]) },
  { id: "roboto-slab", name: "Roboto Slab", family: "Roboto Slab Variable", kind: "serif", load: () => import("@fontsource-variable/roboto-slab") },
  { id: "alegreya", name: "Alegreya", family: "Alegreya Variable", kind: "serif", load: () => import("@fontsource-variable/alegreya") },
  { id: "eb-garamond", name: "EB Garamond", family: "EB Garamond Variable", kind: "serif", load: () => import("@fontsource-variable/eb-garamond") },
  { id: "cormorant", name: "Cormorant", family: "Cormorant Variable", kind: "serif", load: () => import("@fontsource-variable/cormorant") },
  { id: "playfair-display", name: "Playfair Display", family: "Playfair Display Variable", kind: "serif", load: () => Promise.resolve() },
  { id: "jetbrains-mono", name: "JetBrains Mono", family: "JetBrains Mono Variable", kind: "monospace", load: () => import("@fontsource-variable/jetbrains-mono") },
];

export const DEFAULT_FONT = "geologica";
export const DEFAULT_DISPLAY = "playfair-display";

const CHOICE_KEY = "mneme.font";
const CUSTOM_KEY = "mneme.fonts.custom";
const STARRED_KEY = "mneme.fonts.starred";
const HIDDEN_KEY = "mneme.fonts.hidden";

export type FontChoice = { text: string; display: string };

export type CustomFont = { id: string; name: string; family: string; kind: FontKind; url: string };

export type FontPrefs = { custom: CustomFont[]; starred: string[]; hidden: string[] };

const FALLBACK: Record<FontKind, string> = {
  sans: 'system-ui, -apple-system, "Segoe UI", sans-serif',
  serif: 'Georgia, "Times New Roman", serif',
  monospace: "ui-monospace, Menlo, monospace",
};

const GOOGLE_CSS = "https://fonts.googleapis.com/css2";

export function googleFont(input: string): { family: string; url: string } | null {
  const raw = input.trim();
  if (!raw) return null;
  let family = raw;
  if (/^https?:\/\//i.test(raw)) {
    let url: URL;
    try {
      url = new URL(raw);
    } catch {
      return null;
    }
    if (url.hostname === "fonts.googleapis.com") {
      family = url.searchParams.get("family")?.split(":")[0] ?? "";
    } else if (url.hostname === "fonts.google.com") {
      const m = url.pathname.match(/^\/specimen\/([^/]+)/);
      family = m ? decodeURIComponent(m[1]!.replace(/\+/g, " ")) : "";
    } else {
      return null;
    }
  }
  family = family.replace(/\+/g, " ").replace(/\s+/g, " ").trim();
  if (!/^[\p{L}\p{N} ]{1,60}$/u.test(family)) return null;
  return { family, url: `${GOOGLE_CSS}?family=${encodeURIComponent(family).replace(/%20/g, "+")}:wght@400;700&display=swap` };
}

export function customFont(family: string, url: string, kind: FontKind = "sans"): CustomFont {
  return { id: `google:${family.toLowerCase().replace(/ /g, "-")}`, name: family, family, kind, url };
}

const linked = new Map<string, Promise<void>>();

function attach(href: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = href;
    link.onload = () => resolve();
    link.onerror = () => {
      link.remove();
      reject(new Error("шрифт не знайдено"));
    };
    document.head.append(link);
  });
}

export function loadCustom(font: CustomFont): Promise<void> {
  let pending = linked.get(font.url);
  if (!pending) {
    pending = attach(font.url)
      .catch(() => attach(font.url.replace(":wght@400;700", "")))
      .then(() => document.fonts.load(`16px "${font.family}"`))
      .then((faces) => {
        if (faces.length === 0) throw new Error("шрифт не знайдено");
      });
    pending.catch(() => linked.delete(font.url));
    linked.set(font.url, pending);
  }
  return pending;
}

export function allFonts(prefs: FontPrefs): Font[] {
  return [...FONTS, ...prefs.custom.map((c) => ({ id: c.id, name: c.name, family: c.family, kind: c.kind, load: () => loadCustom(c) }))];
}

export function visibleFonts(prefs: FontPrefs): Font[] {
  const starred = new Set(prefs.starred);
  const hidden = new Set(prefs.hidden);
  const list = allFonts(prefs).filter((f) => !hidden.has(f.id));
  return [...list.filter((f) => starred.has(f.id)), ...list.filter((f) => !starred.has(f.id))];
}

export function fontById(id: string, fonts: readonly Font[] = FONTS): Font {
  return fonts.find((f) => f.id === id) ?? FONTS.find((f) => f.id === DEFAULT_FONT)!;
}

export function stack(font: Font): string {
  return `"${font.family}", ${FALLBACK[font.kind]}`;
}

export function parseChoice(raw: string | null, fonts: readonly Font[] = FONTS): FontChoice {
  const fallback = { text: DEFAULT_FONT, display: DEFAULT_DISPLAY };
  if (!raw) return fallback;
  try {
    const value = JSON.parse(raw) as Partial<FontChoice>;
    const known = (id: unknown, def: string) => (typeof id === "string" && fonts.some((f) => f.id === id) ? id : def);
    return { text: known(value.text, DEFAULT_FONT), display: known(value.display, DEFAULT_DISPLAY) };
  } catch {
    return fallback;
  }
}

function strings(value: unknown): string[] {
  return Array.isArray(value) ? value.filter((v): v is string => typeof v === "string") : [];
}

export function parsePrefs(custom: string | null, starred: string | null, hidden: string | null): FontPrefs {
  const json = (raw: string | null): unknown => {
    try {
      return raw ? JSON.parse(raw) : null;
    } catch {
      return null;
    }
  };
  const list = Array.isArray(json(custom)) ? (json(custom) as unknown[]) : [];
  const fonts = list.flatMap((c) => {
    const v = c as Partial<CustomFont>;
    const parsed = typeof v.family === "string" ? googleFont(v.family) : null;
    if (!parsed) return [];
    const kind: FontKind = v.kind === "serif" || v.kind === "monospace" ? v.kind : "sans";
    return [customFont(parsed.family, parsed.url, kind)];
  });
  return { custom: fonts, starred: strings(json(starred)), hidden: strings(json(hidden)) };
}

function read(key: string): string | null {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, value: unknown) {
  try {
    window.localStorage.setItem(key, JSON.stringify(value));
  } catch {
    return;
  }
}

export function loadPrefs(): FontPrefs {
  return parsePrefs(read(CUSTOM_KEY), read(STARRED_KEY), read(HIDDEN_KEY));
}

export function savePrefs(prefs: FontPrefs) {
  write(CUSTOM_KEY, prefs.custom.map(({ family, kind }) => ({ family, kind })));
  write(STARRED_KEY, prefs.starred);
  write(HIDDEN_KEY, prefs.hidden);
}

export function loadChoice(fonts: readonly Font[] = FONTS): FontChoice {
  return parseChoice(read(CHOICE_KEY), fonts);
}

export function saveChoice(choice: FontChoice) {
  write(CHOICE_KEY, choice);
}

export async function applyChoice(choice: FontChoice, fonts: readonly Font[] = FONTS) {
  const text = fontById(choice.text, fonts);
  const display = fontById(choice.display, fonts);
  await Promise.allSettled([text.load(), display.load()]);
  const root = document.documentElement.style;
  root.setProperty("--sans", stack(text));
  root.setProperty("--display", stack(display));
}

export function step(id: string, delta: number, fonts: readonly Font[] = FONTS): string {
  const i = fonts.findIndex((f) => f.id === id);
  const next = (Math.max(0, i) + delta + fonts.length) % fonts.length;
  return fonts[next]!.id;
}
