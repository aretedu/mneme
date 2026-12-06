# Editor assistant

A chat next to the deck JSON editor and the import dialog. The user asks in
plain words ("add 10 cards about…", "fix the answers", "translate the
questions") and Claude Haiku answers with a reply and, when changes were asked, a
complete new document. mneme shows the difference; the user applies it to the
editor or rejects it. Nothing reaches the deck without the normal plan and
apply.

## Scope

- the `AssistantPanel` chat, the proposal diff, apply and reject
- the assistant service endpoint, the Jev gate, the model client, limits

Not here: the editor itself ([deck-document](../deck-document/FEATURE.md)),
MCP agents ([ai-agents](../ai-agents/FEATURE.md)).

## Status

Shipped 2026-11-17 on Gemini. Moved to Claude Haiku behind a Jev gate on
2026-12-06 (ADR-0022), Gemini stays as a fallback. Off until the Jev key and
`MNEME_ANTHROPIC_API_KEY` (or `MNEME_GEMINI_API_KEY`) are set in
`infra/.env`.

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
