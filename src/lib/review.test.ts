import { describe, expect, it } from "vitest";
import type { QueueItem } from "./api";
import { advance, formatInterval, gradeForKey, pileDepth, sessionProgress, shuffleSession, startSession } from "./review";

const item = (id: string, isNew: boolean): QueueItem => ({
  id,
  deckId: "d",
  title: id,
  content: "",
  front: { blocks: [] },
  back: { blocks: [] },
  image: null,
  state: {
    cardId: id,
    new: isNew,
    ease: 2.5,
    intervalDays: 0,
    repetitions: 0,
    lapses: 0,
    dueAt: null,
    reviewedAt: null,
  },
});

describe("session", () => {
  it("counts down due and new cards separately", () => {
    let session = startSession({ due: 3, new: 5, newTotal: 9, cards: [item("a", false), item("b", true)] });

    session = advance(session);
    expect(session).toMatchObject({ due: 2, fresh: 5, waiting: 4, reviewed: 1 });
    expect(session.items.map((i) => i.id)).toEqual(["b"]);

    session = advance(session);
    expect(session).toMatchObject({ due: 2, fresh: 4, reviewed: 2, items: [] });
  });

  it("knows how many new cards wait for tomorrow", () => {
    expect(startSession({ due: 0, new: 0, newTotal: 12, cards: [] }).waiting).toBe(12);
    expect(startSession({ due: 0, new: 20, newTotal: 12, cards: [] }).waiting).toBe(0);
  });

  it("keeps the reviewed count when a new batch starts", () => {
    expect(startSession({ due: 0, new: 0, newTotal: 0, cards: [] }, 7).reviewed).toBe(7);
  });

  it("does nothing on an empty session", () => {
    const empty = startSession({ due: 0, new: 0, newTotal: 0, cards: [] });
    expect(advance(empty)).toBe(empty);
  });
});

describe("gradeForKey", () => {
  it.each([
    ["1", "again"],
    ["2", "hard"],
    ["3", "good"],
    ["4", "easy"],
    ["Enter", "good"],
    [" ", "good"],
    ["5", null],
    ["a", null],
  ])("%s -> %s", (key, grade) => {
    expect(gradeForKey(key)).toBe(grade);
  });
});

describe("formatInterval", () => {
  it.each([
    [0, "за 10 хв"],
    [1, "через 1 дн"],
    [29, "через 29 дн"],
    [45, "через 2 міс"],
    [365, "через 1 р"],
    [800, "через 2.2 р"],
  ])("%d -> %s", (days, text) => {
    expect(formatInterval(days)).toBe(text);
  });
});

describe("shuffle", () => {
  it("keeps the same cards and counters", () => {
    const session = startSession({ due: 4, new: 0, newTotal: 0, cards: ["a", "b", "c", "d"].map((id) => item(id, false)) });
    let n = 0;
    const shuffled = shuffleSession(session, () => [0.9, 0.1, 0.5][n++ % 3]!);
    expect(shuffled.items.map((i) => i.id).sort()).toEqual(["a", "b", "c", "d"]);
    expect(shuffled.items.map((i) => i.id)).not.toEqual(["a", "b", "c", "d"]);
    expect(shuffled.due).toBe(4);
    expect(session.items.map((i) => i.id)).toEqual(["a", "b", "c", "d"]);
  });
});

describe("progress", () => {
  it("is the answered share of the session", () => {
    const session = startSession({ due: 3, new: 1, newTotal: 1, cards: [item("a", false)] });
    expect(sessionProgress(session)).toBe(0);
    expect(sessionProgress(advance(session))).toBe(0.25);
    expect(sessionProgress(startSession({ due: 0, new: 0, newTotal: 0, cards: [] }))).toBe(0);
  });

  it("draws at most three cards behind the current one", () => {
    expect([0, 1, 2, 4, 40].map(pileDepth)).toEqual([0, 0, 1, 3, 3]);
  });
});
