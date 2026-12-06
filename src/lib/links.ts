const LINK = /(?:\b(?:https?|ftp|data|javascript|file):|\bwww\.|\/\/)[^\s"'<>«»`\\]+/gi;

export function findLinks(text: string): string[] {
  return (text.match(LINK) ?? []).map((l) => l.replace(/[.,;:!?)\]}…]+$/, "")).filter((l) => l.length > 0);
}

export function newLinks(before: string, after: string, said: string[]): string[] {
  const known = new Set([before, ...said].flatMap(findLinks).map((l) => l.toLowerCase()));
  const out: string[] = [];
  for (const l of findLinks(after)) {
    const key = l.toLowerCase();
    if (known.has(key)) continue;
    known.add(key);
    out.push(l);
  }
  return out;
}

export function splitByLinks(text: string, links: string[]): { text: string; link: boolean }[] {
  if (links.length === 0) return [{ text, link: false }];
  const lower = text.toLowerCase();
  const wanted = links.map((l) => l.toLowerCase());
  const out: { text: string; link: boolean }[] = [];
  let i = 0;
  while (i < text.length) {
    let at = -1;
    let len = 0;
    for (const l of wanted) {
      const j = lower.indexOf(l, i);
      if (j >= 0 && (at < 0 || j < at || (j === at && l.length > len))) {
        at = j;
        len = l.length;
      }
    }
    if (at < 0) {
      out.push({ text: text.slice(i), link: false });
      break;
    }
    if (at > i) out.push({ text: text.slice(i, at), link: false });
    out.push({ text: text.slice(at, at + len), link: true });
    i = at + len;
  }
  return out;
}
