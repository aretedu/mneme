## mneme-drive

Personal file storage of the mneme platform: the only service that talks to
S3 (RustFS locally). Other services store files here over gRPC and every
file counts against its owner's quota; users see and clean up everything they
store on the library page. Shared Go code comes from [mneme-kit](../kit), gRPC
contracts from [mneme-contracts](../contracts); the stack runs from
[mneme-infra](../infra).


Services that store files import `github.com/aretedu/mneme-drive/client`: one
gRPC client for upload (chunked stream), download, copy and delete, with
`ErrNotFound`, `ErrQuota` and `RejectedError`; each service maps those to its
own domain errors. The package depends only on the contracts, so importing it
does not pull the rest of drive into a build.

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
| `DELETE /api/drive/files/{id}` | release in the owning service, delete, return freed bytes and usage |

## grpc

`mneme.drive.v1.FileService` (`UploadFile` client stream, `DownloadFile`
server stream, 256 KiB chunks, `CopyFile`, `DeleteFiles`) and
`mneme.drive.v1.UserDataService` on `MNEME_GRPC_ADDR` (`:9090`). Quota errors
are `RESOURCE_EXHAUSTED`. Each owning service implements
`mneme.drive.v1.FileOwnerService`.

`mneme.drive.v1.AdminService` for the admin service: `GetStorage` (used, files, quota, override),
`ListStoredFiles`, `SetQuotaOverride` (or `clear`), `DeleteStoredFile` (through the usual release).

Audit: user actions are recorded in `audit_events` of this service's database (shared migrations from `mneme-kit/audit`, applied by the infra `<service>-audit-migrate` job), served by `mneme.audit.v1.AuditService/ListEvents` and erased by `DeleteUserData`.

## config

| env | default |
| --- | --- |
| `MNEME_HTTP_ADDR` / `MNEME_GRPC_ADDR` | `:8080` / `:9090` |
| `MNEME_FILES_DATABASE_URL` | required |
| `MNEME_FILES_DEFAULT_QUOTA_BYTES` | `134217728` (128 MiB), used only when billing is unreachable |
| `MNEME_BILLING_GRPC_TARGET` / `MNEME_BILLING_TIMEOUT` | required / `10s` |
| `MNEME_FILES_MAX_FILE_BYTES` | `26214400` (25 MiB) |
| `MNEME_FILES_MAX_PAGE_SIZE` | `100` |
| `MNEME_OWNERS_GRPC_TARGETS` | required, `service=host:port,...`, e.g. `cards=cards:9090`; only these services may store files |
| `MNEME_OWNERS_TIMEOUT` | `5s` |
| `MNEME_STORAGE_ENDPOINT` / `_ACCESS_KEY` / `_SECRET_KEY` / `_BUCKET` / `_REGION` / `_USE_TLS` | any S3-compatible store through `mneme-kit/objectstore`; endpoint is `host:port` |
| `MNEME_AUTH_USER_ID_HEADER` | `X-User-ID` |
| `MNEME_AUDIT_DATABASE_URL` | required; this service's own database |
| `MNEME_AUDIT_RETENTION` / `_PURGE_EVERY` | `8760h` / `24h` |
| `MNEME_LOG_*`, `MNEME_HTTP_*`, `MNEME_TELEMETRY_*` | as in mneme-cards (service name `mneme-drive`) |

## development

```
task test / task test:race / task lint
task test:integration   # postgres
task generate           # sqlc + mockery
task run
```
