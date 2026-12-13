# Known gotchas

- A copy counts against the copier's library quota because photos are copied,
  not shared; a full library makes the copy fail with 507.
- Changing a public deck changes what others preview but not their existing
  copies.
- Switching from `shared` to `private` and back creates a new token, so old
  links stop working.
- Author names come from users at request time; a deleted author shows as
  unknown while copies keep working.
