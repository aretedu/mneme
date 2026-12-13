# Data model

Database `cards`.

- `cards(id, user_id, deck_id, title, content, front jsonb, back jsonb, created_at, updated_at)`
  with checks that `front.blocks` and `back.blocks` are arrays; `title` and
  `content` are plain-text projections (≤ 5000).
- `card_images(id, card_id → cards on delete cascade, user_id, file_id (drive),
  content_type jpeg|png, width, height, size_bytes, created_at)`; one per card.
- `user_plugins(user_id, plugin_id, installed, updated_at)`.

Side document:

```json
{ "blocks": [
  { "type": "paragraph", "content": [ { "type": "text", "text": "x = " },
    { "type": "plugin", "plugin": "math", "version": 1, "params": { "latex": "\\frac{a}{b}" } } ] },
  { "type": "plugin", "plugin": "code", "version": 1, "params": { "language": "go", "code": "fmt.Println(1)" } }
] }
```
