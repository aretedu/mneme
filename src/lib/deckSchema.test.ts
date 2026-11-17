import { parser } from "@lezer/json";
import { describe, expect, it } from "vitest";
import { formatJson, imageProblem, validateDeck } from "./deckSchema";
import { locate } from "./jsonLocate";

const ID = "01a1e9d7-7dc9-70ea-96da-5607c0906535";

const deck = (cards: unknown[], extra: Record<string, unknown> = {}) => ({ format: "mneme-deck", version: 1, deck: { name: "Слова" }, cards, ...extra });

describe("deck schema", () => {
  it("accepts a valid deck", () => {
    expect(
      validateDeck(
        deck([
          { id: ID, question: "cat", answer: "кіт", image: "https://example.com/cat.png" },
          { front: { blocks: [] }, answer: "x", image: ID },
        ]),
        "edit",
      ),
    ).toEqual([]);
  });

  it("reports problems with their paths", () => {
    const issues = validateDeck(
      {
        format: "anki",
        version: 2,
        deck: { name: " ", color: "red" },
        cards: [
          { question: "q", answer: " " },
          { id: ID, question: "q", answer: "a", image: "http://example.com/a.png" },
          { id: ID, answer: "a", html: "<b>" },
          "card",
        ],
        script: "x",
      },
      "edit",
    );
    expect(issues).toEqual([
      { path: ["script"], key: true, message: "невідоме поле «script»" },
      { path: ["format"], message: 'format має бути "mneme-deck"' },
      { path: ["version"], message: "version має бути 1" },
      { path: ["deck", "color"], key: true, message: "невідоме поле «color»" },
      { path: ["deck", "name"], message: "назва колоди порожня" },
      { path: ["cards", 0, "answer"], message: "відповідь порожня" },
      { path: ["cards", 1, "image"], message: "посилання має починатися з https://" },
      { path: ["cards", 2, "html"], key: true, message: "невідоме поле «html»" },
      { path: ["cards", 2], message: "питання порожнє" },
      { path: ["cards", 2, "id"], message: "цей id уже має картка 2" },
      { path: ["cards", 3], message: "картка 4 має бути об'єктом" },
    ]);
  });

  it("differs between editing and importing", () => {
    const noName = { format: "mneme-deck", version: 1, deck: {}, cards: [] };
    expect(validateDeck(noName, "edit").map((i) => i.message)).toContain("назва колоди порожня");
    expect(validateDeck(noName, "import").map((i) => i.message)).toEqual(["немає жодної картки"]);
    expect(validateDeck(deck([{ id: "anything", question: "q", answer: "a" }]), "import")).toEqual([]);
  });

  it("checks photo references like the server", () => {
    expect(imageProblem(ID)).toBeNull();
    expect(imageProblem("https://upload.wikimedia.org/a.png")).toBeNull();
    expect(imageProblem("")).toBeNull();
    expect(imageProblem("00000000-0000-0000-0000-000000000000")).toMatch("нульовим");
    expect(imageProblem("ftp://example.com/a")).toMatch("https");
    expect(imageProblem("https://user:pw@example.com/a")).toMatch("логін");
    expect(imageProblem("https://example.com:8443/a")).toMatch("порт");
    expect(imageProblem("https://localhost/a")).toMatch("приватну");
    expect(imageProblem("images/1.jpg")).toMatch("id файлу");
  });

  it("formats json and keeps key order", () => {
    expect(formatJson('{"b":1,"a":[1,2]}')).toBe('{\n  "b": 1,\n  "a": [\n    1,\n    2\n  ]\n}\n');
    expect(formatJson("{")).toBeNull();
  });
});

describe("locate", () => {
  const text = '{\n  "deck": {"name": ""},\n  "cards": [\n    {"question": "q", "answer": " "},\n    {"html": 1}\n  ]\n}';
  const tree = parser.parse(text);
  const at = (path: (string | number)[], key = false) => {
    const range = locate(text, tree, path, key);
    return text.slice(range.from, range.to);
  };

  it("finds values, keys and containers", () => {
    expect(at(["deck", "name"])).toBe('""');
    expect(at(["cards", 0, "answer"])).toBe('" "');
    expect(at(["cards", 1, "html"], true)).toBe('"html"');
    expect(at(["cards", 1])).toBe("{");
    expect(at([])).toBe("{");
  });

  it("falls back to the closest existing node", () => {
    expect(at(["cards", 7, "answer"])).toBe("[");
    expect(at(["deck", "missing"])).toBe("{");
  });
});
