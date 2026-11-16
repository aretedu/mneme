import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from "react";
import type { Api, BlockNode, Doc, InlineNode, Params, PluginManifest } from "../lib/api";
import { cleanInline, defaults, moveBlock } from "../lib/content";
import { CodeView, MathView } from "./DocView";
import { PluginForm } from "./PluginForm";

type Editing =
  | { kind: "block"; index: number | null; manifest: PluginManifest; params: Params }
  | { kind: "inline"; paragraph: number; key: string | null; manifest: PluginManifest; params: Params };

type Props = {
  api: Api;
  doc: Doc;
  plugins: PluginManifest[];
  placeholder: string;
  onChange: (doc: Doc) => void;
  autoFocus?: boolean;
};

export function SideEditor({ api, doc, plugins, placeholder, onChange, autoFocus }: Props) {
  const [editing, setEditing] = useState<Editing | null>(null);
  const [focused, setFocused] = useState(0);
  const paragraphs = useRef(new Map<number, ParagraphHandle>());
  const blocks = doc.blocks.length > 0 ? doc.blocks : [{ type: "paragraph" as const, content: [] }];
  const blockPlugins = plugins.filter((p) => p.placements.includes("block") && p.id !== "math");
  const mathPlugin = plugins.find((p) => p.id === "math");
  const inlinePlugins = plugins.filter((p) => p.placements.includes("inline"));

  const update = (next: BlockNode[]) => onChange({ blocks: next });
  const setBlock = (index: number, block: BlockNode) => update(blocks.map((b, i) => (i === index ? block : b)));

  const addBlock = (block: BlockNode) => update([...blocks, block]);

  const startBlock = (manifest: PluginManifest, index: number | null, params?: Params) =>
    setEditing({ kind: "block", index, manifest, params: params ?? defaults(manifest.fields) });

  const startInline = (manifest: PluginManifest) => {
    const index = blocks[focused]?.type === "paragraph" ? focused : blocks.findIndex((b) => b.type === "paragraph");
    if (index < 0) {
      update([...blocks, { type: "paragraph", content: [] }]);
      setEditing({ kind: "inline", paragraph: blocks.length, key: null, manifest, params: defaults(manifest.fields) });
      return;
    }
    paragraphs.current.get(index)?.remember();
    setEditing({ kind: "inline", paragraph: index, key: null, manifest, params: defaults(manifest.fields) });
  };

  const saveEditing = (params: Params) => {
    if (!editing) return;
    if (editing.kind === "block") {
      const block: BlockNode = { type: "plugin", plugin: editing.manifest.id, version: editing.manifest.version, params };
      if (editing.index === null) addBlock(block);
      else setBlock(editing.index, block);
    } else {
      const node: InlineNode = { type: "plugin", plugin: editing.manifest.id, version: editing.manifest.version, params };
      const handle = paragraphs.current.get(editing.paragraph);
      if (editing.key) handle?.replace(editing.key, node);
      else handle?.insert(node);
    }
    setEditing(null);
  };

  const removeEditing = () => {
    if (!editing) return;
    if (editing.kind === "block" && editing.index !== null) update(blocks.filter((_, i) => i !== editing.index));
    if (editing.kind === "inline" && editing.key) paragraphs.current.get(editing.paragraph)?.remove(editing.key);
    setEditing(null);
  };

  const manifestOf = (id: string) => plugins.find((p) => p.id === id);

  return (
    <div className="side-editor">
      {blocks.map((block, i) =>
        block.type === "paragraph" ? (
          <div key={i} className="side-block paragraph-block">
            <ParagraphEditor
              ref={(h) => {
                if (h) paragraphs.current.set(i, h);
                else paragraphs.current.delete(i);
              }}
              content={block.content}
              placeholder={i === 0 ? placeholder : "текст"}
              autoFocus={autoFocus && i === 0}
              onFocus={() => setFocused(i)}
              onChange={(content) => setBlock(i, { type: "paragraph", content })}
              onEditNode={(key, node) => {
                const manifest = manifestOf(node.plugin);
                if (manifest) setEditing({ kind: "inline", paragraph: i, key, manifest, params: node.params });
              }}
            />
            {blocks.length > 1 && (
              <BlockTools index={i} count={blocks.length} onMove={(d) => update(moveBlock(blocks, i, d))} onRemove={() => update(blocks.filter((_, j) => j !== i))} />
            )}
          </div>
        ) : (
          <div key={i} className="side-block plugin-block">
            <button
              type="button"
              className="plugin-block-preview"
              onClick={() => {
                const manifest = manifestOf(block.plugin);
                if (manifest) startBlock(manifest, i, block.params);
              }}
            >
              <BlockPreview block={block} name={manifestOf(block.plugin)?.name ?? block.plugin} />
            </button>
            <BlockTools index={i} count={blocks.length} onMove={(d) => update(moveBlock(blocks, i, d))} onRemove={() => update(blocks.filter((_, j) => j !== i))} />
          </div>
        ),
      )}

      {editing && (
        <PluginForm
          api={api}
          manifest={editing.manifest}
          params={editing.params}
          display={editing.kind === "block"}
          onSave={saveEditing}
          onCancel={() => setEditing(null)}
          onRemove={(editing.kind === "block" && editing.index !== null) || (editing.kind === "inline" && editing.key) ? removeEditing : undefined}
        />
      )}

      <div className="side-tools">
        <button type="button" className="link" onClick={() => addBlock({ type: "paragraph", content: [] })}>
          + абзац
        </button>
        {inlinePlugins.map((p) => (
          <button key={p.id} type="button" className="link" title={p.description} onClick={() => startInline(p)}>
            {p.id === "math" ? "+ формула в тексті" : `+ ${p.name.toLowerCase()}`}
          </button>
        ))}
        {mathPlugin && (
          <button type="button" className="link" title={mathPlugin.description} onClick={() => startBlock(mathPlugin, null)}>
            + формула окремо
          </button>
        )}
        {blockPlugins.map((p) => (
          <button key={p.id} type="button" className="link" title={p.description} onClick={() => startBlock(p, null)}>
            + {p.name.toLowerCase()}
          </button>
        ))}
      </div>
    </div>
  );
}

