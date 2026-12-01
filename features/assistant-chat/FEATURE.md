# Assistant chat

One chat in the web app, reachable from the «асистент» tab and from a round
button in the bottom-right corner of every page. A user writes what they want
or what went wrong. The assistant classifies each message. It then does deck
work for the user (create a deck, add or change cards, delete with
confirmation), files a report for developers when something is broken or
unusual, asks one short question when unsure, and politely lets noise pass.

## Scope

- the chat UI, the floating button, the developer «Звернення» page
- classification with Jev, the decision policy, reply templates
- deck actions by Claude with tools, pending confirmations for deletions
- reports, the optional webhook, deletion of a user's chat data
- the labelled eval set and its runner

Not here: the JSON editor's Gemini assistant
([editor-assistant](../editor-assistant/FEATURE.md)), MCP access for outside
agents ([ai-agents](../ai-agents/FEATURE.md)), deck rules themselves
([decks-and-folders](../decks-and-folders/FEATURE.md)).

## Status

Built 2026-12-01: backend, web, eval set, infra wiring. Off until
`MNEME_JEV_API_KEY` is set in `infra/.env`; deck actions need
`MNEME_ANTHROPIC_API_KEY` too. The eval against the real Jev has not been run
yet.

## Read next

[business-context](business-context.md) →
[end-to-end-flow](end-to-end-flow.md) →
[per-app-responsibility](per-app-responsibility.md) →
[backend-structure](backend-structure.md) →
[frontend-structure](frontend-structure.md) →
[data-model](data-model.md) →
[integration-points](integration-points.md) →
[known-gotchas](known-gotchas.md) →
[entry-points.json](entry-points.json)
