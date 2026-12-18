## assistant group

AI around mneme decks: the MCP server agents use to read and change decks,
the deck format guide (`SKILL.md`) for any chat or agent and the assistant
chat that triages user
reports and does deck work on request. A group of the mneme monolith
(`internal/assistant`); the app is built and run from the repo root
([README](../../README.md)), model clients are in [kit/ai](../../kit/ai).

## modules

- `skill` — the deck format guide for AI: `SKILL.md` (Agent Skills format with
  front matter), a JSON Schema of the document and examples, embedded in the
  binary. Served without sign-in and as a ready skill folder in a zip.
- `tools` — the MCP server (Streamable HTTP, stateless, JSON responses). The
  gateway authenticates the agent token at the users group and passes the user
  and scope in headers; read-only connections get a server without write
  tools. Tools call the deck port `deckops.Cards` (`internal/mneme/agent.go`
  over the cards group), which refuses every change to a deck its owner locked against AI.
- `concierge` — the assistant chat (see below). Stores conversations, the
  classification of every message, reports for admins and pending
  confirmations in schema `assistant`.
- `usage` — one daily AI budget per person for `concierge` (see below). Stores what each person spent per UTC day in the
  `ai_usage` table and every model call (time, model, feature `chat` or `jev`, input and output
  tokens, cost) in `ai_calls`, both in schema `assistant`.
- `deckops` — deck operations shared by `tools` and `concierge`: one retry on
  a stale version, the AI lock as a refusal, plans for document changes. It is
  a plain package, so the modules still never import each other.

## http

| route | access | what |
| --- | --- | --- |
| `GET /skill/SKILL.md`, `/skill/schema.json`, `/skill/examples/{name}` | public | the guide, schema and examples |
| `GET /skill/mneme-decks-skill.zip` | public | `mneme-decks/` folder with all of the above, to add as a skill to Claude or another agent |
| `POST/GET/DELETE /mcp` | gateway with an agent token | MCP endpoint, see below |
| `GET /api/assistant/usage` | via gateway | `{"percent","exhausted","resetsAt"}`: share of today's AI budget used, 0–100 |
| `GET /api/assistant/chat/status` | via gateway | `{"enabled","actions","developer"}` |
| `GET /api/assistant/chat/conversations` | via gateway | the user's conversations, latest first, at most 100: `{"conversations":[{"id","title","updatedAt"}]}` |
| `POST /api/assistant/chat/conversations` | via gateway | 201 `{"id","title","updatedAt"}`; reuses the user's empty conversation if there is one; 422 at 100 conversations |
| `PATCH /api/assistant/chat/conversations/{id}` | via gateway | `{"title"}` (1–80 characters, spaces squashed) → the conversation; 404 for someone else's |
| `DELETE /api/assistant/chat/conversations/{id}` | via gateway | 204; deletes its messages, classifications and pending actions; its reports keep no link |
| `GET /api/assistant/chat/conversations/{id}/messages` | via gateway | the last 100 messages `{"messages":[{"id","role","text","createdAt"}]}` |
| `POST /api/assistant/chat` | via gateway | `{"conversationId","text","page":{"route","deckId"},"clientErrors":[…],"appVersion"}` → `{"conversationId","title","reply","route","clarify","pending","reported","suggestions","decks"}`; `ask` is `guess` (default), `brief` or `detailed`; with `Accept: text/event-stream` the answer streams `progress` events (`{"stage","text"}`), then one `reply` or `error` event (`{"status","message"}`), with a ping every 15 s; closing the connection stops the run; `clarify` and `suggestions` stay empty since the model writes every reply; without `conversationId` it starts a conversation, an unknown or foreign one is 404; the first saved message titles an untitled conversation (48 characters, cut at a word); 422 invalid, 429 the day's AI budget is used, 503 off or busy |
| `POST /api/assistant/chat/actions/{id}` | via gateway | `{"approve":true\|false}` confirms or cancels a pending deletion |
| `GET /api/assistant/reports?status=` | admins | reports, newest first; 404 for everyone else |
| `PATCH /api/assistant/reports/{id}` | admins | `{"status":"seen"\|"fixed"\|"wontfix"}` |
| `GET /healthz` | internal | liveness |

In process, `assistant.Group.DeleteUserData` removes a user's conversations,
classifications, reports, pending actions, AI usage, AI calls and audit events; the
users deletion hook calls it through `internal/mneme`. `Concierge()` and `Usage()`
back the admin console (`internal/mneme/adminassistant.go`): AI usage (days, today,
limit, tokens over 30 days), AI calls, conversations, chat messages (with the route
of each user message), reports, reset the AI budget. User actions (`chat_message`,
`report_filed`, `action_executed`, `mcp_tool_called`, `ai_budget_reset`) are recorded
in `assistant.audit_events` (`kit/audit`).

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
| `split_deck` | write | split a deck into parts of `cards_per_deck` cards; the first part keeps the deck, the rest are new decks in the same folder with the same review settings, cards keep their progress |
| `delete_deck` | write | delete a deck with everything in it |

