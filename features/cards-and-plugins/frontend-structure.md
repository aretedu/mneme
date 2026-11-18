# Frontend structure

- `CardsView.tsx`: list of cards with edit and delete; opens `CardForm`.
- `CardForm.tsx` + `SideEditor.tsx`: block editor; plugin blocks open
  `PluginForm.tsx` generated from the manifest parameter schema.
- `DocView.tsx`: renders paragraphs, inline plugin nodes and plugin blocks;
  `math` via KaTeX and `code` via highlight.js, both loaded on demand.
- `web/src/lib/content.ts`: plain text and spoken text helpers;
  `web/src/lib/plugins.ts`: manifest cache with `invalidatePlugins()`.
- CSP: KaTeX needs `style-src-attr 'unsafe-inline'` for its inline styles.
