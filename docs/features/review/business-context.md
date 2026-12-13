# Business context

- The UI has two answers, «ще раз» (again) and «знаю» (good), with swipe left
  and right; the API also accepts hard and easy.
- A scheduler is chosen per deck in deck settings → повторення, or left on
  «за замовчуванням» (`MNEME_REVIEW_ALGORITHM`, default `fsrs`):
  - FSRS-5: per-card stability and difficulty, default weights, the interval
    is set so the chance to recall equals the deck's desired retention
    (70–97 %, default 90 %). Same-day repeats use the short-term formula.
  - SM-2: ease starts at 2.5 (minimum 1.3); good gives 1 → 6 → interval × ease.
  - Leitner: boxes of 1, 3, 7, 14, 30, 60, 120 and 240 days; good moves a card
    one box up, again back to the first box.
  Switching the algorithm keeps the history: FSRS starts from the SM-2
  interval and ease of a card that has no FSRS state yet.
- Retiring: after N good answers in a row (0 = never, default) a card leaves
  the daily queue but stays in the deck. «ще раз» resets the streak. The cards
  tab shows «вивчена» and «повернути в повторення».
- The "long unseen" mode lists every reviewed card, retired ones included,
  ordered by the last review, oldest first.
- New cards per day are limited (`MNEME_REVIEW_NEW_CARDS_PER_DAY`, default 20).
- "Today" is the user's day: the browser sends its IANA zone in `X-Timezone`.
- Every answer is kept in a log with the algorithm, stability and difficulty,
  so statistics and future weight fitting can use the history.
