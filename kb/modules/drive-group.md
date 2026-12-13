---
id: drive-group
type: module
title: drive group
summary: Personal file storage: the only S3 client, per-user quota reserved transactionally, library page API, owning groups release files before deletion; in-process file API in internal/drive/client.
tags: [module, drive, storage, quota]
related: [adr-0007-drive-owns-files-and-quotas, file-storing-group, invariants]
sources: [internal/drive/README.md, internal/drive/client, internal/drive/files/adapter/out/postgres/queries/files.sql, internal/drive/files/usecase]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# drive group

Responsibility: bytes of every user file and the quota. Module `files`. Routes and config: `internal/drive/README.md`.
Feature: [library](../features/library.md).

## Depends on / used by
- cards (photos) stores files through `internal/drive/client`; audio and poetry did until they were shelved ([ADR-0026](../decisions/ADR-0026-shelve-poetry-and-clean-audio-traces.md)).
- Asks the owning group to release files (`usecase.Owners`, `internal/mneme/bridges.go::fileOwners`) before a library delete.
- Plan quota from billing (`usecase.Plans`, `storagePlans`); falls back to `MNEME_FILES_DEFAULT_QUOTA_BYTES` on error.
- The account deletion chain calls `DeleteUserData` last of the data groups.

## Invariants
- Upload order: quota precheck → stream to S3 with the exact declared size → reserve + insert in one
  transaction (conditional `UPDATE ... used_bytes + size <= COALESCE(quota_bytes, default)`) → delete the object on any failure.
- Content types are an allowlist of images and audio; nothing that can run script (no HTML, SVG, XML).
- Files are served inline with `nosniff` and `CSP: sandbox`.
- Only owning groups passed in `drive.Deps.Services` may store files (today `cards`); each file has one owner user and one group.
- `internal/drive/client` maps drive errors to `ErrNotFound`, `ErrQuota`, `*RejectedError`; owners never see drive's domain.

## Status
Open: sweeper for objects left behind (only logged as `object left behind`); Grafana dashboard;
old bucket `mneme-cards` in RustFS to empty.
