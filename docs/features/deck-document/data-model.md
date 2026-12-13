# Data model

The document (no table of its own):

```json
{
  "format": "mneme-deck",
  "version": 1,
  "deck": { "name": "Words", "description": "optional" },
  "cards": [
    { "id": "only in the editor", "question": "cat", "answer": "кіт", "image": "<library file id or https link>" },
    { "front": { "blocks": [] }, "back": { "blocks": [] } }
  ]
}
```

- a side is `question` (plain) or `front` (blocks); the same for `answer`/`back`
- the editor's version is the first 16 bytes of SHA-256 of the rendered
  document, sent as `ETag` and expected in `If-Match`
- the JSON Schema for agents lives in `internal/assistant/skill/files/schema.json`
