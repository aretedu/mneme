# Data model

Database `users`.

## accounts

- `users(id uuid pk, display_name text 1..100, avatar_url text ≤ 2048, created_at, updated_at)`
- `identities(provider, subject, user_id → users on delete cascade, email, created_at, last_sign_in_at)`,
  primary key `(provider, subject)`

## identity

- `login_attempts(state pk, nonce, verifier, return_to, expires_at)`: single
  use, deleted on take, expired rows swept on the next login
- `sessions(token_hash bytea pk (32 bytes), user_id, created_at, expires_at, last_seen_at)`

Invariants: the session token itself is never stored; a user id appears in
other services only as an opaque owner id (no foreign keys across databases).