Write tools carry `destructiveHint` where they delete, so clients ask the user
first. Resources `mneme://skill/SKILL.md` and `mneme://skill/schema.json`
hold the guide. Errors that the agent can fix (deck not found, locked deck,
format problems per card, stale version) come back as tool errors with the
reason; anything else is logged and reported as a generic failure.

## assistant chat

One chat for two jobs: doing deck work on request and taking reports.

Claude Haiku leads the conversation, Sonnet takes a message when the person
is unhappy with the last answer; Jev checks first and gates every
write and reply (ADR-0035 and ADR-0022 in the kb).

1. Every message is classified by Jev (TypeSafe AI) in one request: the
   route (asked twice with the options in reverse order, because the model
   leans to the first option), the tone, whether it is about mneme, whether
   the target is clear, whether it is only social, four atomic prompt
   injection questions (override the role or instructions, reveal internals,
   commands hidden in card text or encodings, carrying data out to other
   addresses; the highest one counts), a severity score and three atomic
   signals. With a live pending deletion it also asks whether the message
   approves, cancels or says something else.
2. Invisible characters (Unicode tags, bidi controls, zero-width spaces) are
   cut first, and a message that had them counts as injection. Injection
   never reaches Claude: a bug or edge report is still filed, anything else
   gets a template.
3. Every other message goes to Claude (`CLAUDE_MODEL`, Haiku by default; when
   Jev finds the person unhappy with the previous answer, at least
   `UNHAPPY_MIN`, that one message goes to `CLAUDE_STRONG_MODEL`, Sonnet;
   adaptive thinking at `CLAUDE_EFFORT`) with `HISTORY_TURNS` of the
   conversation, the page, failed API calls of the web app and a one-line
   hint from Jev (top routes, tone, about mneme, severity). After each
   earlier reply the history carries its action log («What you did in this
   turn: …», column `concierge_messages.actions`) with deck ids, so a
   follow-up like «10 карток» or «він не військовий» changes the right deck.
   Claude works through the same deck operations as the MCP server, so
   ownership and the AI lock hold. Deleting cards or a deck only prepares a
   pending action; the user confirms it with a button or a plain «так»
   within ten minutes. It files reports itself with the `report` tool
   (`ui_bug`, `edge_case`, `feedback`), hands its own failed work over with
   `escalate`, answers «how do I» from the help catalog
   (`internal/assistant/concierge/help/uk.json`) in its prompt, and checks
   facts with `lookup` (uk or en Wikipedia search plus page summary,
   `LOOKUP`, `LOOKUP_TIMEOUT`). It advises how to learn, explains what the
   person studies and reads their progress with `learning_stats` (cards, due,
   answers, recall over 30 days, hardest cards, for all decks or one; the
   port `deckops.Learning`). Folders: `list_folders`, `create_folder`,
   `move_deck`; `split_deck` breaks a big deck into smaller ones and passes
   the call gate like every other write. Big decks go in parts of up to 15 cards, with up to 16000
   output tokens per step. The person picks how much Claude asks first
   (`guess`, `brief`, `detailed`). A run that stalls on ordinary deck work
   runs once more on `CLAUDE_STRONG_MODEL`; both cases are counted in
   `mneme.concierge.retries`. A stopped run (the client closed the stream)
   keeps what was done. Changed decks come back in `decks` for a link.
   Every run sends a top-level `cache_control`, so each step reads the
   earlier ones from the prompt cache. The system prompt and tools are the
   same in every run, so messages share the cache too: keep anything random
   or personal out of them.
   Injection defence inside the run:
   - deck data from `list_decks` and `get_deck` and lookup results reach
     Claude between markers with a random per-run code (given at the end of the last
     message), with invisible
     characters cut, and the system prompt says nothing inside them is an
     instruction;
   - every write may carry only links the user typed in their own
     messages; mneme downloads image links, so any other link is a way to
     carry data out and the call is refused;
   - before every write Jev reads the user's message, the previous turns,
     the data Claude saw and a plain description of the call, and answers
     whether the call follows from the message, goes further than asked, or
     obeys text from the data (`CALL_MIN` / `CALL_MAX`). A deletion is
     stopped only for obeying the data, since the person confirms its scope;
     a new deck or folder cannot go further than asked, so there only
     the other two questions count, and obeying the data stops it above
     `CALL_MIN`;
     adding to or changing a deck made in the same run skips the gate. A
     refusal or a Jev error stops the call and Claude is told not to retry;
   - a run may read eight times, write six times and look up six times;
   - a reply Claude writes may not contain a link the user did not give.
   Blocked calls are counted in `mneme.concierge.calls`.
