---
id: assistant-chat
type: feature
title: Assistant chat
summary: Titled conversations where Claude Haiku (Sonnet for an unhappy person) does deck work, advises, explains and reports progress; Jev gates injection, writes, replies and deletions.
tags: [feature, assistant, ai, chat, support]
related: [assistant-context, assistant-group, ai-library, adr-0037-haiku-leads-sonnet-on-demand, adr-0035-sonnet-leads-the-chat, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, jev-first-option-bias, ai-agents, billing]
sources: [internal/assistant/concierge/module.go, internal/assistant/concierge/usecase/service.go, internal/assistant/concierge/usecase/conversations.go, internal/assistant/concierge/domain/title.go, internal/assistant/concierge/domain/policy.go, internal/assistant/concierge/adapter/out/classifier/classifier.go, internal/assistant/concierge/adapter/out/agent/agent.go, internal/assistant/concierge/adapter/out/wiki/wiki.go, internal/assistant/concierge/usecase/gate.go, internal/assistant/concierge/replies/uk.json, internal/assistant/concierge/adapter/in/rest/rest.go, internal/assistant/concierge/eval/testdata/eval.jsonl, internal/assistant/deckops/deckops.go, kit/ai/jev/jev.go, kit/ai/claude/claude.go, web/src/components/ChatPanel.tsx, web/src/components/ReportsPage.tsx, web/src/lib/api.ts]
status: active
confidence: verified
last_verified: 2026-12-17@5725a15
---
# Assistant chat

A chat in the web app, the «асистент» tab and a round button on every page, kept as separate
conversations («розмови») the person creates, renames, switches and deletes. A person writes what
they want or what went wrong. Claude Haiku reads it with the whole conversation, does deck and
folder work (delete only after confirmation), files reports for developers, answers greetings and
«how do I» from a help catalog, advises how to learn, explains what the person studies, reads their
real progress, checks facts in Wikipedia, and owns its mistakes when corrected.
Jev checks first and gates every write and reply. Status: built 2026-12-01; model-led since
2026-12-17 ([ADR-0035](../decisions/ADR-0035-sonnet-leads-the-chat.md)), Haiku first with Sonnet for
an unhappy person ([ADR-0037](../decisions/ADR-0037-haiku-leads-sonnet-on-demand.md)). Off until
`MNEME_JEV_API_KEY` is set; without `MNEME_ANTHROPIC_API_KEY` requests get a template, bugs still
reach developers.

## Rules

- Every message but injection goes to the model; Jev gives a one-line route hint, not a route.
  The conversation wins over the hint: a bare topic means a deck, an objection means fix the cards.
- The assistant takes no initiative: no unasked advice, offers or ideas; after deck work the reply says
  only what was done.
- Deletion never happens from text alone: the assistant prepares it, the person confirms within ten
  minutes. Injection can at most produce such a button.
- The AI lock and ownership hold: the chat uses the same deck port as outside agents.
- Limits: the daily AI budget from the plan in model cost ([ADR-0023](../decisions/ADR-0023-ai-budget-in-model-cost.md),
  free $0.25, plus $1, pro $3) and a total for all people together (`MNEME_USAGE_TOTAL_DAILY_MICROS`, $5);
  2000 characters per message.
- Privacy: messages go to TypeSafe AI (Jev) and Anthropic, both in the US; lookup queries go to
  Wikipedia. The chat says so once, on first use (`lib/chat.ts::privacySeen`); the note does not
  name Wikipedia yet. The webhook carries only a link to the report; conversations are deleted
  after 90 days and with the account.

## Flows

A message:
1. `GET /api/assistant/chat/status` shows the button only when enabled;
   `GET /api/assistant/chat/conversations` lists the conversations and the web reopens the one
   remembered in local storage (`lib/chat.ts::loadConversation`) or the latest, then loads its
   messages from `.../conversations/{id}/messages`.
2. `POST /api/assistant/chat` with the conversation id (none starts one), the page (route and deck id),
   the last five failed API calls of ten minutes (ids replaced by `:id`) and the app version.
