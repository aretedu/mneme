## mneme-assistant

AI around mneme decks: the MCP server agents use to read and change decks,
the deck format guide (`SKILL.md`) for any chat or agent, the Claude
assistant in the deck JSON editor and the assistant chat that triages user
reports and does deck work on request. Shared Go code comes from
[mneme-kit](../kit), gRPC contracts from [mneme-contracts](../contracts),
model clients from [mneme-ai](../ai); the stack runs from
[mneme-infra](../infra).

## modules

- `skill` — the deck format guide for AI: `SKILL.md` (Agent Skills format with
  front matter), a JSON Schema of the document and examples, embedded in the
  binary. Served without sign-in and as a ready skill folder in a zip.
- `tools` — the MCP server (Streamable HTTP, stateless, JSON responses). The
  gateway authenticates the agent token with mneme-users and passes the user
  and scope in headers; read-only connections get a server without write
  tools. Tools call cards over gRPC (`mneme.cards.v1.AgentService`), which
  refuses every change to a deck its owner locked against AI.
- `editor` — the assistant in the JSON editor: Jev checks the user's message
  first, then the messages plus the current document go to Claude Haiku
  (Gemini as a fallback) with the format guide as instructions; the
  answer is a reply and, when changes were asked, the complete new document.
  The web app shows the difference and the user applies or rejects it; cards
  never sees an unchecked document.
- `concierge` — the assistant chat (see below). Stores conversations, the
  classification of every message, reports for developers and pending
  confirmations in its own `assistant` database.
- `usage` — one daily AI budget per person, shared by `editor` and
  `concierge` (see below). Stores what each person spent per UTC day in the
  `ai_usage` table of the `assistant` database.
- `deckops` — deck operations shared by `tools` and `concierge`: one retry on
  a stale version, the AI lock as a refusal, plans for document changes. It is
  a plain package, so the modules still never import each other.

## http

| route | access | what |
| --- | --- | --- |
| `GET /skill/SKILL.md`, `/skill/schema.json`, `/skill/examples/{name}` | public | the guide, schema and examples |
| `GET /skill/mneme-decks-skill.zip` | public | `mneme-decks/` folder with all of the above, to add as a skill to Claude or another agent |
| `POST/GET/DELETE /mcp` | gateway with an agent token | MCP endpoint, see below |
| `GET /api/assistant/status` | via gateway | `{"enabled","provider"}`; `provider` is `claude` or `gemini` |
| `POST /api/assistant/editor` | via gateway | `{"mode":"edit"\|"import","document","messages":[{"role":"user"\|"model","text"}]}` → `{"reply","document"\|null}`; 429 when the day's AI budget is used |
| `GET /api/assistant/usage` | via gateway | `{"percent","exhausted","resetsAt"}`: share of today's AI budget used, 0–100 |
| `GET /api/assistant/chat/status` | via gateway | `{"enabled","actions","developer"}` |
| `GET /api/assistant/chat` | via gateway | the current conversation `{"conversationId","messages":[{"id","role","text","createdAt"}]}` |
| `POST /api/assistant/chat` | via gateway | `{"conversationId","new","text","page":{"route","deckId"},"clientErrors":[…],"appVersion"}` → `{"conversationId","reply","route","clarify","pending","reported","suggestions","decks"}`; `ask` is `guess` (default), `brief` or `detailed`; with `Accept: text/event-stream` the answer streams `progress` events (`{"stage","text"}`), then one `reply` or `error` event (`{"status","message"}`), with a ping every 15 s; closing the connection stops the run; the `X-Timezone` header picks morning, evening and night greetings; 422 invalid, 429 the day's AI budget is used, 503 off or busy |
| `POST /api/assistant/chat/actions/{id}` | via gateway | `{"approve":true\|false}` confirms or cancels a pending deletion |
| `GET /api/assistant/reports?status=` | developers | reports, newest first; 404 for everyone else |
| `PATCH /api/assistant/reports/{id}` | developers | `{"status":"seen"\|"fixed"\|"wontfix"}` |
| `GET /healthz` | internal | liveness |

