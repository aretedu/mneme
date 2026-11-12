# mneme design: graphite, silver and emerald

A modern study tool. Cool surfaces, silver as a material, and emerald as the one
saturated colour that marks actions, progress and where you are. The one loud moment is the liquid-silver wordmark on the
sign-in screen. Everything else stays disciplined.

## Colour (tokens in `src/styles.css`)

| token | light | dark | role |
|---|---|---|---|
| `--frost` | `#ECEEEF` | `#15191B` | page ground |
| `--paper` | `#F7F8F8` | `#1D2225` | surfaces: fields, the review card, menus |
| `--graphite` | `#1E2427` | `#E3E7E9` | text |
| `--pencil` | `#5B6469` | `#8F989D` | secondary text (AA on frost and paper) |
| `--rule` / `--rule-strong` | `#D3D8DB` / `#B9C0C4` | `#2C3337` / `#434C51` | hairlines, control borders |
| `--accent` (+ `-deep`, `-bright`, `-wash`, `-fill`) | `#067A59` | `#3DDC9F` | emerald: primary buttons (gradient fill), active tab and deck, progress, chart, counters, focus, hover of tool buttons |
| `--signal` | `#A3302A` | `#D9746C` | "знову", errors, destructive links |
| `--metal` / `--metal-line` | gradients | gradients | silver edges: review card, active deck, active tab, avatar ring |

| `--edge` | `#80888D` | `#6A747A` | 2px borders of fields and buttons (3:1 against the ground) |

No warm cream, no second accent. Silver is a material: edges, the sign-in wordmark, metal text.
Emerald appears inside the liquid-silver wordmark on the sign-in screen as a vein.

Lines and borders are 2px (`--line`); only chart gridlines and table rules stay 1px.

## Type

- **Alumni Sans** (`--display`, condensed): the wordmark, big numbers (review counters, stats),
  the question on the review card, section titles. Never for running text or controls.
  Its `%` glyph is poor: set units in `--sans` (`.tile-unit`).
- **Golos Text** (`--sans`): everything else. 15px body, 13px secondary, 16px/500 list titles.
- Both are self-hosted via `@fontsource-variable/*` and cover Cyrillic.

## Buttons

- `.primary`: emerald gradient, 2px deep-emerald edge, inner highlight and a tinted shadow.
- `.ghost`: paper body, 2px `--edge` border, a 2px bottom shadow; hover turns it emerald.
- `.link` is a small tool button (paper, 2px border, 8px radius), not bare text.
- Disabled keeps the shape and turns neutral grey; it never fades with opacity.

## Shape and structure

- Radius 6px everywhere (3px for small inner details); no pills except the avatar.
- Lists are hairline-separated rows, not cards. The only card is the review index card.
- Meta information is spaced items (`.meta`), not strings joined with `·`.
- No arrows stapled to links, no all-caps labels.

## Ground

Frost with a 5% paper grain (`body::after`) and, over the whole page, a 3D wave grid
(`components/GridBackground.tsx`, math in `lib/grid.ts`) drawn on a 2D canvas under the content.

- A flat sheet of 26px cells, its height moved by slow 3D noise plus a long swell (up to 150px),
  seen through a perspective camera tilted 0.22 rad: raised folds come closer and grow,
  hollows recede and shrink.
- Lines are 1px; their opacity follows depth (near 100%, far 30%) and fades out towards the
  screen edges, with a peak of 11% (light) or 12% (dark).
- No pointer interaction. Reduced motion draws one still frame; it pauses while the tab is hidden.

## Colour in type

- Display headings (`.brand`, `.section-title`, `.done-title`, stat values) use `--metal-text`.
- Review counters are spruce. Running text stays graphite and pencil.

## Layout

- From 1080px the deck list moves into a 232px sticky side column (`main.with-decks`);
  the view keeps its reading width beside it.
- The library is a shelf of deck stacks; edge count (`data-thickness`) grows with card count.

## Motion

- Review: the card flips in 3D (520ms, `cubic-bezier(0.2, 0, 0, 1)`), flies left for
  "знову"/"важко" and right for "добре"/"легко" (280ms), and the next one is drawn from the
  pile behind it. A riffle plays when a session starts or on "перемішати" (900ms).
- Fades run on `.face`, never on `.flashcard`: opacity on a 3D container flattens it.
- Buttons press to `scale: 0.96` over 150ms. Hover effects sit behind `@media (hover: hover)`.
- Page scroll is inertial (Lenis, `src/lib/smoothScroll.ts`).
- Card lists (`.drum-list`) are rounded, centred tiles wound on a drum (`components/Drum.tsx`,
  geometry in `lib/drum.ts`): each card keeps its arc length on a cylinder of 0.6 viewport
  heights, so neighbours stay packed while tilting back, receding and fading towards the edges.
  The list ends with 32vh of room so the last card can reach the flat middle.
- Tiles lean up to 6deg towards the mouse on springs, lift 1.8%, and their border catches a silver
  glint where the pointer is (`TiltSurface`; also used on the library shelf). Touch gets none of it.
- Cards enter, leave and reorder in place (Motion `AnimatePresence`, `layout="position"`);
  the first render never animates.
- `prefers-reduced-motion` turns all of it off: CSS motion, the shuffle, the drum, the tilt and Lenis.
