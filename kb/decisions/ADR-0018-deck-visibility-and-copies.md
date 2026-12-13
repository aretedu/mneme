---
id: adr-0018-deck-visibility-and-copies
type: adr
title: Deck visibility and copies with credit
summary: Decks are private, shared by revocable link, or public in the registry; others get independent copies that credit the original author; the registry stays a cards module.
tags: [decision, cards, registry]
related: [cards-registry, adr-0007-drive-owns-files-and-quotas]
sources: [internal/cards/registry, internal/cards/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
decision: accepted
---
# ADR-0018: Deck visibility and copies with credit

Date: 2026-11-11 · Decision: accepted · Deciders: project owner

## Decision
- Copy ("fork") now, subscriptions later (the owner wants both eventually).
- `origin` keeps the source deck and first author through copies of copies; the source counts copies.
- The registry is a cards module until other content types need it; plugins and characters are
  already listed there (characters are served by audio).

## Consequences
Copies duplicate photos (quota) and do not copy review progress. Changes to a public deck do not reach existing copies.
