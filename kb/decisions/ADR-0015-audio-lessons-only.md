---
id: adr-0015-audio-lessons-only
type: adr
title: Audio is lessons only
summary: No per-card speech: the speak button, clips, bundles and the voice plugin were removed on 2026-11-29; audio renders lessons and voice previews only. Never reintroduce them.
tags: [decision, audio, product]
related: [audio-service, adr-0016-cpu-tts-piper-sherpa, stale-docs]
sources: [3a798ee, a5ce62d, attic/audio/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@3a798ee
decision: accepted
---
# ADR-0015: Audio is lessons only

Date: 2026-11-29 · Decision: accepted · Deciders: project owner

## Context
Per-card speech was built on 2026-11-16 but was never a product feature for the owner: the system has only audio lessons.

## Decision
Keep characters, `/api/audio/preview` and lesson jobs. Migrations drop clips, bundles and `voice` blocks.
Quality beats speed: a lesson may take 20–60+ s; a cold start of ~10 s is fine.

## Consequences
Test and seed decks must not contain voice blocks. Docs that still mention clips are stale, see [stale-docs](../gotchas/stale-docs.md).
