---
id: drive-context
type: architecture
title: Drive bounded context
summary: DDD canvas of drive (supporting): the owner's storage with File entities as one quota boundary, reserved in the same transaction; asks owning groups to release files; reads quota from billing.
tags: [architecture, ddd, drive, aggregates]
related: [context-map, glossary, drive-group, file-storing-group, adr-0007-drive-owns-files-and-quotas, invariants]
sources: [internal/drive/files/domain/file.go, internal/drive/files/usecase/ports.go, internal/drive/files/usecase/service.go, internal/drive/files/adapter/out/postgres/queries/files.sql, internal/drive/client]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Drive bounded context

Purpose: keep a person's files within the quota of their plan. Subdomain: files and quotas
(supporting). Code `internal/drive`, schema `drive`. Module wiring: [drive-group](../modules/drive-group.md).
Feature: [library](../features/library.md).

## Aggregates

| aggregate | root and parts | invariants | refers by id to |
|---|---|---|---|
| Storage of an owner | usage row (`files.Usage`) with `files.File` entities | used + size ≤ quota, reserved by a conditional `UPDATE` in the same transaction as the file row (`files.sql`); a file has one owner and one owning group (`service`); name ≤200 runes | owner |

The quota is an invariant over all files of an owner, so the owner's storage, not a single file,
is the consistency boundary.

## Policies

- The quota comes from billing through the `Plans` port; when billing fails drive uses its default
  (`service.go`, "plan quota unavailable, using the default").
- A full library returns `client.ErrQuota`, which owning groups map to HTTP 507.
- Content types come from an allowlist of images and audio, nothing that can run script.
- A smaller plan never deletes files: an over-quota library only blocks new uploads.
- Before drive deletes a file from the library it asks the owning group to release it (`Owners.Release`).

## Events

| event | direction | mechanism |
|---|---|---|
| file release requested | raised | `Owners.Release`, implemented by `internal/mneme/bridges.go::fileOwners` |
| account deleted | handled | `DeleteUserData`, last of the groups, after the groups that reference files |

## Communication

- In: `internal/drive/client` (open host for owning groups), REST for the library page, deletion
  hook, admin port.
- Out: billing limits, RustFS through `kit/objectstore`, owning groups for release.
