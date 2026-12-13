---
id: adr-0029-ai-clients-in-kit
type: adr
title: AI model clients live in kit/ai
summary: The Jev, Claude and Gemini clients and their fakes moved from the separate ai repo into kit/ai; a one-consumer library repo cost more than it gave, and kit is reusable outside mneme anyway.
tags: [decision, ai, kit, polyrepo]
related: [adr-0020-assistant-chat-triage, adr-0001-polyrepo-with-go-work, ai-library, kit-library]
sources: [kit/ai/ai.go, kit/go.mod, assistant/go.mod, assistant/Dockerfile, go.work]
status: active
confidence: verified
last_verified: 2026-12-13@0000000
decision: accepted
---
# ADR-0029: AI model clients live in kit/ai

Date: 2026-12-13 · Decision: accepted · Deciders: project owner

## Context
ADR-0020 put the model clients in their own repo `ai` (`mneme-ai`) for reuse by future AI tools.
Only assistant imports it; the repo added a module, a go.work replace, Dockerfile and dockerignore
lines and its own lint and Taskfile. Waiting for a second business to justify it is not a plan,
and kit can be reused by another platform despite its name.

## Decision
- Packages move unchanged to `github.com/aretedu/mneme-kit/ai` (`ai`, `jev`, `claude`, `gemini`, `aitest`).
- kit requires the Anthropic SDK; services that do not import `kit/ai` do not link it.
- The `ai` repo is retired; this replaces the placement part of ADR-0020, the rest of it stands.

## Consequences
- One module fewer in go.work and Docker builds; ai changes are versioned with kit.
- kit's go.sum grows by the SDK's dependencies.
- `kit/ai` still knows no product rules, like the rest of kit.

## Alternatives considered
- `assistant/internal/ai`: simplest for one consumer, but blocks reuse by another service or platform.
- Keep the repo: overhead with a single consumer.

## Revisit when
kit's dependency graph becomes a burden for a consumer that does not need AI.
