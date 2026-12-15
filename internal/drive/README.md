## drive group

Personal file storage of the mneme platform: the only group that talks to
S3 (RustFS locally). Other groups store files here in process and every
file counts against its owner's quota; users see and clean up everything they
store on the library page. A group of the mneme monolith (`internal/drive`);
the app is built and run from the repo root ([README](../../README.md)).

Groups that store files use `internal/drive/client.Client` (from
`drive.Group.Client(<group>)`): upload, open, copy and delete, with
`ErrNotFound`, `ErrQuota` and `*RejectedError`; each group maps those to its
own domain errors and never sees drive's domain types.

## module `files`

- a file belongs to one owner and one service (`cards` today),
  has a label for the library, a content type from an allowlist of images and
  audio (nothing that can run script: no HTML, SVG, XML) and an exact size
- quota: `quotas.used_bytes` is reserved in the same transaction as the file
  row, with a conditional `UPDATE`, so concurrent uploads never exceed it;
  the limit is the storage of the user's plan from billing `EntitlementService`
  (the default below when billing is unreachable); `quota_bytes` per user
  overrides it (`NULL` = plan)
- upload order: quota precheck, stream to S3 with the exact declared size,
  reserve + insert, delete the object on any failure
- deletion from the library first calls `FileOwnerService/ReleaseFiles` on the
  owning service, so it never keeps a reference to a missing file, then deletes
  the row, releases the space and removes the object
- objects that fail to delete are logged (`object left behind`); a sweeper is a
  known follow-up

## http (via gateway, `X-User-ID`)

| route | what |
| --- | --- |
| `GET /api/drive/usage` | `{"usedBytes","quotaBytes","files"}` |
| `GET /api/drive/files?sort=recent\|size&limit=50&offset=0` | own files |
| `GET /api/drive/files/{id}/content` | own file inline, `nosniff`, `CSP: sandbox` |
| `DELETE /api/drive/files/{id}` | release in the owning group, delete, return freed bytes and usage |

## in-process API

- `Client(owner)` — the file API above; only groups listed in `drive.Deps.Services`
  (today `cards`) may store files.
- Ports filled by `internal/mneme`: `Owners` (asks the owning group to release files
  before a library delete, `bridges.go::fileOwners`) and `Plans` (storage from the
  billing plan, `bridges.go::storagePlans`).
- `DeleteUserData` removes the user's files, objects and audit events.
- For the admin console (`internal/mneme/admindrive.go`): storage (used, files, quota,
  override), stored files, set or clear the quota override, delete a stored file
  (through the usual release).

Audit: user actions are recorded in `drive.audit_events` (shared migrations from
`kit/audit`, applied by `infra/postgres/migrate.sh`) and erased with the account.

## config

Shared settings (`MNEME_DATABASE_URL`, HTTP, log, telemetry, auth headers,
audit) are in the root [README](../../README.md). The group reads:

| env | default |
| --- | --- |
| `MNEME_FILES_DEFAULT_QUOTA_BYTES` | `134217728` (128 MiB), used only when the plan quota cannot be read |
| `MNEME_FILES_MAX_FILE_BYTES` | `26214400` (25 MiB) |
| `MNEME_FILES_MAX_PAGE_SIZE` | `100` |
| `MNEME_STORAGE_ENDPOINT` / `_BUCKET` | required; any S3-compatible store through `kit/objectstore`; endpoint is `host:port` |
| `MNEME_STORAGE_ACCESS_KEY` / `_SECRET_KEY` | both or neither; without them the default AWS credentials are used (the ECS task role in production) |
| `MNEME_STORAGE_REGION` / `_USE_TLS` / `_VIRTUAL_HOSTED` | `us-east-1` / `false` / `false` (path-style; `true` for AWS S3) |
