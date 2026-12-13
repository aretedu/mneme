---
id: pending-platform-work
type: gotcha
title: Nothing is published or deployed yet
summary: Repos are not pushed, kit and contracts are not tagged, CI callers are missing, no production; the owner marked publishing and prod prep as very important but deferred them.
tags: [gotcha, platform, ci, production]
related: [system-overview, infra-stack, stress-dictionary-license]
sources: [infra/README.md, infra/.github/workflows, infra/github/rulesets]
status: active
confidence: inferred
last_verified: 2026-11-30@967e78e
---
**Symptom:** a plan assumes GitHub repos, tags, CI runs or a deployed environment.

**Cause:** deferred by the owner on 2026-11-11 to focus on product features; still true on 2026-11-30.

**Fix (when asked):** create `aretedu/mneme-*` repos, tag `ci-v1` and kit/contracts `v0.1.0`, set `GOPRIVATE`,
drop parent-context builds, write `ci.yml` callers. Production prep: deploy target, secrets, Postgres
backups, HTTPS, gRPC service auth, prod Google redirect URI and consent screen, stress dictionary license.

**Detect earlier:** raise it when a product batch is finished or the owner asks what is next.
