# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | chat page and floating panel, page context, failed-call log, confirmation buttons, «Звернення» page, privacy note | call Jev or Claude directly; send search text, tokens or ids in failure paths |
| gateway | `/api/assistant/*` behind the session with `X-User-ID` | — |
| assistant `concierge` | budget check, classification, decision policy, templates, Claude with tools, reports, pending actions, retention | change decks except through `deckops` and cards `AgentService` |
| assistant `deckops` | deck reads and writes with one retry on a stale version, AI lock as a refusal | know about chat or MCP |
| mneme-kit `ai` | Jev, Claude and Gemini clients behind small interfaces, fakes for tests | hold product rules |
| cards | ownership, the AI lock, validation of every change | — |
| users | calls the assistant deletion hook when an account is deleted | — |
| Jev (TypeSafe AI) | route, tone, about-mneme and has-target scores | — |
| Claude (Anthropic) | tool use for deck work, report titles and summaries | delete without a pending action |
