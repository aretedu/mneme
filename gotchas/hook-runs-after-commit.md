---
id: hook-runs-after-commit
type: gotcha
title: Delete hooks run after the owner's change
summary: Module hooks run after the owning delete or update is committed; a hook failure returns an error although the first change is saved; hooks must be idempotent and safe to retry.
tags: [gotcha, modules, consistency]
related: [ports-and-hooks, adr-0005-modules-never-import-each-other, account-deletion-flow]
sources: [cards/internal/app/app.go, poetry/internal/app/app.go, docs/features/poetry/known-gotchas.md]
status: active
confidence: verified
last_verified: 2026-11-30@bb30b16
---
**Symptom:** a delete or poem update answers 500 but the deck or poem is already changed; leftover rows in another module.

**Cause:** modules have separate databases or transactions; hooks are called after the owner commits.

**Fix:** keep hooks idempotent so a retry finishes the job; for account deletion the user retries.

**Detect earlier:** tests that fail a hook and retry; a future event-based cleanup would remove the window.
