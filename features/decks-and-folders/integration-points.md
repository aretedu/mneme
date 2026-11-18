# Integration points

| with | how |
| --- | --- |
| cards and review | `decks.OnDelete(cards.DeleteByDeck)`, `cards.OnDelete(review.Forget)` |
| registry | visibility, share token, origin and copies live on the deck row |
| deck-document | transfer creates decks (`Create` + `Move` into a folder) and updates name and description |
| ai-agents | `AgentService` lists decks with folder paths and checks `ai_locked` before every write |
| audio | `DeckContentService` reads deck names and card text |
