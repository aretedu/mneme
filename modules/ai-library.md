---
id: ai-library
type: module
title: ai library (mneme-ai)
summary: Reusable model clients behind small interfaces: Jev classifier, Claude tool agent and JSON generator, Gemini JSON generator, and fakes for tests. No product rules.
tags: [module, ai, library]
related: [adr-0020-assistant-chat-triage, adr-0022-jev-first-gate, assistant-service, kit-library, jev-first-option-bias]
sources: [ai/ai.go, ai/jev/jev.go, ai/claude/claude.go, ai/gemini/gemini.go, ai/aitest/aitest.go, ai/README.md]
status: active
confidence: verified
last_verified: 2026-12-06@77d8046
---
# ai library (mneme-ai)

Responsibility: talk to AI providers behind `ai.Classifier`, `ai.Agent`, `ai.Generator`.
Module `github.com/aretedu/mneme-ai`, repo `ai`, wired through `go.work` like kit.

## Depends on / used by
- Used by assistant: `concierge` (Jev, Claude agent). `claude.Generate` and `gemini` have no user since the editor assistant was removed on 2026-12-07.
- Depends on the Anthropic Go SDK v2 and otelhttp only; never on kit or contracts.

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

## Status
Built 2026-12-01, not yet committed or published; `go mod tidy` in consumers needs the
temporary replace from [go-mod-tidy-ignores-go-work](../gotchas/go-mod-tidy-ignores-go-work.md).
Docker builds copy `ai` like kit (assistant Dockerfile).
