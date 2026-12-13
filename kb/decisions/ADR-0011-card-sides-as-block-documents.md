---
id: adr-0011-card-sides-as-block-documents
type: adr
title: Card sides are block documents with plugins
summary: Each card side is a document of paragraphs and plugin nodes validated server-side against plugin manifests; rendering is a pure client function of params.
tags: [decision, cards, plugins, content]
related: [cards-content-and-plugins, cards-transfer]
sources: [internal/cards/content/content.go, internal/cards/plugins, web/src/components/DocView.tsx]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
decision: accepted
---
# ADR-0011: Card sides are block documents with plugins

Date: 2026-11-16 · Decision: accepted · Deciders: project owner

## Context
Cards needed math, code and cloze; the owner wants user-written plugins in the future.

## Decision
Node `{"type":"plugin","plugin","version","params"}`; manifests declare placement (inline, block)
and a parameter schema; unknown params and unknown plugins are rejected. Built-ins: `math`, `code`,
`cloze` (`voice` removed 2026-11-29). `title`/`content` stay as plain-text projections. Renderers
produce safe UI primitives only (no DOM, no network) so a future plugin language can target them.
Plugins are installed per user; the editor offers installed ones, validation accepts all.

## Revisit when
User-written plugins are built: the manifest and renderer contract becomes public API.