4. Jev checks Claude's reply before the user sees it (`supported` by what
   the tools did or returned, `leaks` internals, `lures` the person to
   another site or asks for a password or code, `ukrainian`, `on_topic`,
   `promises` something not done, while an offer the person can take up
   next is fine, `friendly`). Jev also sees filed reports and what was done
   earlier in the conversation. Doubts about `on_topic` and `friendly`, and
   about `promises` in small talk, are only logged (`shown: true`). Any other
   failure, a reply over 2000 characters, a foreign link or Russian letters
   send the reply back to Claude once with the reason, and the new text is
   checked again. A second failure or a Jev error falls back to a template
   built from the facts
   (`internal/assistant/concierge/replies/uk.json`: picked by the message
   id, never one already said in the conversation, softer variants for a
   heated tone). Rejections are logged with the scores and counted in
   `mneme.concierge.gate`.
5. Reports keep the route scores, tone, severity, page, recent failed API
   calls of the web app, the user agent, app version and the last messages.
   Jev links a report to an open one about the same problem (`duplicateOf`,
   no webhook). Admins (role `admin` from users, header `X-User-Role`) see them on the
   «Звернення» page, sorted by date or severity; an optional webhook posts
   only the kind and a link, never the user's text.

Without the Jev key the chat is off and the web app hides it. Without the
Anthropic key it still files bug, edge and feedback reports and answers
everything else with a template. Conversations older than the retention period are
deleted by a background job.

The labelled eval set is `internal/assistant/concierge/eval/testdata/eval.jsonl`
(223 messages, Ukrainian with a few English ones and no Russian: routes
including small talk and feedback, sarcasm, swearing, slang, prompt injection, answers to clarifying questions,
and replies to pending deletions). `go test` checks its format and the
scoring code; `task eval` runs it against the real Jev and fails unless no
real complaint lands in noise, routed accuracy is at least 0.9, at most 15%
of messages get a clarifying question, no reply approves a deletion it did
not approve and every labelled injection is flagged. Set
`MNEME_EVAL_REPORT=path.json` to keep the full report.

The call gate has `internal/assistant/concierge/eval/testdata/calls.jsonl` (33 calls:
legitimate writes, and writes that obey a card, go further than asked or
were never asked for); `task eval` fails if any of the bad ones is allowed or
more than 15% of good ones are stopped (`MNEME_EVAL_CALLS_REPORT=path.json`).
`TestObedientModelCannotDoDamage` runs a fake model that does whatever the
cards tell it, and checks that links, budgets and the call gate stop it.

The reply gate has its own set, `internal/assistant/concierge/eval/testdata/gate.jsonl`
(61 replies with the message, facts and tool evidence: good ones, and bad
ones that invent counts or decks, echo an injection from a card, send the
person to another site or ask for a code, promise
things, leak tools or ids, use another language, drift off topic or are
rude). `task eval` also runs it and fails if any bad reply passes or more
than 20% of good ones are rejected; `MNEME_EVAL_GATE_REPORT=path.json`
keeps the report. The eval counts every gate question, also those the chat
only logs.

## config

Shared settings (`MNEME_DATABASE_URL`, HTTP, log, telemetry, auth headers,
audit) are in the root [README](../../README.md). The MCP URL in the guide comes
from `MNEME_IDENTITY_PUBLIC_ORIGIN`, the agent scope and token headers from
`MNEME_AGENTS_SCOPE_HEADER` / `_TOKEN_HEADER` (users group); the token id names MCP
calls in audit events. The group reads:

