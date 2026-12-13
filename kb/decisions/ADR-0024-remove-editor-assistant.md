---
id: adr-0024-remove-editor-assistant
type: adr
title: The JSON editor has no AI assistant; deck work with AI goes through the chat
summary: The in-editor assistant (ADR-0013) is removed: the chat already creates and changes decks without JSON, so the editor stays a manual tool.
tags: [decision, ai, assistant, editor]
related: [adr-0013-editor-assistant-proposes-only, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, adr-0023-ai-budget-in-model-cost, assistant-group]
sources: [internal/assistant/assistant.go, internal/assistant/README.md, web/src/components/DocumentEditor.tsx, web/src/components/ImportDialog.tsx]
status: active
confidence: verified
last_verified: 2026-12-07@9da93d9
decision: accepted
---
# ADR-0024: The JSON editor has no AI assistant

Date: 2026-12-07 · Decision: accepted · Deciders: project owner

## Context
The editor assistant (ADR-0013) took a deck as JSON and returned a whole new document for the
person to apply. The assistant chat (ADR-0020) does the same work with deck tools: it creates
decks, adds, changes and deletes cards, behind the Jev gates (ADR-0022) and with confirmed
deletions, and the person never sees JSON. Two AI entry points for one job meant two prompts,
two sets of gates and limits, and a JSON round trip that grows with the deck. The owner called the
editor assistant a poor decision and asked to remove it.

## Decision
- Remove the assistant `editor` module, `POST /api/assistant/editor`,
  `GET /api/assistant/status` and the `MNEME_EDITOR_*` config.
- Remove the web panel from the deck JSON editor and the import dialog, with its line diff.
- Remove the help article about the editor assistant from the chat.
- The daily AI budget (ADR-0023) now serves only the chat; the meter has no generator wrapper.
- The `ai` library keeps `claude.Generate` and `gemini`; no service uses them now.

## Consequences
- AI changes decks only through the chat and MCP agents, both through cards `AgentService` and
  the AI lock.
- The JSON editor and import stay manual; people who want JSON from AI use SKILL.md in their own
  chat, as the import dialog says.
- Gemini is no longer called by mneme.

## Alternatives considered
- Keep the panel and route its requests through the chat: still two places to ask for the same
  thing.

## Revisit when
People ask for help inside the editor that the chat cannot give, such as bulk rewrites of a deck
too large for tool calls.
