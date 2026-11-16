import type { BlockNode, Doc, InlineNode, Params } from "./api";

export const emptyDoc = (): Doc => ({ blocks: [] });

export function textDoc(text: string): Doc {
  return {
    blocks: text
      .replace(/\r/g, "")
      .split("\n")
      .filter((line) => line.trim() !== "")
      .map((line) => ({ type: "paragraph", content: [{ type: "text", text: line }] })),
  };
}

const str = (params: Params, name: string): string => {
  const v = params[name];
  return typeof v === "string" ? v : "";
};

export function pluginPlain(plugin: string, params: Params): string {
  switch (plugin) {
    case "math":
      return `$${str(params, "latex")}$`;
    case "code":
      return str(params, "code").replace(/\n+$/, "");
    case "cloze":
      return str(params, "answer");
    default:
      return "";
  }
}

export function pluginSpoken(plugin: string, params: Params): string {
  switch (plugin) {
    case "math":
      return str(params, "speak");
    case "cloze":
      return str(params, "answer");
    case "voice":
      return str(params, "text");
    default:
      return "";
  }
}

function inlineText(content: InlineNode[], pick: (plugin: string, params: Params) => string): string {
  return content.map((n) => (n.type === "text" ? n.text : pick(n.plugin, n.params))).join("");
}

export function plainText(doc: Doc): string {
  const lines: string[] = [];
  for (const b of doc.blocks) {
    if (b.type === "paragraph") lines.push(inlineText(b.content, pluginPlain));
    else {
      const text = pluginPlain(b.plugin, b.params);
      if (text) lines.push(text);
    }
  }
  return lines.join("\n");
}

export function spokenText(doc: Doc): string {
  const parts: string[] = [];
  for (const b of doc.blocks) {
    const text = b.type === "paragraph" ? inlineText(b.content, pluginSpoken) : pluginSpoken(b.plugin, b.params);
    if (text.trim()) parts.push(text.trim());
  }
  return parts.join("\n");
}

export type VoiceBlock = { voice: string; text: string; autoplay: boolean };

export function voiceBlock(doc: Doc): VoiceBlock | null {
  for (const b of doc.blocks) {
    if (b.type === "plugin" && b.plugin === "voice") {
      return { voice: str(b.params, "voice"), text: str(b.params, "text"), autoplay: b.params.autoplay === true };
    }
  }
  return null;
}

export function isPlainDoc(doc: Doc): boolean {
  return doc.blocks.every(
    (b) => b.type === "paragraph" && b.content.every((n) => n.type === "text" && !n.text.includes("\n")),
  );
}

export function hasVisible(doc: Doc): boolean {
  return plainText(doc).trim() !== "";
}

export function uses(doc: Doc): Set<string> {
  const out = new Set<string>();
  for (const b of doc.blocks) {
    if (b.type === "plugin") out.add(b.plugin);
    else for (const n of b.content) if (n.type === "plugin") out.add(n.plugin);
  }
  return out;
}

export function moveBlock(blocks: BlockNode[], index: number, delta: number): BlockNode[] {
  const target = index + delta;
  if (target < 0 || target >= blocks.length) return blocks;
  const out = blocks.slice();
  const [b] = out.splice(index, 1);
  out.splice(target, 0, b!);
  return out;
}

export function cleanInline(content: InlineNode[]): InlineNode[] {
  const out: InlineNode[] = [];
  for (const n of content) {
    if (n.type === "text") {
      if (n.text === "") continue;
      const last = out[out.length - 1];
      if (last && last.type === "text") {
        out[out.length - 1] = { type: "text", text: last.text + n.text };
        continue;
      }
    }
    out.push(n);
  }
  return out;
}

export function defaults(fields: { name: string; default?: unknown }[] | undefined): Params {
  const out: Params = {};
  for (const f of fields ?? []) if (f.default !== undefined) out[f.name] = f.default;
  return out;
}
