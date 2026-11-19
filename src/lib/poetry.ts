export const ACUTE = "\u0301";

const VOWELS = "аеєиіїоуюяёыэАЕЄИІЇОУЮЯЁЫЭaeiouyAEIOUY";
const APOSTROPHES = "'’ʼ`‘";

export type Line = { index: number; text: string };
export type Stanza = { index: number; key: string; lines: Line[] };
export type Word = { text: string; start: number; end: number };

export function isVowel(ch: string): boolean {
  return ch.length === 1 && VOWELS.includes(ch);
}

function isWordChar(ch: string): boolean {
  return ch === ACUTE || /[\p{L}\p{N}]/u.test(ch);
}

export function stanzasOf(text: string, keys: readonly string[] = []): Stanza[] {
  const stanzas: Stanza[] = [];
  let current: Line[] = [];
  let index = 0;
  const flush = () => {
    if (current.length === 0) return;
    stanzas.push({ index: stanzas.length, key: keys[stanzas.length] ?? "", lines: current });
    current = [];
  };
  for (const raw of text.split("\n")) {
    if (raw.trim() === "") {
      flush();
      continue;
    }
    current.push({ index: index++, text: raw });
  }
  flush();
  return stanzas;
}

export function linesOf(text: string): Line[] {
  return stanzasOf(text).flatMap((s) => s.lines);
}

export function words(line: string): Word[] {
  const chars = Array.from(line);
  const out: Word[] = [];
  let i = 0;
  while (i < chars.length) {
    if (!isWordChar(chars[i]!) || chars[i] === ACUTE) {
      i++;
      continue;
    }
    const start = i;
    while (i < chars.length) {
      const ch = chars[i]!;
      if (isWordChar(ch)) {
        i++;
        continue;
      }
      const next = chars[i + 1];
      if ((APOSTROPHES.includes(ch) || ch === "-") && next !== undefined && isWordChar(next) && next !== ACUTE) {
        i++;
        continue;
      }
      break;
    }
    out.push({ text: chars.slice(start, i).join(""), start, end: i });
  }
  return out;
}

export type Segment = { text: string; word: Word | null; order: number };

export function segments(line: string): Segment[] {
  const chars = Array.from(line);
  const out: Segment[] = [];
  let at = 0;
  words(line).forEach((w, order) => {
    if (w.start > at) out.push({ text: chars.slice(at, w.start).join(""), word: null, order: -1 });
    out.push({ text: w.text, word: w, order });
    at = w.end;
  });
  if (at < chars.length) out.push({ text: chars.slice(at).join(""), word: null, order: -1 });
  return out;
}

export function stripStress(s: string): string {
  return s.split(ACUTE).join("");
}

export function vowelIndexes(word: string): number[] {
  return Array.from(stripStress(word)).flatMap((ch, i) => (isVowel(ch) ? [i] : []));
}

export function stressedIndexes(word: string): number[] {
  const out: number[] = [];
  let n = 0;
  for (const ch of Array.from(word)) {
    if (ch === ACUTE) out.push(n - 1);
    else n++;
  }
  return out;
}

export function needsStress(word: string): boolean {
  return stressedIndexes(word).length === 0 && vowelIndexes(word).length > 1;
}

export function withStress(word: string, positions: readonly number[]): string {
  return Array.from(stripStress(word))
    .map((ch, i) => (positions.includes(i) && isVowel(ch) ? ch + ACUTE : ch))
    .join("");
}

export function replaceInLine(text: string, lineIndex: number, start: number, end: number, replacement: string): string {
  let n = -1;
  return text
    .split("\n")
    .map((line) => {
      if (line.trim() === "") return line;
      n++;
      if (n !== lineIndex) return line;
      const chars = Array.from(line);
      return chars.slice(0, start).join("") + replacement + chars.slice(end).join("");
    })
    .join("\n");
}

export function toSpeech(text: string): string {
  const chars = Array.from(text);
  let out = "";
  for (let i = 0; i < chars.length; i++) {
    const ch = chars[i]!;
    if (ch === ACUTE) continue;
    if (chars[i + 1] === ACUTE && isVowel(ch)) out += "+";
    out += ch;
  }
  return out;
}

export function lineKey(line: string): string {
  return words(line)
    .map((w) => stripStress(w.text).toLowerCase())
    .join(" ");
}

function hash(seed: string): number {
  let h = 2166136261;
  for (let i = 0; i < seed.length; i++) {
    h ^= seed.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

export function fadeMask(total: number, ratio: number, seed: string): Set<number> {
  const order = Array.from({ length: total }, (_, i) => i);
  let state = hash(seed) || 1;
  for (let i = order.length - 1; i > 0; i--) {
    state = Math.imul(state ^ (state >>> 15), 2246822507) >>> 0;
    state = Math.imul(state ^ (state >>> 13), 3266489909) >>> 0;
    const j = state % (i + 1);
    [order[i], order[j]] = [order[j]!, order[i]!];
  }
  const count = Math.min(total, Math.max(total > 0 ? 1 : 0, Math.round(total * ratio)));
  return new Set(order.slice(0, count));
}

export function firstLetter(word: string): string {
  const chars = Array.from(stripStress(word));
  return chars.map((ch, i) => (i === 0 || ch === "-" || APOSTROPHES.includes(ch) ? ch : "·")).join("");
}

export type Stroke = { color: string; width: number; erase?: boolean; points: number[] };
export type Drawing = { width: number; height: number; background: string; strokes: Stroke[] };

export function strokePath(points: readonly number[]): string {
  if (points.length < 2) return "";
  if (points.length === 2) return `M${points[0]} ${points[1]}h0.01`;
  let d = `M${points[0]} ${points[1]}`;
  for (let i = 2; i + 3 < points.length; i += 2) {
    const mx = (points[i]! + points[i + 2]!) / 2;
    const my = (points[i + 1]! + points[i + 3]!) / 2;
    d += ` Q${points[i]} ${points[i + 1]} ${mx} ${my}`;
  }
  const n = points.length;
  d += ` L${points[n - 2]} ${points[n - 1]}`;
  return d;
}

export function pointCount(drawing: Drawing): number {
  return drawing.strokes.reduce((sum, s) => sum + s.points.length / 2, 0);
}

export const STAGE_LABELS: Record<string, string> = {
  read: "читання",
  fade1: "зникання слів",
  fade2: "зникання слів II",
  letters: "перші літери",
  images: "малюнки",
  recall: "з пам'яті",
  chain: "зв'язка зі строфою вище",
  learned: "вивчено",
  review: "повторення",
};

export function lineWord(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return "рядок";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "рядки";
  return "рядків";
}

export function poemWord(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return "вірш";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "вірші";
  return "віршів";
}
