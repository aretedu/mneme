---
id: file-storing-service
type: pattern
title: Storing user files through drive
summary: Services store files only via drive/client: map ErrQuota to 507, implement FileOwnerService/ReleaseFiles, register as an owner, never share a file between records.
tags: [pattern, drive, files]
related: [drive-service, adr-0007-drive-owns-files-and-quotas, new-service-checklist]
sources: [drive/client, drive/README.md, cards/internal/cards/adapter/out/drive, poetry/internal/recordings/adapter/out/drive, audio/internal/lessons/adapter/out/drive]
status: active
confidence: verified
last_verified: 2026-11-30@bebe53b
---
# Storing user files through drive

## When
A service needs to keep bytes for a user (photos, lessons, recordings).

## How
- Out adapter `adapter/out/drive` over `github.com/aretedu/mneme-drive/client`; map `ErrNotFound`,
  `ErrQuota` (→ HTTP 507) and `RejectedError` (content type, size) to domain errors.
- Declare the exact size when uploading; check content by magic bytes before upload where the input is
  user-supplied (poetry recordings: webm/ogg only).
- Store only the drive file id (plus size and dimensions if needed) in the service's table.
- Implement `mneme.drive.v1.FileOwnerService/ReleaseFiles`: drop references to the given file ids; must be idempotent.
- Copy files for copies (`CopyFile`) instead of sharing ids between records or users.
- Add the service to drive's `MNEME_OWNERS_GRPC_TARGETS`.

## Why
Drive must be able to delete any file from the library without leaving dangling references, and quota
must reflect every stored byte.

## Check
Delete the file from the library page and confirm the owning record no longer shows it.
