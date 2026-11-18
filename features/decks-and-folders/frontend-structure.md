# Frontend structure

- Routes (`web/src/lib/route.ts`): `/` home, `/decks`, `/decks/f/<id>`,
  `/deck/<id>[/review|/stats]`.
- `App.tsx` `Workspace` owns `decks` and `folders` state and `reload()`.
- `DeckBrowser.tsx`: grid of folder and deck tiles, item menus, dialogs
  (`NameDialog`, `MoveDialog`, `ConfirmDialog`, `ImportDialog`), the "без ШІ"
  badge on locked decks.
- `DeckPage.tsx`: breadcrumbs, title, `Segmented` tabs, settings modal with
  sections general (name, description, AI lock, folder, delete), access,
  import and export, audio, json.
- `HomePage.tsx`: greeting, stats, recent decks, links to library, registry
  and AI agents.
