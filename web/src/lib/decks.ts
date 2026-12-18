import type { Deck, Folder } from "./api";

export function folderPath(folders: readonly Folder[], id: string | null): Folder[] {
  const byId = new Map(folders.map((f) => [f.id, f]));
  const out: Folder[] = [];
  const seen = new Set<string>();
  for (let at = id; at && byId.has(at) && !seen.has(at); at = byId.get(at)!.parentId) {
    seen.add(at);
    out.unshift(byId.get(at)!);
  }
  return out;
}

const byName = (a: { name: string }, b: { name: string }) => a.name.localeCompare(b.name, "uk");

export function childFolders(folders: readonly Folder[], parentId: string | null): Folder[] {
  return folders.filter((f) => f.parentId === parentId).sort(byName);
}

export function folderDecks(decks: readonly Deck[], folderId: string | null): Deck[] {
  return decks.filter((d) => (d.folderId ?? null) === folderId).sort(byName);
}

export function descendants(folders: readonly Folder[], id: string): Set<string> {
  const out = new Set<string>([id]);
  let grew = true;
  while (grew) {
    grew = false;
    for (const f of folders) {
      if (f.parentId && out.has(f.parentId) && !out.has(f.id)) {
        out.add(f.id);
        grew = true;
      }
    }
  }
  return out;
}

export type TreeRow = { folder: Folder; depth: number };

export function folderTree(folders: readonly Folder[], exclude?: string): TreeRow[] {
  const hidden = exclude ? descendants(folders, exclude) : new Set<string>();
  const rows: TreeRow[] = [];
  const walk = (parentId: string | null, depth: number) => {
    for (const f of childFolders(folders, parentId)) {
      if (hidden.has(f.id)) continue;
      rows.push({ folder: f, depth });
      walk(f.id, depth + 1);
    }
  };
  walk(null, 0);
  return rows;
}

export function countInside(folders: readonly Folder[], decks: readonly Deck[], id: string): { folders: number; decks: number } {
  const all = descendants(folders, id);
  return {
    folders: all.size - 1,
    decks: decks.filter((d) => d.folderId && all.has(d.folderId)).length,
  };
}

export type DragItem = { type: "folder"; id: string } | { type: "deck"; id: string };

export function canDrop(folders: readonly Folder[], decks: readonly Deck[], item: DragItem, target: string | null): boolean {
  if (item.type === "deck") {
    const deck = decks.find((d) => d.id === item.id);
    return deck !== undefined && (deck.folderId ?? null) !== target;
  }
  const folder = folders.find((f) => f.id === item.id);
  if (!folder || folder.parentId === target) return false;
  return target === null || !descendants(folders, folder.id).has(target);
}

export const MAX_SPLIT_PARTS = 50;

export function splitPlan(cards: number, size: number): { parts: number; last: number } | null {
  if (!Number.isInteger(size) || cards < 2 || size < 1 || size >= cards) return null;
  const parts = Math.ceil(cards / size);
  if (parts > MAX_SPLIT_PARTS) return null;
  return { parts, last: cards - (parts - 1) * size };
}

export function defaultSplitSize(cards: number): number {
  return Math.max(1, Math.min(20, Math.ceil(cards / 2)));
}
