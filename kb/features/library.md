---
id: library
type: feature
title: Library (files and quotas)
summary: Every stored file (card photos today) lives in one personal library with a plan quota reserved transactionally; the library page lists, previews and deletes files after the owning group releases them.
tags: [feature, drive, files, quota]
related: [drive-context, drive-group, adr-0007-drive-owns-files-and-quotas, adr-0008-s3-via-aws-sdk, file-storing-group, billing, cards-and-plugins, registry]
sources: [internal/drive/files/module.go, internal/drive/files/usecase/service.go, internal/drive/files/adapter/out/objectstore/objectstore.go, internal/drive/client/client.go, internal/mneme/bridges.go::fileOwners, kit/objectstore/objectstore.go, web/src/components/LibraryPage.tsx, web/src/components/LibraryView.tsx, web/src/lib/library.ts::formatBytes]
status: active
confidence: verified
last_verified: 2026-12-13@73a19a0
---
# Library (files and quotas)

Every file a user stores (card photos today) lives in one personal library («бібліотека») with a
quota. The library page shows usage, lists files with their source, previews them and deletes them.
Drive is the only part of mneme that talks to object storage. What creates files is in
[cards-and-plugins](cards-and-plugins.md). Status: shipped; S3 through `kit/objectstore` on the AWS
SDK since 2026-11-18, RustFS locally.

## Rules

- One quota for everything: the plan's storage ([billing](billing.md)): 128 MiB Free, 2 GiB Plus,
  10 GiB Pro; `quotas.quota_bytes` overrides it per user, NULL means the plan.
- A file never exceeds the quota, even with concurrent uploads: space is reserved in the same
  transaction as the file row by a conditional `UPDATE`.
- Content types come from an allowlist of images and audio; nothing that can run script (no HTML,
  SVG, XML). Files are served with `nosniff` and a sandbox CSP.
- Deleting a file first tells the owning group to drop its reference, so a card never points to a
  missing photo.
- Storage is vendor-neutral S3: RustFS locally, any S3-compatible service in production.
- Downgrades never delete files: an over-quota library only blocks new uploads.

## Flows

Store a file (from cards):
1. cards calls `internal/drive/client` `Store(owner, name, contentType, data)` in process.
2. drive checks the owning group against `drive.Deps.Services`, the content type and size, and
   prechecks the quota.
3. The bytes go to S3 with the exact declared size (`kit/objectstore.Put`, unsigned payload, path-style).
4. One transaction reserves `quotas.used_bytes` and inserts `files`; any failure deletes the object.
5. The file id goes back to cards, which keeps it on its own row.

Browse and delete:
1. `/library` → `GET /api/drive/usage` and `GET /api/drive/files?sort=`; preview through
   `GET /api/drive/files/{id}/content`.
2. `DELETE /api/drive/files/{id}` → drive asks the owning group to release the file
   (`bridges.go::fileOwners`; cards removes the photo from the card) → deletes the row, frees the
   space → deletes the object; returns freed bytes and the new usage.

## Entry points

- `internal/drive/files/usecase/service.go`: upload, download, copy, delete, quota.
- `internal/drive/client/client.go`: the in-process file API for owning groups.
- `internal/drive/files/adapter/out/objectstore/objectstore.go` over `kit/objectstore/objectstore.go`.
- Web: `LibraryPage.tsx` (sections files and plugins), `LibraryView.tsx` (usage bar, list, preview,
  delete), `lib/library.ts`.

## Integration

| with | how |
|---|---|
| cards | photos through `internal/drive/client`; `cards.Group.ReleaseFiles` through `fileOwners` clears `card_images` |
| registry | file copy when a deck is copied |
| billing | quota from entitlements through `bridges.go::storagePlans` |
| auth | `drive.Group.DeleteUserData` deletes all files of a deleted user, after the owning groups |
| deck-document | imported links and library ids become new files |

## Gotchas

- Objects that fail to delete from S3 are logged (`object left behind`); there is no sweeper yet.
- Only groups in `drive.Deps.Services` may store files; a new owning group goes there and into
  `fileOwners` ([file-storing-group](../patterns/file-storing-group.md)).
- Uploads must declare the exact size; streams of unknown length are not supported.
- The S3 client sends unsigned payloads; switch on TLS (`MNEME_STORAGE_USE_TLS`) outside the local network.
- When billing fails, drive uses `MNEME_FILES_DEFAULT_QUOTA_BYTES` (logged "plan quota unavailable").
