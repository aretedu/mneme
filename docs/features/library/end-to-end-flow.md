# End-to-end flow

## Store a file (from cards)

1. cards calls `internal/drive/client` `Store(owner, name, contentType, data)`,
   which calls the drive files service in process.
2. drive checks the owning group against `drive.Deps.Services`, the content
   type and size, prechecks the quota.
3. The bytes are streamed to S3 with the exact declared size
   (`kit/objectstore.Put`, unsigned payload, path-style).
4. In one transaction: reserve `quotas.used_bytes` with a conditional update,
   insert `files`. Any failure deletes the object again.
5. The file id goes back to cards, which stores it on its own row.

## Browse and delete in the library

1. `/library` → `GET /api/drive/usage` and `GET /api/drive/files?sort=`.
2. Preview: `GET /api/drive/files/{id}/content` (images inline, audio player).
3. Delete: `DELETE /api/drive/files/{id}` → drive calls the owner's
   `ReleaseFiles` of the owning group through `fileOwners` (cards removes the photo from the card)
   → deletes the row, releases space →
   deletes the object; returns the freed bytes and new usage.