3. `concierge.Service.Chat` checks text and budget, finds the conversation (404 when it is gone or
   someone else's), titles it from the first saved message and asks Jev the
   classification questions with the last four turns; with a pending deletion also «confirm».
4. Invisible characters or injection above `INJECTION_MIN` stop the model; a bug or edge report
   is still filed. Otherwise `Service.act` runs the agent with 16 turns of history, each earlier
   reply followed by its action log («What you did in this turn: …», `concierge_messages.actions`),
   the page, failed requests and the hint (`usecase/service.go::hint`).
5. Tools over `deckops.Ops`: decks, cards, folders, `split_deck`, `report` (ui_bug, edge_case, feedback; one per
   run, filed with Jev duplicate marking), `escalate` (own failed work), `learning_stats` (cards,
   due, recall over 30 days, hardest cards; `internal/mneme/learning.go`) and `lookup` (uk/en
   Wikipedia, `adapter/out/wiki`). Deck data and lookup results sit between per-run markers; only
   links the user typed pass; at most 8 reads, 6 writes, 6 lookups. A reading in brackets with ў, э, ы,
   ъ or ё goes back to the model once (`agent/reading.go`), except in decks on such languages.
6. A Jev call gate before each write. Skipped for add or update on a deck made in the same run;
   a new deck or folder is never «overreach» (it blocked «створи 20 слів» at 0.40);
   deletions are blocked only for foreign instructions (`domain.Thresholds.Allows`).
7. The Jev reply gate reads the reply with plain facts (`doneFacts`), reports, evidence and earlier actions. Leaks, lures,
   links, language, false promises and unsupported claims block it: the model rewrites it once
   (`agent/rephrase.go`), then a template shows. Doubts about topic or tone, and about promises in
   small talk, are only logged (`domain.Harmless`). A stalled run may retry once on Sonnet.
8. Progress streams as SSE on `text/event-stream`; closing the stream stops the run, done work stays.
9. After a reply that may have changed decks or folders, the web reloads its deck and folder lists.

A deletion waits ten minutes in `concierge_pending_actions` → the web shows «видалити» / «скасувати» →
`POST /api/assistant/chat/actions/{id}` (owner only, once); a typed «так»/«ні» works through Jev confirm (approve listed last, threshold 0.85).

Conversations: the assistant page has a list beside the chat (new, open, rename inline, delete
after an inline «так»); the popover and narrow screens have a switcher in the head (title and a
menu with «нова розмова»). Create reuses an empty conversation, so repeated «нова розмова» does
not pile up blanks; 100 per user (`usecase.MaxConversations`).

Reports: admins open `/reports` (`GET /api/assistant/reports?status=new`, `PATCH` to seen, fixed, wontfix).

## Entry points

- `internal/assistant/concierge/usecase/service.go` (`Service.Chat`, `hint`, `actionLog`),
  `usecase/{conversations,gate}.go`, `adapter/out/agent/agent.go` (prompt, tools), `adapter/out/wiki/wiki.go`,
  `replies/uk.json` (fallbacks), routes in `adapter/in/rest/rest.go`.
- Eval sets `concierge/eval/testdata/{eval,gate,calls}.jsonl` (`task eval`); `internal/assistant/deckops/deckops.go`.
- `kit/ai/jev/jev.go`, `kit/ai/claude/claude.go`; web `ChatPanel.tsx`, `ReportsPage.tsx`, `lib/api.ts`.

## Integration

| with | how |
|---|---|
| cards | `deckops` over `internal/mneme/agent.go::agentDecks`; `RefusalError{Locked: true}` is the AI lock |
| ai-agents | shares `deckops` with the MCP tools and SKILL.md with the prompt |
| billing | daily budget through `bridges.go::aiBudget` |
| TypeSafe AI | model pinned to `jev-1.14.0`; a new model needs the eval runs; down means no writes |
| Anthropic | Messages API with tools, `claude-haiku-5-5`, strong `claude-sonnet-5-5`, prompt caching |
| Wikipedia | REST search and page summary, `kit/fetch` with 6 s timeout and 512 KiB cap |

## Gotchas

- Jev favours the first option: keep «approve» last ([jev-first-option-bias](../gotchas/jev-first-option-bias.md)).
- Image links in a write are an exfiltration channel: only links the user typed pass (`agent/links.go`).
- The handler moves its write deadline to six minutes; the gateway must not buffer `text/event-stream`.
- The call gate fails closed: a Jev outage stops chat writes; reads and replies still work.
- The gate must get plain facts, never a random template: «уже в списку» hid «створив набір».
- A tool whose output the reply may quote must call `note()`, or good replies fall back to templates.
- The reply gate hid good replies twice: advice over 600 characters, and 5 of 7 greetings («Привіт! Як
  справи?» on topic 0.29, «напишіть тему, і я зроблю набір» promises 0.67, 2026-12-17). Never block
  on topic or tone. Check `reply gate rejected` logs (`shown`) after prompt changes.
- Keep random or personal text out of the system prompt: it breaks the cache for every message.
- An empty Anthropic balance looks like «busy» to people; the log line is `agent failed` with 400.
- A failed lookup is a tool error, not a stop. Run `task eval` with a real key after threshold changes.
- Pending deletions are checked when prepared, not when confirmed; cards removed in between are skipped.
- Deck links exist only in the live reply; the history endpoint does not return them.
