# Known gotchas

- Objects that fail to delete from S3 are logged (`object left behind`); there
  is no sweeper yet.
- Only services listed in `MNEME_OWNERS_GRPC_TARGETS` may store files; a new
  file-storing service must be added there and implement `FileOwnerService`.
- Uploads must declare the exact size; streaming of unknown length is not
  supported.
- The S3 client uses unsigned payloads and checksums only when required, which
  RustFS and other S3-compatible stores accept over plain HTTP; switch on TLS
  (`MNEME_STORAGE_USE_TLS`) outside the local network.
- `drive/client` lives in the drive module, so services that store files build images
  with `drive/go.mod` and `drive/client` in their Docker context.
