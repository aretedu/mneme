# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | chat, privacy note, diff, applying text to the editor | send documents to Gemini directly |
| gateway | `/api/assistant/*` behind the session | — |
| assistant `editor` | limits, prompt with SKILL.md, Gemini call, JSON clean-up | write to cards |
| Gemini | produces the reply and document | — |
| cards | validates and applies the document later, as for any edit | — |
