export type FontKind = "sans" | "serif" | "monospace";

export type Font = {
  id: string;
  name: string;
  family: string;
  kind: FontKind;
  load: () => Promise<unknown>;
};

export const FONTS: readonly Font[] = [
  { id: "golos-text", name: "Golos Text", family: "Golos Text Variable", kind: "sans", load: () => Promise.resolve() },
  { id: "inter", name: "Inter", family: "Inter Variable", kind: "sans", load: () => import("@fontsource-variable/inter") },
  { id: "inter-tight", name: "Inter Tight", family: "Inter Tight Variable", kind: "sans", load: () => import("@fontsource-variable/inter-tight") },
  { id: "onest", name: "Onest", family: "Onest Variable", kind: "sans", load: () => import("@fontsource-variable/onest") },
  { id: "geologica", name: "Geologica", family: "Geologica Variable", kind: "sans", load: () => import("@fontsource-variable/geologica") },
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
  { id: "alumni-sans", name: "Alumni Sans", family: "Alumni Sans Variable", kind: "sans", load: () => Promise.resolve() },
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
  { id: "playfair-display", name: "Playfair Display", family: "Playfair Display Variable", kind: "serif", load: () => import("@fontsource-variable/playfair-display") },
  { id: "jetbrains-mono", name: "JetBrains Mono", family: "JetBrains Mono Variable", kind: "monospace", load: () => import("@fontsource-variable/jetbrains-mono") },
];

export const DEFAULT_FONT = "golos-text";
export const DEFAULT_DISPLAY = "alumni-sans";

const STORAGE_KEY = "mneme.font";

export type FontChoice = { text: string; display: string };

const FALLBACK: Record<FontKind, string> = {
  sans: 'system-ui, -apple-system, "Segoe UI", sans-serif',
  serif: 'Georgia, "Times New Roman", serif',
  monospace: "ui-monospace, Menlo, monospace",
};

export function fontById(id: string): Font {
  return FONTS.find((f) => f.id === id) ?? FONTS[0]!;
}

export function stack(font: Font): string {
  return `"${font.family}", ${FALLBACK[font.kind]}`;
}

export function parseChoice(raw: string | null): FontChoice {
  const fallback = { text: DEFAULT_FONT, display: DEFAULT_DISPLAY };
  if (!raw) return fallback;
  try {
    const value = JSON.parse(raw) as Partial<FontChoice>;
    const known = (id: unknown, def: string) => (typeof id === "string" && FONTS.some((f) => f.id === id) ? id : def);
    return { text: known(value.text, DEFAULT_FONT), display: known(value.display, DEFAULT_DISPLAY) };
  } catch {
    return fallback;
  }
}

export function loadChoice(): FontChoice {
  try {
    return parseChoice(window.localStorage.getItem(STORAGE_KEY));
  } catch {
    return parseChoice(null);
  }
}

export function saveChoice(choice: FontChoice) {
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(choice));
  } catch {
    return;
  }
}

export async function applyChoice(choice: FontChoice) {
  const text = fontById(choice.text);
  const display = fontById(choice.display);
  await Promise.all([text.load(), display.load()]);
  const root = document.documentElement.style;
  root.setProperty("--sans", stack(text));
  root.setProperty("--display", stack(display));
}

export function step(id: string, delta: number): string {
  const i = FONTS.findIndex((f) => f.id === id);
  const next = (Math.max(0, i) + delta + FONTS.length) % FONTS.length;
  return FONTS[next]!.id;
}
