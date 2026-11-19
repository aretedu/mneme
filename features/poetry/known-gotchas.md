# Known gotchas

- The stress dictionary repository has no license file. It is downloaded at
  build time from a pinned commit, never committed. Clear the terms before
  production.
- Stanza keys ignore punctuation, case and stress marks. Editing a word in a
  stanza restarts its learning; a repeated refrain shares one progress row and
  one set of stages.
- Line indexes are global (blank lines are not counted). The client must
  count the same way (`replaceInLine`, `linesOf`).
- Associations re-anchor by exact line keys; a changed word detaches them.
- Poem changes run hooks after the poem is saved; a hook failure returns an
  error although the poem is already updated (same trade-off as cards).
- Fade masks are computed in the browser from the stanza key and mode, so the
  same words stay hidden between sessions.
- Recordings accept only webm and ogg; Safari versions that record only mp4
  cannot record yet (drive does not allow `audio/mp4`).
- Reloading the dictionary deletes and inserts 2.8 M rows in one transaction;
  expect autovacuum work afterwards.
- `audio` keeps one clip per subject. Poems use `poems/<id>/s<n>` per stanza
  index, so editing a stanza replaces its clip; inserting a stanza shifts the
  indexes and re-renders the following clips once.
