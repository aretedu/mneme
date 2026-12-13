---
id: adr-0008-s3-via-aws-sdk
type: adr
title: S3 through aws-sdk-go-v2, not minio-go
summary: Object storage uses the vendor-neutral official AWS SDK v2 against RustFS; no MinIO client anywhere.
tags: [decision, storage, dependencies]
related: [adr-0007-drive-owns-files-and-quotas, kit-library]
sources: [kit/objectstore, kit/README.md]
status: active
confidence: verified
last_verified: 2026-11-30@10cf909
decision: accepted
---
# ADR-0008: S3 through aws-sdk-go-v2, not minio-go

Date: 2026-11-18 · Decision: accepted · Deciders: project owner

## Context
The stack runs RustFS; the owner found a MinIO client out of place there and wants vendor-neutral dependencies.

## Decision
`kit/objectstore` wraps aws-sdk-go-v2: path-style addressing, unsigned streamed uploads of a known
size, checksums only when the store requires them, `ErrNotFound`. Tested against RustFS with `MNEME_KIT_TEST_S3_*`.

## Consequences
Uploads must know their exact size. Outside the local network TLS must be switched on (`MNEME_STORAGE_USE_TLS`).
