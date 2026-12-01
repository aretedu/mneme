# Frontend structure

- `AudioPanel.tsx` (deck settings → аудіо): lesson script form with a
  language check of the chosen voices against the deck text,
  job list with progress and download, «прибрати картки» on a finished lesson
  (`TrimCards`: checkboxes over `job.cards`, then `api.audio.rebuild`),
  characters editor (`Characters`).
- `RegistryPage.tsx` `CharactersSection`: preview and copy published
  characters.
- CSP allows `media-src 'self' blob:` for previews.
