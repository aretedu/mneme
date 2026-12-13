# Data model

Database `cards`, module `decks`.

- `decks(id, user_id, name 1..200, description ≤ 5000, created_at, updated_at,
  visibility, share_token, published_at, origin_deck_id, origin_author_id,
  copies, folder_id → folders, ai_locked bool default false)`
- `folders(id, user_id, parent_id → folders, name 1..100, created_at, updated_at,
  check parent_id <> id)`

Invariants: a folder's parent belongs to the same user (checked in the use
case); depth ≤ 6 including the folder's subtree; a folder with decks or
subfolders cannot be deleted (checked, and the foreign key backs it up).