function BlockTools({ index, count, onMove, onRemove }: { index: number; count: number; onMove: (d: number) => void; onRemove: () => void }) {
  return (
    <div className="block-tools">
      <button type="button" className="icon-button" disabled={index === 0} onClick={() => onMove(-1)} aria-label="вище">
        ↑
      </button>
      <button type="button" className="icon-button" disabled={index === count - 1} onClick={() => onMove(1)} aria-label="нижче">
        ↓
      </button>
      <button type="button" className="icon-button" onClick={onRemove} aria-label="прибрати блок">
        ×
      </button>
    </div>
  );
}

function BlockPreview({ block, name }: { block: Extract<BlockNode, { type: "plugin" }>; name: string }) {
  const p = block.params;
  const s = (k: string) => (typeof p[k] === "string" ? (p[k] as string) : "");
  switch (block.plugin) {
    case "math":
      return <MathView latex={s("latex")} display />;
    case "code":
      return <CodeView code={s("code")} language={s("language")} />;
    case "voice":
      return (
        <span className="muted">
          ▶ озвучка{s("voice") ? ` · ${s("voice").replace(/^voice:/, "").replace(/^character:.*/, "персонаж")}` : ""}
          {p.autoplay === true ? " · одразу" : ""}
        </span>
      );
    default:
      return <span className="muted">{name}</span>;
  }
}

export type ParagraphHandle = {
  insert: (node: InlineNode) => void;
  replace: (key: string, node: InlineNode) => void;
  remove: (key: string) => void;
  remember: () => void;
};

type ParagraphProps = {
  content: InlineNode[];
  placeholder: string;
  autoFocus?: boolean;
  onChange: (content: InlineNode[]) => void;
  onFocus: () => void;
  onEditNode: (key: string, node: Extract<InlineNode, { type: "plugin" }>) => void;
};

let chipSeq = 0;

function chipLabel(node: Extract<InlineNode, { type: "plugin" }>): string {
  const s = (k: string) => (typeof node.params[k] === "string" ? (node.params[k] as string) : "");
  if (node.plugin === "math") return `∑ ${s("latex")}`;
  if (node.plugin === "cloze") return `[${s("answer")}]`;
  return node.plugin;
}

