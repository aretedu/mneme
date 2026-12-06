# Frontend structure

- `AssistantPanel.tsx`: collapsible panel with the AI usage meter
  (`AiUsageMeter`, `lib/usage.ts`), privacy
  note, message log, `Proposal` diff (`hunks` with 3 lines of context), input
  with Enter to send.
- `lib/diff.ts`: Myers line diff with a memory cap (falls back to "replace
  everything" for very different texts), `hunks`, `diffStats`.
- Hosted by `DocumentEditor.tsx` (mode `edit`) and `ImportDialog.tsx`
  (mode `import`).
- `api.assistant.status()`, `api.assistant.ask()` in `lib/api.ts`.
