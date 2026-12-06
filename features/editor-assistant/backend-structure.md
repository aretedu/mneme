# Backend structure

`assistant/internal/editor`:

- `Service` with `Enabled`, `Remaining`, `Ask`; port `Model.Generate(system,
  turns)`; in-memory counters per UTC day and per minute
- `FromGenerator` (`generator.go`) adapts any `mneme-ai` generator with the
  schema `{reply, document|null}`, both required: `ai/claude` (streaming
  Messages API with structured output, the default) or `ai/gemini`
  (`generateContent` with a response schema, the fallback); busy answers and
  timeouts become "busy", refusals and unparsable answers become "model
  error", a token-limit stop gives a reply without a document
- `Guard` (`guard.go`) with `JevGuard`: `Check` asks Jev five yes/no
  questions on the last message (four injection questions and `on_task`),
  `Leaks` asks whether a reply reveals the instructions; `Thresholds`
  default to injection ≥ 0.70, on-task < 0.30, leak > 0.30
- `internal/textguard` (shared with the chat): `Unhide` removes invisible
  characters, `Links` finds links

| endpoint | codes |
| --- | --- |
| `GET /api/assistant/status` | 200 |
| `POST /api/assistant/editor` | 200, 422 invalid, 429 daily limit, 503 disabled or busy, 502 model error |

Config `MNEME_EDITOR_*`: `ANTHROPIC_API_KEY` (compose reads
`MNEME_ANTHROPIC_API_KEY`), `CLAUDE_MODEL` (`claude-haiku-5-5`),
`CLAUDE_EFFORT` (`medium`), `GEMINI_API_KEY` (compose reads
`MNEME_GEMINI_API_KEY`), `GEMINI_MODEL` (`gemini-2.5-flash`),
`GEMINI_ENDPOINT`, `TIMEOUT` 90 s,
`DAILY_LIMIT` 50, `PER_MINUTE` 8, `MAX_DOCUMENT_BYTES` 300000,
`MAX_OUTPUT_TOKENS` 32768. Jev comes from the chat config
(`MNEME_CONCIERGE_JEV_*`); without it the editor is off. The HTTP write
timeout is 120 s. The status answers `provider: claude|gemini` for the
privacy note.
