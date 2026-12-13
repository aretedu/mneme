---
id: new-service-checklist
type: pattern
title: Adding a new service
summary: Steps to add a Go service: repo, go.work, contracts, kit service, database and migrate jobs, gateway route, drive owner, account deletion hook, docs and kb.
tags: [pattern, services, checklist]
related: [account-deletion-flow, file-storing-service, infra-stack, adr-0004-database-per-service]
sources: [infra/README.md, infra/postgres/init/01-services.sql, infra/postgres/provision.sql, infra/compose.yaml, infra/gateway/Caddyfile, users/internal/app/app.go, go.work]
status: active
confidence: verified
last_verified: 2026-11-30@967e78e
---
# Adding a new service

## When
A new product area gets its own service (as drive, audio, poetry and assistant did).

## How
1. Repo `~/dev/prj/mneme/<name>`, module `github.com/aretedu/mneme-<name>`; add it to `go.work` `use`.
2. Layout per [hexagonal-module-layout](hexagonal-module-layout.md); bootstrap with `kit/service`; no code comments.
3. Contracts: `proto/mneme/<name>/v1` with `UserDataService` if it holds user data; `task generate` in contracts.
4. Database: role and database in `infra/postgres/init/01-services.sql` and `infra/postgres/provision.sql` (old volumes),
   one migrate job per module in `compose.yaml`, `task psql:<name>`.
5. Compose service without published ports; telemetry env like the others; Dockerfile with the parent folder
   as context and a `Dockerfile.dockerignore` listing kit/contracts/drive client files it needs.
6. Gateway: a `@<name>` matcher with `import signed_in` in `infra/gateway/Caddyfile`; CSP changes if the UI needs them.
7. Files: implement `FileOwnerService`, add `<name>=<name>:9090` to drive's `MNEME_OWNERS_GRPC_TARGETS` ([file-storing-service](file-storing-service.md)).
8. users: register the deletion hook before the drive hook in `users/internal/app/app.go`, add the target and timeout config.
9. Web section, `docs/features/<feature>/` (10 files), README tables, a module card here.

## Why
Each step was missed at least once or is easy to forget; the poetry service touched 6 repos in one batch.

## Check
`task up` in infra, sign in, use the feature, delete a test account and confirm its rows are gone in `task psql:<name>`.
