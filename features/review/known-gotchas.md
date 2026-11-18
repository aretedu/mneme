# Known gotchas

- The new-card limit is counted over the cards the queue is built from (one
  deck or all decks), not globally across separate deck queues.
- Statistics depend on `X-Timezone`; tests and scripts without it see UTC days.
- "Again" schedules the card 10 minutes ahead on the server; the client does
  not re-queue it, so in a short session it appears only after a later queue
  fetch.
- Copying a deck from the registry does not copy review progress.
