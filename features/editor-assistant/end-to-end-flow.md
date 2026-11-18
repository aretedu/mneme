# End-to-end flow

1. The panel loads `GET /api/assistant/status` → `{enabled, remaining, daily}`;
   it is hidden when disabled.
2. The user writes a message → `POST /api/assistant/editor {mode: edit|import,
   document, messages}` (last 20 messages).
3. assistant `editor.Service` validates sizes (document ≤ 300 KB, ≤ 30
   messages of ≤ 4000 characters), reserves the per-user and per-minute
   budget.
4. The prompt: system instructions with the rules for the mode and the whole
   SKILL.md, a first user turn with the current document, then the chat.
   Gemini runs in JSON mode with a schema `{reply, document|null}`.
5. A returned document is re-indented; broken JSON is dropped with a note.
6. The panel shows the reply; when the document differs it renders a line diff
   (`lib/diff.ts`, Myers) with +/− counts and "застосувати в редакторі" /
   "відхилити".
7. Apply replaces the editor text. In the deck editor the user then runs
   "переглянути зміни" and "застосувати" as usual; in the import dialog
   "створити колоду".
