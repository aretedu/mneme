# Frontend structure

- Routes: `/registry[/decks|/plugins]?q=`, `/shared/<token>`.
- `RegistryPage.tsx`: search box (writes `q` to the URL after 300 ms),
  `Segmented` sections, `PluginsSection` (also reused by the library).
- `RegistryView.tsx`: deck list with authors and copy counts, preview, copy;
  exports `DeckPreview` for shared links.
- `DeckTools.tsx` `SharePanel`: visibility radio, link with copy button and
  rotation.
