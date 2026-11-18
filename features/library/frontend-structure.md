# Frontend structure

- Route `/library[/files|/characters|/plugins]`.
- `LibraryPage.tsx`: sections; characters and installed plugins reuse the
  registry components.
- `LibraryView.tsx`: usage bar (warning and full levels), sort, file rows
  with service label, image thumbnails and audio playback, delete.
- `lib/library.ts`: `formatBytes`, `usageShare`, `usageLevel`, `serviceLabel`,
  `kindOf`, `fileDate`.
- The home page shows the usage bar too.
