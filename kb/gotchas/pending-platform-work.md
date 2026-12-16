---
id: pending-platform-work
type: gotcha
title: Nothing is published or deployed yet
summary: The repo is not pushed, old GitHub repos must be deleted before the first push, CI never ran, no production; publishing and prod prep are very important but deferred by the owner.
tags: [gotcha, platform, ci, production]
related: [system-overview, infra-stack, adr-0033-aws-ecs-on-ec2-with-rds, adr-0030-monorepo-with-preserved-history, stress-dictionary-license]
sources: [infra/README.md, .github/workflows/ci.yaml, infra/github/rulesets, infra/github/repos.json]
status: active
confidence: inferred
last_verified: 2026-12-13@fb32ebb
---
**Symptom:** a plan assumes a pushed repo, CI runs or a deployed environment.

**Cause:** deferred by the owner on 2026-11-11 to focus on product features; still true on 2026-12-13.

**Fix (when asked):** first delete the old GitHub repos `aretedu/mneme` (it was cards),
`mneme-users`, `mneme-drive`, `mneme-kit`, `mneme-contracts`, `mneme-web`, `mneme-infra` and any
other `mneme-*` ([ADR-0030](../decisions/ADR-0030-monorepo-with-preserved-history.md)); then create
`aretedu/mneme`, push `main`, run `task infra:github:rulesets`. Production prep: deploy target, secrets, Postgres backups,
HTTPS, prod Google redirect URI and consent screen, stress dictionary license.
Since 2026-12-15 the AWS stack exists in `infra/aws` ([ADR-0033](../decisions/ADR-0033-aws-ecs-on-ec2-with-rds.md)) but was never applied.
The lint config is one root `.golangci.yaml` since 2026-12-13; the per-repo copies are gone.

**Detect earlier:** raise it when a product batch is finished or the owner asks what is next.