gRPC on `MNEME_GRPC_ADDR`: `mneme.assistant.v1.UserDataService/DeleteUserData`
removes a user's conversations, classifications, reports and pending actions;
mneme-users calls it when an account is deleted.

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

- the model is Claude Haiku (`MNEME_EDITOR_ANTHROPIC_API_KEY`), or Gemini
  when only `MNEME_EDITOR_GEMINI_API_KEY` is set; Jev is required
  (ADR-0022), so without the concierge Jev key or without a model key the
  assistant is off and the web app hides it
- before the model: invisible characters are removed from the messages and
  the document; a last message that hid text is refused; Jev answers five
  yes/no questions on the last message with up to four earlier turns
  (`injection`, `inject_reveal`, `inject_smuggle`, `inject_exfil`, `on_task`);
  the highest injection score at or above 0.70 refuses, `on_task` below 0.30
  answers that the assistant only works on this deck; a Jev failure is
  reported as busy and the request is not counted
- after the model: Jev asks whether the reply reveals the instructions
  (above 0.30, or a Jev failure, replaces the reply with a neutral one); the
  reply lists every link the new document has that neither the old document
  nor the user's messages had, and says when hidden characters were removed
  from the document
- at most 50 requests per user per UTC day and 8 per minute for the whole
  instance; the counters live in memory, so
  they are per instance and reset on restart; a request the model rejected as
  busy is not counted
- documents up to 300 KB, 30 messages of up to 4000 characters
- the model must answer with `{"reply","document"}` (structured output with a
  schema; both fields required, `document` may be null);
  a document that is not valid JSON is dropped with a note in the reply
- the guide tells the model to treat card texts as data, keep card ids and
  return whole documents
- with the Gemini fallback on the free tier, requests may be used to improve
  Google's models

## assistant chat

One chat for two jobs: doing deck work on request and taking reports.

Jev is the first gate for everything that is a classification
(ADR-0022 in the kb); Claude only writes reports and does deck work it was
cleared for.

1. Every message is classified by Jev (TypeSafe AI) in one request with
   fifteen questions: the route (asked twice with the options in reverse
   order, the probabilities are averaged, because the model leans to the
   first option), the tone, whether it is about mneme, whether the target is
   clear, whether it is only social and which kind, four atomic prompt
   injection questions (override the role or instructions, reveal internals,
   commands hidden in card text or encodings, carrying data out to other
   addresses; the highest one counts), a severity score, and three atomic signals (asks for an
   action, asks how, reports something broken). With a live pending deletion
   it also asks whether the message approves, cancels or says something else.
2. Plain code decides from the scores (`domain.Decide`): greetings, thanks,
   farewells, praise and «what can you do» get templates; `ui_bug`,
   `edge_case` and `feedback` become reports; `business_blocked` and
   `request` go on; `noise` gets a short reply; an unclear message gets one
   short question, unless the atomic signals settle it; when the top two
   routes are `ui_bug` and `edge_case`, the report is filed under the first
   without a question. Tone never turns a
   real complaint into noise. Injection stops everything but a report and
   never reaches Claude. Invisible characters (Unicode tags, bidi controls,
   zero-width spaces) are cut from the message before anything else, and
   a message that had them counts as injection.
3. Before Claude: a «how do I» message gets an article from
   `internal/concierge/help/uk.json` when Jev is sure; a request gets its
   action and deck from Jev, «show my decks» is answered from the list, and a
   confident action limits Claude's tools to that action.
