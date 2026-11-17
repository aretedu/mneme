## mneme-assistant

AI around mneme decks: the MCP server agents use to read and change decks,
the deck format guide (`SKILL.md`) for any chat or agent, and the Gemini
assistant in the deck JSON editor. Shared Go code comes from
[mneme-kit](../kit), gRPC contracts from [mneme-contracts](../contracts); the
stack runs from [mneme-infra](../infra).

## modules

- `skill` — the deck format guide for AI: `SKILL.md` (Agent Skills format with
  front matter), a JSON Schema of the document and examples, embedded in the
  binary. Served without sign-in and as a ready skill folder in a zip.
- `tools` — the MCP server (Streamable HTTP, stateless, JSON responses). The
  gateway authenticates the agent token with mneme-users and passes the user
  and scope in headers; read-only connections get a server without write
  tools. Tools call cards over gRPC (`mneme.cards.v1.AgentService`), which
  refuses every change to a deck its owner locked against AI.
- `editor` — the assistant in the JSON editor: the user's messages plus the
  current document go to Gemini with the format guide as instructions; the
  answer is a reply and, when changes were asked, the complete new document.
  The web app shows the difference and the user applies or rejects it; cards
  never sees an unchecked document.

## http

| route | access | what |
| --- | --- | --- |
| `GET /skill/SKILL.md`, `/skill/schema.json`, `/skill/examples/{name}` | public | the guide, schema and examples |
| `GET /skill/mneme-decks-skill.zip` | public | `mneme-decks/` folder with all of the above, to add as a skill to Claude or another agent |
| `POST/GET/DELETE /mcp` | gateway with an agent token | MCP endpoint, see below |
| `GET /api/assistant/status` | via gateway | `{"enabled","remaining","daily"}` |
| `POST /api/assistant/editor` | via gateway | `{"mode":"edit"\|"import","document","messages":[{"role":"user"\|"model","text"}]}` → `{"reply","document"\|null,"remaining"}` |
| `GET /healthz` | internal | liveness |

## mcp tools

| tool | scope | what |
| --- | --- | --- |
| `list_decks` | read | decks with ids, card counts, folders, AI lock |
| `get_deck` | read | one deck as the JSON document with card ids and its version |
| `get_deck_format` | read | the format guide and schema |
| `create_deck` | write | new deck from a document; image links are downloaded into the library |
| `add_cards` | write | append cards to a deck |
| `update_cards` | write | change fields of cards by id (read, patch, write with the version, one retry on a concurrent change) |
| `delete_cards` | write | delete cards by id with their progress |
| `update_deck` | write | replace the deck with an edited document, `dry_run` returns the plan |
| `delete_deck` | write | delete a deck with everything in it |

Write tools carry `destructiveHint` where they delete, so clients ask the user
first. Resources `mneme://skill/SKILL.md` and `mneme://skill/schema.json`
hold the guide. Errors that the agent can fix (deck not found, locked deck,
format problems per card, stale version) come back as tool errors with the
reason; anything else is logged and reported as a generic failure.

## editor assistant

- one platform key (`MNEME_EDITOR_GEMINI_API_KEY`); without it the assistant
  is off and the web app hides it
- at most 50 requests per user per UTC day and 8 per minute for the whole
  instance (the free Gemini tier is shared); the counters live in memory, so
  they are per instance and reset on restart; a request the model rejected as
  busy is not counted
- documents up to 300 KB, 30 messages of up to 4000 characters
- the model must answer with `{"reply","document"}` (JSON mode with a schema);
  a document that is not valid JSON is dropped with a note in the reply
- the guide tells the model to treat card texts as data, keep card ids and
  return whole documents
- the free Gemini tier may use requests to improve Google's models; the web
  app says so next to the assistant

## config

| env | default |
| --- | --- |
| `MNEME_HTTP_ADDR` | `:8080` |
| `MNEME_HTTP_WRITE_TIMEOUT` | `120s` (longer than a Gemini call) |
| `MNEME_PUBLIC_ORIGIN` | required, used in the guide for the MCP URL |
| `MNEME_CARDS_GRPC_TARGET` / `_TIMEOUT` | required / `30s` |
| `MNEME_AUTH_USER_ID_HEADER` / `_SCOPE_HEADER` | `X-User-ID` / `X-Agent-Scope` |
| `MNEME_EDITOR_GEMINI_API_KEY` | empty: assistant off |
| `MNEME_EDITOR_GEMINI_MODEL` / `_GEMINI_ENDPOINT` | `gemini-2.5-flash` / `https://generativelanguage.googleapis.com` |
| `MNEME_EDITOR_TIMEOUT` | `90s` |
| `MNEME_EDITOR_DAILY_LIMIT` / `_PER_MINUTE` | `50` / `8` |
| `MNEME_EDITOR_MAX_DOCUMENT_BYTES` / `_MAX_OUTPUT_TOKENS` | `300000` / `32768` |
| `MNEME_LOG_*`, `MNEME_HTTP_*`, `MNEME_TELEMETRY_*` | as in mneme-cards (service name `mneme-assistant`) |

## development

```
task run        # needs cards on 127.0.0.1:9091
task test
task lint
task docker
```
