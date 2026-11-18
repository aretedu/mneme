# Frontend structure

- `ImportDialog.tsx`: file picker (`documentFileProblem` in `lib/files.ts`),
  CodeMirror editor in import mode, optional name, problem list, the
  assistant panel, links to SKILL.md.
- `DocumentEditor.tsx`: loads the document, CodeMirror in edit mode, issues
  badge, "форматувати", "скинути", plan view with deleted cards listed, stale
  handling (keep edits / reload).
- `CodeEditor.tsx`: lazy chunk; mounted inside a shadow root so CodeMirror's
  styles go through `adoptedStyleSheets` and the strict CSP stays intact;
  linter = `deckDiagnostics` (syntax error position or `validateDeck` issues
  located with `jsonLocate`).
- `lib/deckSchema.ts`: `validateDeck(value, "edit" | "import")`,
  `imageProblem`, `formatJson`; `lib/document.ts`: `jsonProblem`, plan lines.
