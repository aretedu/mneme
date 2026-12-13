# Known gotchas

- Card ids are ignored on import but required to keep cards in the editor: a
  card whose id is missing from an edited document is deleted with its review
  progress.
- Library ids only work in the account that owns the file; exported documents
  shared with someone else lose their photos unless ids are replaced by links.
- Many image hosts (for example Wikimedia) refuse generic user agents; the
  error comes back per card as "the link could not be downloaded: status 4xx".
- Links are downloaded only on apply, not on plan, so a plan can succeed and
  the apply fail on a dead link.
- The client validator mirrors the server rules by hand; when the format
  changes, update `format/edit.go`, `deckSchema.ts`, `schema.json` and
  `SKILL.md` together.
