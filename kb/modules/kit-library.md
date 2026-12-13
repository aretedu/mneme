---
id: kit-library
type: module
title: kit
summary: Shared Go infrastructure: bootstrap (service.Run), http, auth headers, logging, postgres, telemetry, images, safe fetch, S3, audit, pgtest, AI model clients. No product logic.
tags: [module, kit, go, infrastructure]
related: [adr-0029-ai-clients-in-kit, ai-library, adr-0028-audit-events-in-kit, system-overview, adr-0008-s3-via-aws-sdk, adr-0009-victoria-stack-otlp-direct, hostile-input, hexagonal-module-layout]
sources: [kit/README.md, kit/service/run.go, kit/service/config.go, kit/fetch/fetch.go, kit/pgtest/pgtest.go]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# kit

Responsibility: everything the app needs that is not product logic. Entry point: `kit/service`
(`Load` config with defaults, `Run` with HTTP + workers, `Runtime.Postgres`, `Runtime.OnClose`
closing in reverse order). Package table: `kit/README.md`. Package path `github.com/aretedu/mneme/kit/...`.

## Depends on / used by
- Used by `cmd/mneme`, `internal/mneme` and every group. The shelved `attic/audio` and `attic/poetry`
  still import the old `mneme-kit` paths and do not build.
- Part of the one module since 2026-12-13 ([ADR-0030](../decisions/ADR-0030-monorepo-with-preserved-history.md)); `kit/grpcx` and `audit/auditgrpc` were deleted.

## Invariants
- Infra only: no package may know about decks, cards or users' data. Product code belongs in `internal/`.
- `auth` trusts the gateway header (`MNEME_AUTH_USER_ID_HEADER`, default `X-User-ID`); only safe behind the gateway.
- `fetch` refuses non-https, non-443, credentials in URLs, `localhost`/`*.internal`, and checks every
  resolved address at dial time (`fetch.go::denied`), re-checking redirects (max 3). Tests: `kit/fetch/fetch_test.go`.
- `images` re-encodes every image (EXIF orientation applied, metadata dropped, size and pixel limits).
- `logging` never duplicates record keys with context attributes (fix 16d5e25).
- `pgtest` gives each test a throwaway schema with the package's migrations; skipped when the test DB variable is unset.
- `audit` records user events best-effort in each group schema (shared migrations, actor from the
  context: user id, `WithActor`, `AsAdmin`), lists them and purges after `MNEME_AUDIT_RETENTION`
  ([ADR-0028](../decisions/ADR-0028-audit-events-in-kit.md), `kit/audit/audit_test.go`).
- `auth` also exposes the gateway role header (`X-User-Role`): `IsAdmin`, `RequireAdmin`.
- `ai` holds the model clients ([ai-library](ai-library.md), [ADR-0029](../decisions/ADR-0029-ai-clients-in-kit.md)); only assistant imports it today.
- `objectstore` is still in kit (since 10cf909) and used only by drive.

## Decisions (cheap to reverse)
- Name "kit" chosen by the implementer on 2026-11-11 when the owner asked for a name.
- `kit/service` was extracted on 2026-11-18 to remove bootstrap duplication; mocks stay mockery.

## Status
Not versioned separately; ships with the app.