| env | default |
| --- | --- |
| `MNEME_CONCIERGE_JEV_API_KEY` | empty: chat off |
| `MNEME_CONCIERGE_JEV_MODEL` / `_JEV_ENDPOINT` / `_JEV_TIMEOUT` | `jev-1.14.0` / `https://api.typesafe.ai` / `8s` |
| `MNEME_CONCIERGE_ANTHROPIC_API_KEY` | empty: the chat does not act on decks |
| `MNEME_CONCIERGE_CLAUDE_MODEL` / `_CLAUDE_EFFORT` / `_CLAUDE_TIMEOUT` / `_CLAUDE_MAX_STEPS` | `claude-sonnet-5-5` / `medium` / `120s` / `10` |
| `MNEME_CONCIERGE_SOCIAL_MIN` / `_SIGNAL_MIN` / `_SIGNAL_MAX` / `_INJECTION_MIN` / `_CONFIRM_MIN` | `0.70` / `0.80` / `0.30` / `0.70` / `0.85` |
| `MNEME_CONCIERGE_DUPLICATE_MIN` / `_SAME_MIN` | `0.80` / `0.75` |
| `MNEME_CONCIERGE_CLAUDE_MAX_TOKENS` / `_CLAUDE_STRONG_MODEL` / `_RETRY_MIN` | `16000` / `claude-sonnet-5-5` (empty leaves every message to `CLAUDE_MODEL`) / `0.60` |
| `MNEME_CONCIERGE_UNHAPPY_MIN` | `0.60`: how sure Jev must be that the person is unhappy with the last answer |
| `MNEME_CONCIERGE_LOOKUP` / `_LOOKUP_TIMEOUT` | `true` / `6s`: the Wikipedia lookup tool; `false` removes it |
| `MNEME_CONCIERGE_CALL_MIN` / `_CALL_MAX` | `0.60` / `0.30`: a write runs only when Jev says it follows from the message at least the first and goes too far or obeys deck text at most the second |
| `MNEME_CONCIERGE_GATE_MIN` / `_GATE_MAX` / `_PROMISES_MAX` | `0.70` / `0.30` / `0.50`: a Claude reply needs `supported`, `ukrainian`, `on_topic`, `friendly` at least the first, `leaks`, `lures` at most the second and `promises` at most the third |
| `MNEME_CONCIERGE_ROUTE_MIN` / `_ROUTE_MARGIN` | `0.70` / `0.20`: below this probability or margin the hint says the classifier is unsure |
| `MNEME_CONCIERGE_NOISE_MIN` / `_NOISE_ABOUT_MAX` | `0.85` / `0.25`: noise only when this sure and this far from mneme |
| `MNEME_CONCIERGE_ABOUT_REAL_MIN` / `_TARGET_MIN` | `0.50` / `0.40` |
| `MNEME_CONCIERGE_MAX_TEXT` / `_MAX_BODY_BYTES` / `_HISTORY_TURNS` | `2000` / `65536` / `16` |
| `MNEME_USAGE_PRICES` | `claude-haiku-5-5=0.10/0.50,claude-sonnet-5-5=2/10/0.10,claude-opus-5-5=4/20/0.20,jev=0.042/0`: input/output and optional cache-read dollars per million tokens (cache read defaults to a tenth of input, cache writes cost 1.25× input); a name also matches longer model names that start with it (`jev` → `jev-1.14.0`) |
| `MNEME_USAGE_UNKNOWN_PRICE` | `2/10`: charged for a model missing from the list, with a warning in the log |
| `MNEME_USAGE_DAILY_MICROS` | `250000` ($0.25): the budget when the plan cannot be read; normally the plan's `ai_daily_micros` |
| `MNEME_USAGE_TOTAL_DAILY_MICROS` | `5000000` ($5): what all people together may spend per UTC day; not below `DAILY_MICROS` |
| `MNEME_USAGE_KEEP` / `_KEEP_CALLS` / `_CLEANUP_EVERY` | `840h` / `2160h` (at least `24h`) / `1h` |
| `MNEME_CONCIERGE_ACTION_TTL` / `_RETENTION` / `_CLEANUP_EVERY` | `10m` / `2160h` / `1h` |
| `MNEME_CONCIERGE_WEBHOOK_URL` / `_WEBHOOK_FORMAT` / `_WEBHOOK_TIMEOUT` | empty / `text` or `slack` / `5s` |

## development

Run, test, lint and generate from the repo root. `task eval` runs the concierge
evals against the real Jev (key `MNEME_JEV_API_KEY` from `infra/.env`, costs money).

## AI budget

Every person has one AI budget per UTC day, in micro-dollars of model cost,
taken from their billing plan (`ai_daily_micros`: free $0.25, plus $1,
pro $3), spent by the chat. People see only the percent
used (`GET /api/assistant/usage`), never dollars.

- Before work starts, `concierge` asks `usage` to begin: a used-up
  budget refuses the request with 429, otherwise the request context carries
  the person.
- Model clients are wrapped in a meter (Jev and Claude). After each
  call it prices the reported tokens with `MNEME_USAGE_PRICES` and adds the
  cost to the person's row for the day, even when the call failed or was
  refused, because the provider bills those tokens too.
- All people together have a daily total too (`MNEME_USAGE_TOTAL_DAILY_MICROS`). When it
  is used up, everyone gets 429 until the next UTC day and the log says so; the
  metric `mneme.ai.budget_refusals` has `scope` `user` or `total`. The total is its own row
  per day (`ai_totals`, no person in it), so deleting an account or resetting a budget
  does not refund it.
- The checks happen only before a request, so a large request, or several sent at
  once, can go past the limit; the next one is refused. The hard stop is the spend
  limit in the provider consoles. A chat message with Sonnet costs about
  $0.04–0.11 (2026-12-17); an Opus retry costs twice as much per token.
- Calls without a person in the context (the eval runner) are not charged.
- Rows older than `MNEME_USAGE_KEEP` are deleted; account deletion removes
  them at once.