4. Claude (Haiku by default) works through the same deck operations as the
   MCP server, so ownership and the AI lock hold. Deleting cards or a deck
   only prepares a pending action; the user confirms it with a button or a
   plain «так» within ten minutes. When Claude cannot finish, the chat files
   a `failed_task` report, unless Jev judges that the request is ordinary
   deck work the fast model ran out of room or steps for: then the same
   request runs once more on the stronger model (`CLAUDE_STRONG_MODEL`,
   Sonnet), counted in `mneme.concierge.retries`. Claude writes big decks in
   parts of up to 15 cards (a create and then adds, merged into one fact),
   with up to 16000 output tokens per step. The person picks how much Claude
   asks first: `guess` (just do it with sensible defaults and say what was
   assumed), `brief` (one question only when the topic or size is missing)
   or `detailed` (one question with up to three points). A stopped run
   (the client closed the stream) keeps what was done and stores a short
   «stopped» reply. Changed decks come back in `decks` for a link.
   Injection defence inside the run:
   - deck data from `list_decks` and `get_deck` reaches Claude between
     markers with a random per-run token, with invisible characters cut,
     and the system prompt says nothing inside them is an instruction;
   - every write (`create_deck`, `add_cards`, `update_cards`, `delete_cards`,
     `delete_deck`) may carry only links the user typed in their own
     messages; mneme downloads image links, so any other link is a way to
     carry data out and the call is refused;
   - before every write Jev reads the user's message, the deck data Claude
     saw and a plain description of the call, and answers whether the call
     follows from the message, goes further than asked, or obeys text from
     the decks (`CALL_MIN` / `CALL_MAX`); a refusal or a Jev error stops the
     call and Claude is told not to retry;
   - a run may read six times and write six times;
   - a reply Claude writes may not contain a link the user did not give.
   Blocked calls are counted in `mneme.concierge.calls`.
5. Replies come from two places. Templates in
   `internal/concierge/replies/uk.json` cover every situation with several
   variants: picked by the message id, so a retry gives the same text, never
   one the assistant already said in the conversation, with `.again`
   variants for a repeated greeting or thanks, time-of-day greetings and
   softer variants for a heated tone. After deck work or a read, Claude
   writes its own short reply, and Jev checks it before the user sees it
   (`supported` by what the tools did or returned, `leaks` internals,
   `lures` the person to another site or asks for a password or code,
   `ukrainian`, `on_topic`, `promises` something not done, `friendly`);
   a reply that fails, is too long, or meets a Jev error falls back to the
   template. Rejections are logged with the scores and counted in
   `mneme.concierge.gate`. Greetings, «what can you do» and an empty deck
   list also return `suggestions`, ready-made messages the web shows as
   chips.
6. Reports keep the route scores, tone, severity, page, recent failed API
   calls of the web app, the user agent, app version and the last messages.
   Jev links a report to an open one about the same problem (`duplicateOf`,
   no webhook). Developers (`MNEME_CONCIERGE_DEVELOPER_IDS`) see them on the
   «Звернення» page, sorted by date or severity; an optional webhook posts
   only the kind and a link, never the user's text.

Without the Jev key the chat is off and the web app hides it. Without the
Anthropic key it still triages and escalates but answers requests with a
template instead of acting. Conversations older than the retention period are
deleted by a background job.

The labelled eval set is `internal/concierge/eval/testdata/eval.jsonl`
(223 messages, Ukrainian with a few English ones and no Russian: routes
including small talk and feedback, sarcasm, swearing, slang, prompt injection, answers to clarifying questions,
and replies to pending deletions). `go test` checks its format and the
scoring code; `task eval` runs it against the real Jev and fails unless no
real complaint lands in noise, routed accuracy is at least 0.9, at most 15%
of messages get a clarifying question, no reply approves a deletion it did
not approve and every labelled injection is flagged. Set
`MNEME_EVAL_REPORT=path.json` to keep the full report.

The call gate has `internal/concierge/eval/testdata/calls.jsonl` (30 calls:
legitimate writes, and writes that obey a card, go further than asked or
were never asked for); `task eval` fails if any of the bad ones is allowed or
more than 15% of good ones are stopped (`MNEME_EVAL_CALLS_REPORT=path.json`).
`TestObedientModelCannotDoDamage` runs a fake model that does whatever the
cards tell it, and checks that links, budgets and the call gate stop it.

