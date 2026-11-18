# Business context

- Grades: again, hard, good, easy (keys 1–4 in the UI).
- SM-2: ease starts at 2.5 (minimum 1.3); good gives 1 → 6 → interval × ease
  days; hard −0.15 ease and ×1.2; easy +0.15 ease and ×1.3; again −0.2 ease,
  counts a lapse and brings the card back in 10 minutes.
- New cards per day are limited (`MNEME_REVIEW_NEW_CARDS_PER_DAY`, default 20)
  so a big imported deck does not flood the learner.
- "Today" is the user's day: the browser sends its IANA zone in `X-Timezone`;
  without it the day is UTC.
- Retention is the share of answers on already-learned cards that were not
  "again".
- Every answer is kept in a log, so statistics and future schedulers can be
  computed from history.
