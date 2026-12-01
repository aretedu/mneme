# Backend structure

`assistant/internal/editor`:

- `Service` with `Enabled`, `Remaining`, `Ask`; port `Model.Generate(system,
  turns)`; in-memory counters per UTC day and per minute
- `FromGenerator` (`generator.go`) adapts the `mneme-ai` Gemini generator
  (`ai/gemini`): `POST {endpoint}/v1beta/models/{model}:generateContent`
  with `x-goog-api-key`, `responseMimeType: application/json`, a response
  schema, temperature 0.3; 429/503 and timeouts become "busy", blocked or
  unparsable answers become "model error", `MAX_TOKENS` gives a reply without a
  document

| endpoint | codes |
| --- | --- |
| `GET /api/assistant/status` | 200 |
| `POST /api/assistant/editor` | 200, 422 invalid, 429 daily limit, 503 disabled or busy, 502 model error |

Config `MNEME_EDITOR_*`: `GEMINI_API_KEY` (compose reads `MNEME_GEMINI_API_KEY`),
`GEMINI_MODEL` (`gemini-2.5-flash`), `GEMINI_ENDPOINT`, `TIMEOUT` 90 s,
`DAILY_LIMIT` 50, `PER_MINUTE` 8, `MAX_DOCUMENT_BYTES` 300000,
`MAX_OUTPUT_TOKENS` 32768. The HTTP write timeout is 120 s.