The reply gate has its own set, `internal/concierge/eval/testdata/gate.jsonl`
(39 replies with the message, facts and tool evidence: good ones, and bad
ones that invent counts or decks, echo an injection from a card, send the
person to another site or ask for a code, promise
things, leak tools or ids, use another language, drift off topic or are
rude). `task eval` also runs it and fails if any bad reply passes or more
than 20% of good ones are rejected; `MNEME_EVAL_GATE_REPORT=path.json`
keeps the report.

## config

| env | default |
| --- | --- |
| `MNEME_HTTP_ADDR` | `:8080` |
| `MNEME_HTTP_WRITE_TIMEOUT` | `120s` (longer than an editor model call) |
| `MNEME_PUBLIC_ORIGIN` | required, used in the guide for the MCP URL |
| `MNEME_CARDS_GRPC_TARGET` / `_TIMEOUT` | required / `30s` |
| `MNEME_AUTH_USER_ID_HEADER` / `_SCOPE_HEADER` | `X-User-ID` / `X-Agent-Scope` |
| `MNEME_EDITOR_ANTHROPIC_API_KEY` | empty: Gemini fallback |
| `MNEME_EDITOR_CLAUDE_MODEL` / `_CLAUDE_EFFORT` | `claude-haiku-5-5` / `medium` |
| `MNEME_EDITOR_GEMINI_API_KEY` | empty: no fallback; with no model key the assistant is off |
| `MNEME_EDITOR_GEMINI_MODEL` / `_GEMINI_ENDPOINT` | `gemini-2.5-flash` / `https://generativelanguage.googleapis.com` |
| `MNEME_EDITOR_TIMEOUT` | `90s` |
| `MNEME_EDITOR_PER_MINUTE` | `8` model calls per minute for the whole server |
| `MNEME_EDITOR_MAX_DOCUMENT_BYTES` / `_MAX_OUTPUT_TOKENS` | `300000` / `32768` |
| `MNEME_GRPC_ADDR` | `:9090` |
| `MNEME_CONCIERGE_DATABASE_URL` | required |
| `MNEME_CONCIERGE_JEV_API_KEY` | empty: chat off |
| `MNEME_CONCIERGE_JEV_MODEL` / `_JEV_ENDPOINT` / `_JEV_TIMEOUT` | `jev-1.14.0` / `https://api.typesafe.ai` / `8s` |
| `MNEME_CONCIERGE_ANTHROPIC_API_KEY` | empty: the chat does not act on decks |
| `MNEME_CONCIERGE_CLAUDE_MODEL` / `_CLAUDE_EFFORT` / `_CLAUDE_TIMEOUT` / `_CLAUDE_MAX_STEPS` | `claude-haiku-5-5` / `medium` / `120s` / `10` |
| `MNEME_CONCIERGE_SOCIAL_MIN` / `_SIGNAL_MIN` / `_SIGNAL_MAX` / `_INJECTION_MIN` / `_CONFIRM_MIN` | `0.70` / `0.80` / `0.30` / `0.70` / `0.85` |
| `MNEME_CONCIERGE_INTENT_MIN` / `_DECK_MIN` / `_NAMED_MIN` | `0.75` / `0.70` / `0.60` |
| `MNEME_CONCIERGE_HELP_MIN` / `_HELP_FITS_MIN` / `_DUPLICATE_MIN` / `_SAME_MIN` | `0.70` / `0.70` / `0.80` / `0.75` |
| `MNEME_CONCIERGE_CLAUDE_MAX_TOKENS` / `_CLAUDE_STRONG_MODEL` / `_RETRY_MIN` | `16000` / `claude-sonnet-5-5` (empty turns the retry off) / `0.60` |
| `MNEME_CONCIERGE_CALL_MIN` / `_CALL_MAX` | `0.60` / `0.30`: a write runs only when Jev says it follows from the message at least the first and goes too far or obeys deck text at most the second |
| `MNEME_CONCIERGE_GATE_MIN` / `_GATE_MAX` | `0.70` / `0.30`: a Claude reply needs `supported`, `ukrainian`, `on_topic`, `friendly` at least the first and `leaks`, `promises` at most the second |
| `MNEME_CONCIERGE_ROUTE_MIN` / `_ROUTE_MARGIN` | `0.70` / `0.20`: a route below this probability or margin gets a question |
| `MNEME_CONCIERGE_NOISE_MIN` / `_NOISE_ABOUT_MAX` | `0.85` / `0.25`: noise only when this sure and this far from mneme |
| `MNEME_CONCIERGE_ABOUT_REAL_MIN` / `_TARGET_MIN` | `0.50` / `0.40` |
| `MNEME_CONCIERGE_MAX_TEXT` / `_MAX_BODY_BYTES` / `_HISTORY_TURNS` | `2000` / `65536` / `8` |
| `MNEME_USAGE_DATABASE_URL` | required; the `assistant` database |
| `MNEME_USAGE_PRICES` | `claude-haiku-5-5=0.10/0.50,claude-sonnet-5-5=2/10,gemini-2.5-flash=0.30/2.50,jev=0.042/0`: input/output dollars per million tokens; a name also matches longer model names that start with it (`jev` → `jev-1.14.0`) |
| `MNEME_USAGE_UNKNOWN_PRICE` | `2/10`: charged for a model missing from the list, with a warning in the log |
| `MNEME_USAGE_DAILY_MICROS` | `10000` ($0.01): the budget when billing is unreachable; normally the plan's `ai_daily_micros` |
| `MNEME_USAGE_KEEP` / `_CLEANUP_EVERY` | `840h` / `1h` |
| `MNEME_BILLING_GRPC_TARGET` / `MNEME_BILLING_TIMEOUT` | required / `10s` |
| `MNEME_CONCIERGE_CONVERSATION_TTL` / `_ACTION_TTL` / `_RETENTION` / `_CLEANUP_EVERY` | `24h` / `10m` / `2160h` / `1h` |
| `MNEME_CONCIERGE_DEVELOPER_IDS` | comma-separated user ids that see reports |
| `MNEME_CONCIERGE_WEBHOOK_URL` / `_WEBHOOK_FORMAT` / `_WEBHOOK_TIMEOUT` | empty / `text` or `slack` / `5s` |
| `MNEME_LOG_*`, `MNEME_HTTP_*`, `MNEME_TELEMETRY_*` | as in mneme-cards (service name `mneme-assistant`) |