const ParagraphEditor = forwardRef<ParagraphHandle, ParagraphProps>(function ParagraphEditor(
  { content, placeholder, autoFocus, onChange, onFocus, onEditNode },
  ref,
) {
  const el = useRef<HTMLDivElement>(null);
  const nodes = useRef(new Map<string, Extract<InlineNode, { type: "plugin" }>>());
  const saved = useRef<Range | null>(null);
  const rendered = useRef<string>("");

  const makeChip = (node: Extract<InlineNode, { type: "plugin" }>, key?: string) => {
    const k = key ?? `n${++chipSeq}`;
    nodes.current.set(k, node);
    const chip = document.createElement("span");
    chip.contentEditable = "false";
    chip.dataset.node = k;
    chip.className = `chip-inline chip-${node.plugin}`;
    chip.textContent = chipLabel(node);
    chip.title = "натисніть, щоб змінити";
    return chip;
  };

  const parse = (): InlineNode[] => {
    const out: InlineNode[] = [];
    const walk = (parent: Node, top: boolean) => {
      parent.childNodes.forEach((child, i) => {
        if (child.nodeType === Node.TEXT_NODE) {
          out.push({ type: "text", text: child.textContent ?? "" });
        } else if (child instanceof HTMLElement) {
          const key = child.dataset.node;
          if (key && nodes.current.has(key)) {
            out.push(nodes.current.get(key)!);
          } else if (child.tagName === "BR") {
            out.push({ type: "text", text: "\n" });
          } else {
            if (!top || (i > 0 && (child.tagName === "DIV" || child.tagName === "P"))) {
              if (child.tagName === "DIV" || child.tagName === "P") out.push({ type: "text", text: "\n" });
            }
            walk(child, false);
          }
        }
      });
    };
    if (el.current) walk(el.current, true);
    return cleanInline(out)
      .map((n, i, all): InlineNode => (n.type === "text" && i === all.length - 1 ? { type: "text", text: n.text.replace(/\n$/, "") } : n))
      .filter((n) => n.type !== "text" || n.text !== "");
  };

  const emit = () => {
    const next = parse();
    rendered.current = JSON.stringify(next);
    onChange(next);
  };

  useEffect(() => {
    const key = JSON.stringify(content);
    if (!el.current || key === rendered.current) return;
    rendered.current = key;
    el.current.replaceChildren();
    nodes.current.clear();
    for (const node of content) {
      el.current.append(node.type === "text" ? document.createTextNode(node.text) : makeChip(node));
    }
  }, [content]);

  useEffect(() => {
    if (autoFocus) el.current?.focus();
  }, [autoFocus]);

  const placeCaretAfter = (node: Node) => {
    const sel = window.getSelection();
    if (!sel) return;
    const range = document.createRange();
    range.setStartAfter(node);
    range.collapse(true);
    sel.removeAllRanges();
    sel.addRange(range);
  };

  useImperativeHandle(ref, () => ({
    remember: () => {
      const sel = window.getSelection();
      if (sel && sel.rangeCount > 0 && el.current?.contains(sel.anchorNode)) saved.current = sel.getRangeAt(0).cloneRange();
      else saved.current = null;
    },
    insert: (node) => {
      if (node.type !== "plugin" || !el.current) return;
      const chip = makeChip(node);
      const range = saved.current;
      if (range && el.current.contains(range.startContainer)) {
        range.deleteContents();
        range.insertNode(chip);
      } else {
        el.current.append(chip);
      }
      const space = document.createTextNode(" ");
      chip.after(space);
      el.current.focus();
      placeCaretAfter(space);
      saved.current = null;
      emit();
    },
    replace: (key, node) => {
      if (node.type !== "plugin") return;
      const chip = el.current?.querySelector(`[data-node="${key}"]`);
      if (!chip) return;
      nodes.current.set(key, node);
      chip.textContent = chipLabel(node);
      emit();
    },
    remove: (key) => {
      el.current?.querySelector(`[data-node="${key}"]`)?.remove();
      nodes.current.delete(key);
      emit();
    },
  }));

  return (
    <div
      ref={el}
      className="field paragraph-editor"
      contentEditable
      suppressContentEditableWarning
      role="textbox"
      aria-multiline="true"
      aria-label={placeholder}
      data-placeholder={placeholder}
      onFocus={onFocus}
      onInput={emit}
      onBlur={() => {
        const sel = window.getSelection();
        if (sel && sel.rangeCount > 0 && el.current?.contains(sel.anchorNode)) saved.current = sel.getRangeAt(0).cloneRange();
      }}
      onClick={(e) => {
        const target = e.target as HTMLElement;
        const key = target.dataset?.node;
        if (key && nodes.current.has(key)) onEditNode(key, nodes.current.get(key)!);
      }}
      onPaste={(e) => {
        e.preventDefault();
        const text = e.clipboardData.getData("text/plain");
        document.execCommand("insertText", false, text);
      }}
      onDrop={(e) => e.preventDefault()}
      onKeyDown={(e) => {
        if (e.key === "Enter" && !e.ctrlKey && !e.metaKey) {
          e.preventDefault();
          document.execCommand("insertText", false, "\n");
        }
      }}
    />
  );
});
