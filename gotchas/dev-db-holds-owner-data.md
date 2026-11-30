---
id: dev-db-holds-owner-data
type: gotcha
title: Dev database holds the owner's real data
summary: The local stack's volumes contain the owner's own decks (for example deck фис) and test decks in their account; never wipe volumes or delete their rows in cleanups.
tags: [gotcha, data, safety]
related: [infra-stack, browser-testing-without-google]
sources: [infra/README.md, infra/Taskfile.yaml]
status: active
confidence: inferred
last_verified: 2026-11-30@967e78e
---
**Symptom:** a cleanup or `task down:volumes` destroys data the owner uses daily.

**Cause:** the local stack is also the owner's working environment.

**Fix:** never run `task down:volumes` or delete rows you did not create; test with a separate test user and remove it via `DELETE /api/users/me`.

**Detect earlier:** ask before any destructive command against the local stack.
