# Frontend structure

- `AudioPanel.tsx` (deck settings → аудіо): lesson script form with a
  language check of the chosen voices against the deck text,
  job list with progress and download, characters editor (`Characters`).
- `RegistryPage.tsx` `CharactersSection`: preview and copy published
  characters.
- CSP allows `media-src 'self' blob:` for previews.
