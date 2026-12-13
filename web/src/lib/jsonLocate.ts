import type { SyntaxNode, Tree } from "@lezer/common";
import type { JsonPath } from "./deckSchema";

export type Range = { from: number; to: number };

const VALUES = new Set(["Object", "Array", "String", "Number", "True", "False", "Null"]);

function children(node: SyntaxNode, name?: string): SyntaxNode[] {
  const out: SyntaxNode[] = [];
  for (let child = node.firstChild; child; child = child.nextSibling) {
    if (name ? child.name === name : VALUES.has(child.name)) out.push(child);
  }
  return out;
}

function propertyName(text: string, property: SyntaxNode): { name: string | null; node: SyntaxNode | null } {
  const nameNode = property.getChild("PropertyName");
  if (!nameNode) return { name: null, node: null };
  try {
    return { name: JSON.parse(text.slice(nameNode.from, nameNode.to)) as string, node: nameNode };
  } catch {
    return { name: null, node: nameNode };
  }
}

function propertyValue(property: SyntaxNode): SyntaxNode | null {
  return children(property)[0] ?? null;
}

export function locate(text: string, tree: Tree, path: JsonPath, key = false): Range {
  const root = children(tree.topNode)[0];
  if (!root) return { from: 0, to: Math.min(1, text.length) };
  let node: SyntaxNode = root;
  for (let i = 0; i < path.length; i++) {
    const step = path[i]!;
    const last = i === path.length - 1;
    if (typeof step === "number") {
      if (node.name !== "Array") break;
      const item = children(node)[step];
      if (!item) break;
      node = item;
      continue;
    }
    if (node.name !== "Object") break;
    const match = children(node, "Property").find((p) => propertyName(text, p).name === step);
    if (!match) break;
    if (last && key) {
      const nameNode = propertyName(text, match).node;
      if (nameNode) return { from: nameNode.from, to: nameNode.to };
    }
    const value = propertyValue(match);
    if (!value) {
      node = match;
      break;
    }
    node = value;
  }
  if (node.name === "Object" || node.name === "Array") {
    return { from: node.from, to: node.from + 1 };
  }
  return { from: node.from, to: Math.max(node.to, node.from + 1) };
}
