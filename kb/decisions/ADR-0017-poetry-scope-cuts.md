---
id: adr-0017-poetry-scope-cuts
type: adr
title: Poetry scope cuts
summary: Poetry has no public registry, no microphone check and no intonation sheets; learning trusts self-grading; drawings anchor to lines, not words.
tags: [decision, poetry, product]
related: [poetry-service, stress-dictionary-license]
sources: [attic/poetry/README.md, attic/poetry/internal/verse]
status: active
confidence: verified
last_verified: 2026-11-30@6ed5349
decision: accepted
---
# ADR-0017: Poetry scope cuts

Date: 2026-11-19 · Decision: accepted · Deciders: project owner

## Context
The owner wanted a second learning product next to cards (2026-11-19).

## Decision
- No registry: it would turn into publishing pirated poems.
- No microphone mode: server STT is too heavy, paid STT too expensive.
- Intonation sheets and Gemini-drafted intonation deferred; when built, engine-agnostic markup.
- Associations anchor to a line or line range ("nobody learns a word inside a sentence").
- Chosen by the implementer, open to revision: drawings stored as vector JSON rendered as SVG (no PNG),
  stages read → fade1 → fade2 → letters → images → recall → chain → learned (SM-2), progress keyed by stanza hash.

## Consequences
The section is hidden in the UI since 2026-11-29 («незабаром»); the code is kept.
