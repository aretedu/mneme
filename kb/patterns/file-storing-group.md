---
id: file-storing-group
type: pattern
title: Storing user files through drive
summary: Groups store files only via internal/drive/client: map ErrQuota to 507, release files on drive's request through internal/mneme, register as an owner, never share a file between records.
tags: [pattern, drive, files]
related: [drive-group, adr-0007-drive-owns-files-and-quotas, new-group-checklist]
sources: [internal/drive/client/client.go, internal/drive/README.md, internal/cards/cards/adapter/out/drive, internal/mneme/bridges.go::fileOwners, internal/mneme/mneme.go]
status: active
confidence: verified
last_verified: 2026-12-13@fb32ebb
---
# Storing user files through drive

## When
A group needs to keep bytes for a user (photos today; lessons and recordings in the shelved services).

## How
- Out adapter `adapter/out/drive` over `internal/drive/client.Client` (built with
  `drive.Group.Client(<group>)`); map `ErrNotFound`, `ErrQuota` (→ HTTP 507) and `*RejectedError`
  (content type, size) to domain errors.
- Declare the exact size when uploading; check content by magic bytes before upload where the input is user-supplied.
- Store only the drive file id (plus size and dimensions if needed) in the group's table.
- Offer a release method that drops references to given file ids (idempotent, like
  `cards.Group.ReleaseFiles`) and route it in `internal/mneme/bridges.go::fileOwners`.
- Add the group name to `drive.Deps.Services` in `internal/mneme/mneme.go`.
- Copy files for copies (`Client.Copy`) instead of sharing ids between records or users.

## Why
Drive must be able to delete any file from the library without leaving dangling references, and quota
must reflect every stored byte.

## Check
Delete the file from the library page and confirm the owning record no longer shows it.
