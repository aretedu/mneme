import { describe, expect, it } from "vitest";
import { parseEvents, readEvents, type SseEvent } from "./sse";

describe("sse", () => {
  it("parses complete events and keeps the unfinished tail", () => {
    const { events, rest } = parseEvents('event: progress\ndata: {"text":"a"}\n\n: ping\n\nevent: reply\ndata: {"x"');
    expect(events).toEqual([{ event: "progress", data: '{"text":"a"}' }]);
    expect(rest).toBe('event: reply\ndata: {"x"');
  });

  it("reads events split across chunks", async () => {
    const chunks = ["event: progress\nda", 'ta: {"stage":"act"}\n\nevent: reply\ndata: {"ok":true}\n\n'];
    const body = new ReadableStream<Uint8Array>({
      start(c) {
        chunks.forEach((s) => c.enqueue(new TextEncoder().encode(s)));
        c.close();
      },
    });
    const seen: SseEvent[] = [];
    await readEvents(body, (e) => seen.push(e));
    expect(seen.map((e) => e.event)).toEqual(["progress", "reply"]);
  });
});
