# Review

Spaced repetition: mneme shows the cards that are due today plus a limited
number of new cards, the learner turns each card and grades how well they
remembered it, and the chosen scheduler (FSRS by default, SM-2 or Leitner)
plans the next review. Cards answered «знаю» enough times in a row can retire
from the daily queue; a "long unseen" mode brings back the oldest-reviewed
cards, retired ones included. A statistics tab shows
reviews per day, new cards and retention.

## Scope

- the review queue per deck (or all decks), answering, keyboard grades
- schedulers (FSRS, SM-2, Leitner), per-deck settings, retiring and restoring
  cards, the "long unseen" queue, the review log
- statistics per deck and for the home page

Not here: card content ([cards-and-plugins](../cards-and-plugins/FEATURE.md)).

## Status

Shipped. FSRS uses the published default weights; per-user weight fitting
from the log is not done.

## Read next

[business-context](business-context.md) →
[end-to-end-flow](end-to-end-flow.md) →
[per-app-responsibility](per-app-responsibility.md) →
[backend-structure](backend-structure.md) →
[frontend-structure](frontend-structure.md) →
[data-model](data-model.md) →
[integration-points](integration-points.md) →
[known-gotchas](known-gotchas.md) →
[entry-points.json](entry-points.json)
