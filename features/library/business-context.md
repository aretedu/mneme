# Business context

- One quota for everything keeps costs predictable and gives users one place
  to clean up. The quota is the storage of the user's plan
  ([billing](../billing/FEATURE.md)): 128 MiB free, 2 GiB Plus, 10 GiB Pro;
  `quotas.quota_bytes` can override it per user.
- A file never exceeds the quota, even with concurrent uploads: space is
  reserved in the same transaction as the file row.
- Only content types that cannot run script are accepted (images, audio): no
  HTML, SVG or XML. Files are served with `nosniff` and a sandbox CSP.
- Deleting a file in the library first tells the owning service (cards or
  audio) to drop its reference, so a card never points to a missing photo.
- Storage is vendor-neutral S3: RustFS locally, any S3-compatible service in
  production.
