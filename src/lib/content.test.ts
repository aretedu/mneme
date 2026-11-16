import { describe, expect, it } from "vitest";
import type { Doc } from "./api";
import { cleanInline, hasVisible, isPlainDoc, moveBlock, plainText, spokenText, textDoc, uses, voiceBlock } from "./content";

const rich: Doc = {
  blocks: [
    {
      type: "paragraph",
      content: [
        { type: "text", text: "Площа: " },
        { type: "plugin", plugin: "math", version: 1, params: { latex: "\\pi r^2", speak: "пі ер квадрат" } },
        { type: "text", text: ", столиця — " },
        { type: "plugin", plugin: "cloze", version: 1, params: { answer: "Київ" } },
      ],
    },
    { type: "plugin", plugin: "code", version: 1, params: { code: "x := 1\n", language: "go" } },
    { type: "plugin", plugin: "voice", version: 1, params: { voice: "voice:uk-lada", autoplay: true } },
  ],
};

describe("content", () => {
  it("builds paragraphs from text", () => {
    expect(textDoc("a\n\n b \r\n")).toEqual({
      blocks: [
        { type: "paragraph", content: [{ type: "text", text: "a" }] },
        { type: "paragraph", content: [{ type: "text", text: " b " }] },
      ],
    });
    expect(isPlainDoc(textDoc("a\nb"))).toBe(true);
    expect(isPlainDoc(rich)).toBe(false);
  });

  it("projects plain and spoken text like the server", () => {
    expect(plainText(rich)).toBe("Площа: $\\pi r^2$, столиця — Київ\nx := 1");
    expect(spokenText(rich)).toBe("Площа: пі ер квадрат, столиця — Київ");
    expect(voiceBlock(rich)).toEqual({ voice: "voice:uk-lada", text: "", autoplay: true });
    expect(voiceBlock(textDoc("a"))).toBeNull();
    expect([...uses(rich)].sort()).toEqual(["cloze", "code", "math", "voice"]);
    expect(hasVisible({ blocks: [rich.blocks[2]!] })).toBe(false);
  });

  it("moves blocks and merges text", () => {
    const blocks = textDoc("a\nb\nc").blocks;
    expect(plainText({ blocks: moveBlock(blocks, 0, 1) })).toBe("b\na\nc");
    expect(moveBlock(blocks, 0, -1)).toBe(blocks);
    expect(
      cleanInline([
        { type: "text", text: "a" },
        { type: "text", text: "" },
        { type: "text", text: "b" },
      ]),
    ).toEqual([{ type: "text", text: "ab" }]);
  });
});
