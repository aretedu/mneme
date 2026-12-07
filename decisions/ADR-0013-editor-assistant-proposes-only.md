---
id: adr-0013-editor-assistant-proposes-only
type: adr
title: Gemini editor assistant only proposes
summary: The in-editor assistant sends the document to Gemini and returns a whole new document; the web shows a diff and the person applies it, so the AI lock does not apply to it.
tags: [decision, ai, gemini]
related: [assistant-service, adr-0012-mcp-agents-and-ai-lock, adr-0024-remove-editor-assistant]
sources: [kb/decisions/ADR-0024-remove-editor-assistant.md]
status: superseded
confidence: verified
last_verified: 2026-11-30@cdea5ca
decision: superseded
---
# ADR-0013: Gemini editor assistant only proposes

Date: 2026-11-17 · Decision: accepted · Deciders: project owner

Superseded on 2026-12-07 by [ADR-0024](ADR-0024-remove-editor-assistant.md): the editor assistant was removed.

## Decision
One platform key (`MNEME_EDITOR_GEMINI_API_KEY`, fed from `MNEME_GEMINI_API_KEY` in the infra `.env`),
daily per-user and per-minute instance limits kept in memory, JSON mode with a schema, card text
treated as data. The free tier may train on requests; the UI says so.

## Consequences
Limits are per instance and reset on restart. Prompt injection through card text cannot be ruled out; the diff and plan make effects visible.
