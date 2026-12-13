---
id: adr-0007-drive-owns-files-and-quotas
type: adr
title: Drive owns all files and quotas
summary: drive is the only S3 client; services store files over gRPC, every file counts against the owner's quota (128 MiB free plan), and users can delete any file from the library.
tags: [decision, drive, storage, quota]
related: [drive-group, file-storing-group, adr-0008-s3-via-aws-sdk]
sources: [internal/drive/README.md, internal/drive/client, internal/drive/client/client.go]
status: active
confidence: verified
last_verified: 2026-11-30@bebe53b
decision: accepted
---
# ADR-0007: Drive owns all files and quotas

Date: 2026-11-16 · Decision: accepted · Deciders: project owner

## Context
Cards stored photos in its own bucket; audio and poetry were going to store files too. The owner
wanted one storage limit per user and a way to clean up when it fills.

## Decision
`mneme.drive.v1.FileService` (chunked upload/download, copy, delete) and a quota table with a
conditional reservation. Before a library delete, drive calls the owning service's
`FileOwnerService/ReleaseFiles`. Only services listed in `MNEME_OWNERS_GRPC_TARGETS` may store files.
The shared client lives in `drive/client` and depends only on contracts.

## Consequences
- Copying a deck copies photo bytes and charges the copier's quota.
- Objects that fail to delete are only logged; a sweeper is a follow-up.

## Revisit when
Shared (deduplicated) storage or paid plans with different quotas are needed.
