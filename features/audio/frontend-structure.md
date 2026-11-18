# Frontend structure

- `DocView.tsx`: speaker icon per side and the `voice` plugin button; plays the
  stored clip, shows loading and stop states.
- `AudioPanel.tsx` (deck settings → аудіо): bundle form, lesson script form,
  job list with progress and download, characters editor (`Characters`).
- `PluginForm.tsx` `loadVoices`: voices and characters for voice pickers.
- `RegistryPage.tsx` `CharactersSection`: preview and copy published
  characters.
- CSP allows `media-src 'self' blob:` for previews.
