# Integration points

| with | how |
| --- | --- |
| cards | app bridge `reviewCards` lists cards; `cards.OnDelete(review.Forget)` |
| decks | deck deletion → cards deletion → review forget |
| home page | `GET /api/review/stats` without a deck |
| cards-and-plugins | `cloze` is hidden on the front during review |
