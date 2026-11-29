# Data model

Database `cards`, module `review`.

- `review_states(user_id, card_id, ease ≥ 1.3, interval_days ≥ 0, repetitions,
  lapses, stability, difficulty, streak, reviews, due_at, reviewed_at,
  retired_at)`, one row per reviewed card
- `review_log(id, user_id, card_id, grade 1..4, was_new, previous_interval_days,
  interval_days, ease, algorithm, stability, difficulty, reviewed_at)`,
  append-only
- `review_settings(user_id, deck_id, algorithm auto|sm2|fsrs|leitner,
  retire_after 0..20, retention 0.70..0.97)`, one row per customized deck

A card without a state is new. Deleting a card deletes its state and log;
deleting a deck deletes its settings.
