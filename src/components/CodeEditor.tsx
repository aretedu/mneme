import { useEffect, useRef } from "react";
import { closeBrackets, closeBracketsKeymap } from "@codemirror/autocomplete";
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { json } from "@codemirror/lang-json";
import { bracketMatching, foldGutter, foldKeymap, HighlightStyle, indentOnInput, syntaxHighlighting, syntaxTree } from "@codemirror/language";
import { linter, lintGutter, type Diagnostic } from "@codemirror/lint";
import { highlightSelectionMatches, searchKeymap } from "@codemirror/search";
import { Annotation, Compartment, EditorState } from "@codemirror/state";
import { drawSelection, EditorView, highlightActiveLine, highlightActiveLineGutter, keymap, lineNumbers, placeholder as placeholderText } from "@codemirror/view";
import { tags } from "@lezer/highlight";
import { syntaxErrorAt } from "../lib/document";
import { validateDeck, type DeckMode } from "../lib/deckSchema";
import { locate } from "../lib/jsonLocate";

export type CodeEditorProps = {
  value: string;
  onChange: (value: string) => void;
  mode: DeckMode;
  readOnly?: boolean;
  label: string;
  placeholder?: string;
  onSubmit?: () => void;
  onFormat?: () => void;
  onIssues?: (count: number) => void;
};

const external = Annotation.define<boolean>();

const highlight = HighlightStyle.define([
  { tag: tags.propertyName, color: "var(--code-key)" },
  { tag: tags.string, color: "var(--code-string)" },
  { tag: tags.number, color: "var(--code-number)" },
  { tag: [tags.bool, tags.null], color: "var(--code-keyword)", fontWeight: "600" },
  { tag: [tags.brace, tags.squareBracket, tags.separator], color: "var(--pencil)" },
]);

const theme = EditorView.theme({
  "&": {
    height: "var(--editor-height, 420px)",
    fontSize: "13px",
    backgroundColor: "var(--paper)",
    color: "var(--graphite)",
    borderRadius: "14px",
    border: "1px solid var(--rule-strong)",
  },
  "&.cm-focused": { outline: "2px solid var(--accent)", outlineOffset: "1px" },
  ".cm-scroller": { fontFamily: "var(--mono)", lineHeight: "1.55", overflow: "auto" },
  ".cm-content": { padding: "10px 0", caretColor: "var(--accent)" },
  ".cm-gutters": { backgroundColor: "transparent", color: "var(--edge)", border: "none", borderRadius: "14px 0 0 14px" },
  ".cm-activeLine": { backgroundColor: "var(--accent-wash)" },
  ".cm-activeLineGutter": { backgroundColor: "transparent", color: "var(--graphite)" },
  ".cm-selectionBackground, &.cm-focused .cm-selectionBackground, ::selection": { backgroundColor: "color-mix(in srgb, var(--accent) 22%, transparent) !important" },
  ".cm-matchingBracket": { backgroundColor: "color-mix(in srgb, var(--accent) 18%, transparent)", outline: "none" },
  ".cm-tooltip": { border: "1px solid var(--rule-strong)", borderRadius: "10px", backgroundColor: "var(--paper)", color: "var(--graphite)" },
  ".cm-diagnostic": { fontFamily: "var(--sans)", fontSize: "13px" },
  ".cm-placeholder": { color: "var(--edge)" },
  ".cm-panels": { backgroundColor: "var(--paper)", color: "var(--graphite)" },
});

export function deckDiagnostics(text: string, tree: Parameters<typeof locate>[1], mode: DeckMode): Diagnostic[] {
  if (!text.trim()) return [];
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    const at = syntaxErrorAt(text);
    return [{ from: at, to: Math.min(at + 1, text.length), severity: "error", message: "тут ламається JSON" }];
  }
  return validateDeck(value, mode).map((issue) => {
    const range = locate(text, tree, issue.path, issue.key);
    return { ...range, severity: "error", message: issue.message };
  });
}

export default function CodeEditor({ value, onChange, mode, readOnly = false, label, placeholder, onSubmit, onFormat, onIssues }: CodeEditorProps) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  const callbacks = useRef({ onChange, onSubmit, onFormat, onIssues });
  const editable = useRef(new Compartment());
  callbacks.current = { onChange, onSubmit, onFormat, onIssues };

  useEffect(() => {
    if (!host.current) return;
    const deckLinter = linter(
      (v) => {
        const text = v.state.doc.toString();
        const found = deckDiagnostics(text, syntaxTree(v.state), mode);
        callbacks.current.onIssues?.(found.length);
        return found;
      },
      { delay: 300 },
    );
    const state = EditorState.create({
      doc: value,
      extensions: [
        lineNumbers(),
        foldGutter(),
        lintGutter(),
        highlightActiveLineGutter(),
        history(),
        drawSelection(),
        indentOnInput(),
        bracketMatching(),
        closeBrackets(),
        highlightActiveLine(),
        highlightSelectionMatches(),
        json(),
        syntaxHighlighting(highlight),
        deckLinter,
        theme,
        EditorState.tabSize.of(2),
        EditorView.contentAttributes.of({ "aria-label": label, spellcheck: "false", autocapitalize: "off", autocorrect: "off" }),
        placeholder ? placeholderText(placeholder) : [],
        editable.current.of([EditorState.readOnly.of(readOnly), EditorView.editable.of(!readOnly)]),
        keymap.of([
          { key: "Mod-Enter", run: () => (callbacks.current.onSubmit?.(), true) },
          { key: "Shift-Alt-f", run: () => (callbacks.current.onFormat?.(), true) },
          ...closeBracketsKeymap,
          ...defaultKeymap,
          ...searchKeymap,
          ...historyKeymap,
          ...foldKeymap,
          indentWithTab,
        ]),
        EditorView.updateListener.of((update) => {
          if (update.docChanged && !update.transactions.some((tr) => tr.annotation(external))) {
            callbacks.current.onChange(update.state.doc.toString());
          }
        }),
      ],
    });
    const shadow = host.current.shadowRoot ?? host.current.attachShadow({ mode: "open" });
    const created = new EditorView({ state, parent: shadow, root: shadow });
    view.current = created;
    return () => {
      created.destroy();
      view.current = null;
    };
  }, [mode, label, placeholder]);

  useEffect(() => {
    const current = view.current;
    if (!current) return;
    const text = current.state.doc.toString();
    if (text !== value) current.dispatch({ changes: { from: 0, to: text.length, insert: value }, annotations: external.of(true) });
  }, [value]);

  useEffect(() => {
    view.current?.dispatch({ effects: editable.current.reconfigure([EditorState.readOnly.of(readOnly), EditorView.editable.of(!readOnly)]) });
  }, [readOnly]);

  return <div ref={host} className="code-editor" />;
}
