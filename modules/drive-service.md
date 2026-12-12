---
id: drive-service
type: module
title: drive service
summary: Personal file storage: the only S3 client, per-user quota reserved transactionally, library page API, owner services release files before deletion; shared gRPC client in drive/client.
tags: [module, drive, storage, quota]
related: [adr-0007-drive-owns-files-and-quotas, file-storing-service, invariants]
sources: [drive/README.md, drive/client, drive/internal/files/adapter/out/postgres/queries/files.sql, drive/internal/files/usecase]
status: active
confidence: verified
last_verified: 2026-11-30@bebe53b
---
# drive service

Responsibility: bytes of every user file and the quota. Module `files`. Routes and config: `drive/README.md`.
Docs: `docs/features/library`.

## Depends on / used by
- cards (photos) stores files through `drive/client`; audio and poetry did until they were shelved ([ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).
- Calls `FileOwnerService/ReleaseFiles` on the owner listed in `MNEME_OWNERS_GRPC_TARGETS` before a library delete.
- users calls `UserDataService` on account deletion (last of the data services).

## Invariants
- Upload order: quota precheck → stream to S3 with the exact declared size → reserve + insert in one
  transaction (conditional `UPDATE ... used_bytes + size <= COALESCE(quota_bytes, default)`) → delete the object on any failure.
- Content types are an allowlist of images and audio; nothing that can run script (no HTML, SVG, XML).
- Files are served inline with `nosniff` and `CSP: sandbox`.
- Only listed owner services may store files; each file has one owner user and one service.
- `drive/client` depends only on contracts, so importing it does not pull drive internals into a build.

## Status
Open: sweeper for objects left behind (only logged as `object left behind`); Grafana dashboard;
GitHub repo not created; old bucket `mneme-cards` in RustFS to empty.
