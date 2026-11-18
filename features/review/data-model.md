# Data model

Database `cards`, module `review`.

- `review_states(user_id, card_id, ease ≥ 1.3, interval_days ≥ 0, repetitions,
  lapses, due_at, reviewed_at)`, one row per reviewed card
- `review_log(id, user_id, card_id, grade 1..4, was_new, previous_interval_days,
  interval_days, ease, reviewed_at)`, append-only

A card without a state is new. Deleting a card deletes its state and log.
