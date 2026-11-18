# Data model

Columns on `cards.decks`:

- `visibility text` (`private` default, `shared`, `public`)
- `share_token text unique`, present exactly when `shared` (≥ 20 characters)
- `published_at timestamptz`, present exactly when `public`
- `origin_deck_id`, `origin_author_id` (both or neither)
- `copies int ≥ 0`
- index `decks_public_published_idx (published_at desc, id) where public`

Columns on `audio.characters`: `public`, `published_at`, `copies`,
`origin_character_id`, `origin_author_id` with the same rules.

`cards.user_plugins(user_id, plugin_id, installed)` holds plugin installs.
