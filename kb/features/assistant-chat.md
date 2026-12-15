---
id: assistant-chat
type: feature
title: Assistant chat
summary: One chat classifies each message with Jev, does deck work through Claude Haiku with confirmed deletions, files reports for developers, answers small talk from templates, refuses injection.
tags: [feature, assistant, ai, chat, support]
related: [assistant-context, assistant-group, ai-library, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, jev-first-option-bias, ai-agents, billing]
sources: [internal/assistant/concierge/module.go, internal/assistant/concierge/usecase/service.go, internal/assistant/concierge/domain/policy.go, internal/assistant/concierge/adapter/out/classifier/classifier.go, internal/assistant/concierge/adapter/out/agent/agent.go, internal/assistant/concierge/replies/uk.json, internal/assistant/concierge/adapter/in/rest/rest.go, internal/assistant/concierge/eval/testdata/eval.jsonl, internal/assistant/deckops/deckops.go, kit/ai/jev/jev.go, kit/ai/claude/claude.go, web/src/components/ChatPanel.tsx, web/src/components/ReportsPage.tsx, web/src/lib/api.ts]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Assistant chat

One chat in the web app, the «асистент» tab and a round button on every page. A person writes what
they want or what went wrong; the assistant classifies the message, then does deck work (delete only
after confirmation), files a report for developers, takes wishes, answers greetings and «how do I»
from templates and a help catalog, refuses injection, asks one short question when unsure, and lets
noise pass. Jev decides everything that is a classification; Claude does only cleared deck work.
Status: built 2026-12-01, Jev-first round 2026-12-06 ([ADR-0022](../decisions/ADR-0022-jev-first-gate.md));
off until `MNEME_JEV_API_KEY` is set, deck work needs `MNEME_ANTHROPIC_API_KEY`; the full eval
against the real Jev still waits for the owner's key.

## Rules

- Tone is scored on its own axis and never decides the route: a heated real complaint goes to
  developers with a softer reply. Missing a real complaint is worse than a false report, so noise
  needs a high score and a low «about mneme» score.
- Routes: `ui_bug`, `edge_case` and `feedback` → a report; `business_blocked` → help article or the
  assistant does it; `request` → deck work; `noise` and `small_talk` → a template; unclear → one
  question, after which the most likely real route is taken and marked uncertain.
- Deletion never happens from text alone: the assistant prepares it, the person confirms within ten
  minutes. Injection can at most produce such a button.
- The AI lock and ownership hold: the chat uses the same deck port as outside agents.
- Limits: the daily AI budget from the plan in model cost ([ADR-0023](../decisions/ADR-0023-ai-budget-in-model-cost.md)); 2000 characters per message.
- Privacy: messages go to TypeSafe AI (Jev) and Anthropic, both in the US; the chat says so once, on
  first use (`lib/chat.ts::privacySeen`, kept in local storage); the
  webhook carries only a link to the report; conversations are deleted after 90 days and with the account.
- Jev returns calibrated probabilities per option, which the policy needs; Claude Haiku is cheap and
  follows tool schemas. Rejected: one Claude call that classifies and acts; Gemini for
  classification; a human inbox ([ADR-0020](../decisions/ADR-0020-assistant-chat-triage.md)).

## Flows

A message:
1. `GET /api/assistant/chat/status` shows the button only when enabled; `GET /api/assistant/chat`
   restores the conversation if younger than 24 h.
2. `POST /api/assistant/chat` with the page (route and deck id only), the last five failed API calls
   of ten minutes (ids replaced by `:id`) and the app version.
3. `concierge.Service.Chat` checks text and budget, finds the conversation, joins a pending
   clarification with its answer.
4. One Jev request asks twelve questions (route in both orders, tone, about mneme, target, social,
   injection, severity, asks action, asks how, reports broken), plus «confirm» when a deletion is pending.
5. `domain.Decide` picks the route or a question. Invisible characters count as injection; injection
   above `INJECTION_MIN` stops everything but a report, and Claude never sees the message.
6. Reports: Claude writes title and summary, Jev marks duplicates of the same kind from 14 days.
   `business_blocked`: Jev picks a help article (`help/uk.json`) or hands over to Claude.
   `request`: Jev resolves action and deck; Claude gets only that tool, or all twelve over
   `deckops.Ops`, including folders (`list_folders`, `create_folder`, `move_deck`, intent `organize`).
   A question Claude asks (`ask_user`) sets `awaiting = answer`: the reply goes back to Claude with
   the original request, unless it is a confident bug report or injection.
7. Inside a run: deck data between per-run markers, only links the user typed, a Jev call gate before
   each write, at most six reads and three writes. Claude's reply passes the Jev reply gate or gives
   way to a template. A stalled run may retry once on the stronger model.
8. Progress streams as SSE on `text/event-stream`; closing the stream stops Claude, done work stays.
9. After a reply that may have changed decks or folders, the web reloads its deck and folder lists,
   and a deck page whose deck is not in the list reloads them once before saying it is missing.

A deletion: `delete_cards`/`delete_deck` store a `concierge_pending_actions` row (ten minutes) →
the web shows «видалити» / «скасувати» → `POST /api/assistant/chat/actions/{id}` (owner only, once);
a typed «так»/«ні» works through Jev confirm (approve listed last, threshold 0.85).

Reports: admins open `/reports` (`GET /api/assistant/reports?status=new`, `PATCH` to seen, fixed, wontfix).

## Entry points

- `internal/assistant/concierge/usecase/service.go` (`Service.Chat`), `domain/policy.go` (`Decide`),
  `adapter/out/classifier/classifier.go` (Jev questions), `adapter/out/agent/agent.go` (Claude tools,
  pending deletions), `replies/uk.json`, routes in `adapter/in/rest/rest.go`.
- Eval set `concierge/eval/testdata/eval.jsonl` (`task eval`); `internal/assistant/deckops/deckops.go`.
- `kit/ai/jev/jev.go`, `kit/ai/claude/claude.go`; web `ChatPanel.tsx`, `ReportsPage.tsx`, `lib/api.ts`.

## Integration

| with | how |
|---|---|
| cards | `deckops` over `internal/mneme/agent.go::agentDecks`; `RefusalError{Locked: true}` is the AI lock |
| ai-agents | shares `deckops` with the MCP tools and SKILL.md with the prompt |
| billing | daily budget through `bridges.go::aiBudget` |
| TypeSafe AI | model pinned to `jev-1.14.0`; a new model needs both eval runs; down means templates only |
| Anthropic | Messages API with tools, `claude-haiku-5-5` |

## Gotchas

- Jev favours the first option: ask the route in both orders, keep «approve» last
  ([jev-first-option-bias](../gotchas/jev-first-option-bias.md)).
- Image links in a write are an exfiltration channel: only links the user typed pass (`agent/links.go`).
- A 30-card deck once ran out of output tokens; Claude writes parts of 15 cards.
- The handler moves its write deadline to six minutes; the gateway must not buffer `text/event-stream`.
- The call gate fails closed: a Jev outage stops chat writes; reads and replies still work. A gate
  error shows the template, never unchecked text.
- A tool whose output the reply may quote must call `note()`, or good replies fall back to templates.
- A spike in `mneme.concierge.gate{mneme.gate="unsupported"}` after a prompt or model change means
  Claude drifted, not that Jev broke.
- Help answers quote UI labels; a renamed button must be renamed in `help/uk.json` too.
- Thresholds are tuned on paper; run `task eval` with a real key after any change.
- Pending deletions are checked when prepared, not when confirmed; cards removed in between are skipped.
- Deck links exist only in the live reply; the history endpoint does not return them.
