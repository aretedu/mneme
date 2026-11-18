# Known gotchas

- A plugin node must carry `version`; documents with an unknown plugin or
  version are rejected, not dropped.
- `title`/`content` are derived; writing only them creates one paragraph per
  line. Do not rely on them to round-trip rich content.
- KaTeX rejects `\href`, `\url`, macros and includes on the server; the client
  renders with `trust: false` as a second line of defence.
- The editor lists installed plugins only, so a copied deck may contain a
  plugin the user cannot insert again until they install it.
- Photos are stored as new drive files per card; copying a deck duplicates the
  bytes and the quota usage.
