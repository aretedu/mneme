# End-to-end flow

## Store a file (from cards or audio)

1. The service calls `drive/client` `Store(owner, name, contentType, data)`:
   gRPC `UploadFile` stream, header then 256 KiB chunks.
2. drive checks the service against `MNEME_OWNERS_GRPC_TARGETS`, the content
   type and size, prechecks the quota.
3. The bytes are streamed to S3 with the exact declared size
   (`kit/objectstore.Put`, unsigned payload, path-style).
4. In one transaction: reserve `quotas.used_bytes` with a conditional update,
   insert `files`. Any failure deletes the object again.
5. The file id goes back to the service, which stores it on its own row.

## Browse and delete in the library

1. `/library` → `GET /api/drive/usage` and `GET /api/drive/files?sort=`.
2. Preview: `GET /api/drive/files/{id}/content` (images inline, audio player).
3. Delete: `DELETE /api/drive/files/{id}` → drive calls the owner's
   `FileOwnerService/ReleaseFiles` (cards removes the photo from the card,
   audio forgets the clip or job file) → deletes the row, releases space →
   deletes the object; returns the freed bytes and new usage.