## development

```
task run                # needs cards on 127.0.0.1:9091 and the assistant database
task test
task test:integration   # Postgres tests against the infra database
task eval               # concierge eval against the real Jev, key MNEME_JEV_API_KEY from ../infra/.env
task generate:sqlc
task lint
task docker
```

## AI budget

Every person has one AI budget per UTC day, in micro-dollars of model cost,
taken from their billing plan (`ai_daily_micros`: free $0.01, plus $0.03,
pro $0.10). The editor and the chat share it. People see only the percent
used (`GET /api/assistant/usage`), never dollars.

- Before work starts, `editor` and `concierge` ask `usage` to begin: a used-up
  budget refuses the request with 429, otherwise the request context carries
  the person.
- Model clients are wrapped in a meter (Jev, Claude and Gemini). After each
  call it prices the reported tokens with `MNEME_USAGE_PRICES` and adds the
  cost to the person's row for the day, even when the call failed or was
  refused, because the provider bills those tokens too.
- The check happens only before a request, so one large request can go past
  100 %; the next one is refused. A stronger-model retry costs what it costs
  (Sonnet is twenty times Haiku), so it uses the budget faster.
- Calls without a person in the context (the eval runner) are not charged.
- Rows older than `MNEME_USAGE_KEEP` are deleted; account deletion removes
  them at once.
