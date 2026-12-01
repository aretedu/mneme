# Library

Every file a user stores in mneme (card photos, audio lessons)
lives in one personal library with a quota. The library page shows how much
space is used, lists files with their source, plays or previews them and lets
the user delete them. The drive service is the only part of mneme that talks
to object storage.

## Scope

- quotas (from the plan in billing, 128 MiB free), usage, file list, preview, deletion
- the gRPC file API other services use (upload, download, copy, delete)
- releasing references in the owning service before a file is deleted
- the library page sections: files, characters, plugins

Not here: what creates the files ([cards-and-plugins](../cards-and-plugins/FEATURE.md),
[audio](../audio/FEATURE.md)).

## Status

Shipped. S3 access moved to `kit/objectstore` on the AWS SDK on 2026-11-18;
RustFS runs locally.

## Read next

[business-context](business-context.md) →
[end-to-end-flow](end-to-end-flow.md) →
[per-app-responsibility](per-app-responsibility.md) →
[backend-structure](backend-structure.md) →
[frontend-structure](frontend-structure.md) →
[data-model](data-model.md) →
[integration-points](integration-points.md) →
[known-gotchas](known-gotchas.md) →
[entry-points.json](entry-points.json)
