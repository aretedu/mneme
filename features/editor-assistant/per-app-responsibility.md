# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | chat, privacy note, diff, applying text to the editor | send documents to a model directly |
| gateway | `/api/assistant/*` behind the session | — |
| assistant `editor` | limits, invisible-character clean-up, Jev gate, prompt with SKILL.md, model call, leak check, new-link note, JSON clean-up | write to cards |
| Jev | answers the gate questions | — |
| Claude Haiku (or Gemini) | produces the reply and document | — |
| cards | validates and applies the document later, as for any edit | — |
