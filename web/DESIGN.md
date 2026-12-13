# mneme design: sky, clouds and silver

A calm study tool under an open sky. A blue gradient sky with drifting clouds
fills the page, content sits on white panels with silver edges, navigation is a
pill of liquid glass, and one clear blue marks actions, progress and where you are.

`src/styles.css` has two layers: the base rules at the top (graphite and emerald
tokens from the first design) and the sky theme from the second `:root` block
onwards, which overrides the tokens and the shapes. The sky layer is what users
see; change tokens there.

## Colour (sky layer tokens)

| token | light | dark | role |
|---|---|---|---|
| `--sky-top` / `--sky-mid` / `--sky-low` | `#3F8FE6` / `#79B9F2` / `#C4E2FB` | `#050B1A` / `#0D1D3B` / … | the sky gradient behind everything |
| `--frost` | `#EEF6FE` | dark blue | quiet surfaces inside panels |
| `--paper` | `#FFFFFF` | dark blue | panels, fields, cards, menus |
| `--graphite` / `--pencil` | `#1D1D1F` / `#6E6E73` | light | text / secondary text |
| `--rule` / `--rule-strong` / `--edge` | `#D6EAFF` / `#B3D4F5` / `#A9C6E4` | `…` / `#2F4B74` / `#3C5B85` | hairlines, field borders, hover borders |
| `--accent` (+ `-deep`, `-bright`, `-wash`) | `#0A84FF` | `#5AA9FF` | links, focus, progress, counters, active states |
| `--accent-fill` | white → silver gradient | dark blue gradient | body of primary buttons |
| `--signal` | `#E5484D` | `#FF7B7F` | «знову», errors, destructive actions |
| `--silver-1..3`, `--panel-*` | white to `#C9D3DE` | | silver edges and panel shadows |

Dark mode follows `prefers-color-scheme`: a night sky with dim blue clouds.

## Type

- Text: **Geologica** (`--sans`); headings and the wordmark: **Playfair Display**
  (`--display`). Both are bundled through `@fontsource-variable/*` and cover Cyrillic.
- The floating «Aa» font picker (`FontPicker.tsx`, `lib/fonts.ts`) lets a user
  choose other bundled fonts or add Google Fonts by name or link; choices live in
  `localStorage` under `mneme.font*`. The gateway CSP allows
  `fonts.googleapis.com` and `fonts.gstatic.com` for that.
- 15px body, 13px secondary; headings use `--metal-text` (dark to blue gradient).

## Shape

- Panels: 20px radius, 2px border, soft blue shadow. Cards and the review card: 22px.
- Fields: 12px radius; focus is a blue border with a 4px wash ring.
- Buttons `.primary`, `.ghost`, `.link` are pills. `.primary` is silver with an inner
  highlight; `.primary.danger` is red. Disabled keeps the shape and turns grey.
- Answer buttons in review: «знову» red text, «добре» green text, all on silver.

## Ground

- `components/Sky.tsx`: a fixed layer under the content with the sky gradient
  (slow 60s "breathing"), a soft sun glow drifting over 90s and 24 clouds made of
  blurred radial puffs that drift across and bob. Clouds are generated from a seed,
  so they are the same on every load.
- `prefers-reduced-motion` stops all sky animation.

## Navigation

- Top bar: the «mneme» wordmark, the section switch картки · реєстр · бібліотека · ШІ · асистент
  (`Segmented` on `LiquidGlass`: an SVG displacement filter with bezel, blur and slight
  chromatic aberration) and the avatar menu. The switch is hidden on the home page,
  which is itself the entry to the services.
- The assistant chat opens from a round button above the «Aa» font picker
  (`ChatDock` in `ChatPanel.tsx`), same silver fill; it is hidden on `/assistant`
  and when the chat is off.
- Folders and decks are a grid of tiles with breadcrumbs; folders and decks can be
  dragged onto folders and breadcrumbs.

## Layout

- Reading column up to 760px (`.shell`); deck pages from 1080px may show the deck
  list in a 232px side column (`main.with-decks`).
- Card lists are flat, left-aligned rows for reading (`.drum-list` with `DrumItem flat`);
  the 3D drum effect is no longer used.
- The library shows deck stacks whose edge count (`data-thickness`) grows with card count.
- On phones the deck header is compact and the section switch scrolls horizontally.

## Motion

- Review: the card flips in 3D, flies left for «знову»/«важко» and right for
  «добре»/«легко», and the next one is drawn from the pile; a riffle plays when a
  session starts or on «перемішати».
- Fades run on `.face`, never on `.flashcard`: opacity on a 3D container flattens it.
- Lists animate in place with Motion (`AnimatePresence`, `layout="position"`); the first render never animates.
- Page scroll is inertial (Lenis, `src/lib/smoothScroll.ts`).
- `prefers-reduced-motion` turns off CSS motion, the shuffle, the sky and Lenis.
