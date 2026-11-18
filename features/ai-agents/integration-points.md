# Integration points

| with | how |
| --- | --- |
| auth | consent needs a signed-in session; agent tokens are deleted with the account |
| decks-and-folders | `ai_locked`, deck list with folder paths |
| deck-document | every agent write is an import or a document apply with a version |
| gateway | `(agent)` snippet with `copy_headers X-User-ID X-Agent-Scope X-Agent-Token` |
| editor-assistant | shares the assistant service and SKILL.md |
