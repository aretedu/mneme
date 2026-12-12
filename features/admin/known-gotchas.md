# Known gotchas

- Upstream protos pass through as protojson: int64 fields are strings; the web converts with `num()`.
- Audit writes are best-effort; a failed write is logged and the action still succeeds, so the
  timeline can miss an event.
- An action whose upstream call crashed mid-way stays `pending` in the journal; check the target
  service's state before retrying.
- Short ids in the UI are the last 8 characters: uuid v7 prefixes are time and repeat across users.
- An admin cannot block or delete their own account from the console; revoke the role by CLI first.
- gRPC has no caller authentication: anything inside the compose network can call `AdminService`.
- Browser testing without Google: set `X-User-Role admin` in both `(signed_in)` and `(admin_only)`
  of the temporary Caddyfile (kb pattern `browser-testing-without-google`).
