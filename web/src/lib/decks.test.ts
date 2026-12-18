import { describe, expect, it } from "vitest";
import type { Deck, Folder } from "./api";
import { canDrop, childFolders, countInside, defaultSplitSize, folderDecks, folderPath, folderTree, splitPlan } from "./decks";

const folder = (id: string, parentId: string | null, name = id): Folder => ({ id, parentId, name, createdAt: "", updatedAt: "" });

const deck = (id: string, folderId: string | null): Deck => ({
  id,
  userId: "u",
  name: id,
  description: "",
  visibility: "private",
  publishedAt: null,
  origin: null,
  copies: 0,
  folderId,
  aiLocked: false,
  createdAt: "",
  updatedAt: "",
});

const folders = [folder("lang", null, "Мови"), folder("en", "lang", "Англійська"), folder("de", "lang", "Німецька"), folder("math", null, "Математика")];

describe("folders", () => {
  it("builds the breadcrumb path", () => {
    expect(folderPath(folders, "en").map((f) => f.id)).toEqual(["lang", "en"]);
    expect(folderPath(folders, null)).toEqual([]);
    expect(folderPath([folder("a", "b"), folder("b", "a")], "a").map((f) => f.id)).toEqual(["b", "a"]);
  });

  it("lists children sorted by name", () => {
    expect(childFolders(folders, null).map((f) => f.name)).toEqual(["Математика", "Мови"]);
    expect(childFolders(folders, "lang").map((f) => f.id)).toEqual(["en", "de"]);
  });

  it("filters decks by folder", () => {
    const decks = [deck("b", null), deck("a", null), deck("c", "en")];
    expect(folderDecks(decks, null).map((d) => d.id)).toEqual(["a", "b"]);
    expect(folderDecks(decks, "en").map((d) => d.id)).toEqual(["c"]);
    expect(countInside(folders, decks, "lang")).toEqual({ folders: 2, decks: 1 });
  });

  it("builds a tree without the moved folder", () => {
    expect(folderTree(folders).map((r) => `${r.depth}:${r.folder.id}`)).toEqual(["0:math", "0:lang", "1:en", "1:de"]);
    expect(folderTree(folders, "lang").map((r) => r.folder.id)).toEqual(["math"]);
  });
});

describe("canDrop", () => {
  const folders = [folder("a", null), folder("b", "a"), folder("c", "b"), folder("d", null)];
  const decks = [deck("x", "a"), deck("y", null)];

  it("moves decks anywhere except where they already are", () => {
    expect(canDrop(folders, decks, { type: "deck", id: "x" }, "d")).toBe(true);
    expect(canDrop(folders, decks, { type: "deck", id: "x" }, null)).toBe(true);
    expect(canDrop(folders, decks, { type: "deck", id: "x" }, "a")).toBe(false);
    expect(canDrop(folders, decks, { type: "deck", id: "missing" }, "a")).toBe(false);
  });

  it("never moves a folder into itself or its descendants", () => {
    expect(canDrop(folders, decks, { type: "folder", id: "a" }, "a")).toBe(false);
    expect(canDrop(folders, decks, { type: "folder", id: "a" }, "c")).toBe(false);
    expect(canDrop(folders, decks, { type: "folder", id: "b" }, "a")).toBe(false);
    expect(canDrop(folders, decks, { type: "folder", id: "b" }, "d")).toBe(true);
    expect(canDrop(folders, decks, { type: "folder", id: "c" }, null)).toBe(true);
  });
});

describe("splitPlan", () => {
  it("counts parts and the size of the last one", () => {
    expect(splitPlan(180, 20)).toEqual({ parts: 9, last: 20 });
    expect(splitPlan(181, 20)).toEqual({ parts: 10, last: 1 });
    expect(splitPlan(5, 2)).toEqual({ parts: 3, last: 1 });
  });

  it("refuses sizes the server refuses", () => {
    expect(splitPlan(1, 1)).toBeNull();
    expect(splitPlan(5, 0)).toBeNull();
    expect(splitPlan(5, 5)).toBeNull();
    expect(splitPlan(120, 2)).toBeNull();
    expect(splitPlan(10, 2.5)).toBeNull();
  });

  it("suggests twenty cards or half of a small deck", () => {
    expect(defaultSplitSize(180)).toBe(20);
    expect(defaultSplitSize(9)).toBe(5);
    expect(defaultSplitSize(2)).toBe(1);
  });
});
