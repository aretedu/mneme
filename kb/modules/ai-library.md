---
id: ai-library
type: module
title: ai library (kit/ai)
summary: Reusable model clients behind small interfaces: Jev classifier, Claude tool agent and JSON generator, Gemini JSON generator, and fakes for tests. No product rules.
tags: [module, ai, library]
related: [adr-0029-ai-clients-in-kit, adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, assistant-service, kit-library, jev-first-option-bias]
sources: [kit/ai/ai.go, kit/ai/jev/jev.go, kit/ai/claude/claude.go, kit/ai/gemini/gemini.go, kit/ai/aitest/aitest.go, kit/README.md]
status: active
confidence: verified
last_verified: 2026-12-13@0000000
---
# ai library (kit/ai)

Responsibility: talk to AI providers behind `ai.Classifier`, `ai.Agent`, `ai.Generator`.
Packages `github.com/aretedu/mneme-kit/ai/...` in repo `kit` since 2026-12-13 ([ADR-0029](../decisions/ADR-0029-ai-clients-in-kit.md)); the former repo `ai` is retired.

## Depends on / used by
- Used by assistant: `concierge` (Jev, Claude agent). `claude.Generate` and `gemini` have no user since the editor assistant was removed on 2026-12-07.
- Depends on the Anthropic Go SDK v2 and otelhttp only; never on other kit packages or contracts.

## Invariants
- Provider errors map to `ErrBusy` (429, 529, 503, timeouts), `ErrRefused`, `ErrUnusable`,
  `ErrRequest`; callers never inspect provider status codes. Tests per client package.
- Claude tool schemas get `additionalProperties: false`; the loop stops on refusal, max tokens or
  the step limit and reports which (`ai.StopReason`).
- `aitest` fakes are the only way services test model behaviour; no test needs a key.
- Jev questions: choice, yes/no and score (2–10 levels); a busy Jev is retried once (`jev.Config.Attempts`).

## Decisions (cheap to reverse)
- Manual tool loop instead of the SDK runner — control over step limits and stop reasons — 2026-12-01.
- Gemini moved here from `assistant/internal/editor/gemini` — 2026-12-01.
- Moved from repo `ai` into `kit/ai` — 2026-12-13.

## Status
Built 2026-12-01, moved into kit 2026-12-13; published with kit. Docker builds get it with kit.
