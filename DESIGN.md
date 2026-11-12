# mneme design: graphite and silver

A restrained study tool. Cool, quiet surfaces; silver as a material, not a colour;
one deep green for actions. The one loud moment is the liquid-silver wordmark on the
sign-in screen. Everything else stays disciplined.

## Colour (tokens in `src/styles.css`)

| token | light | dark | role |
|---|---|---|---|
| `--frost` | `#ECEEEF` | `#15191B` | page ground |
| `--paper` | `#F7F8F8` | `#1D2225` | surfaces: fields, the review card, menus |
| `--graphite` | `#1E2427` | `#E3E7E9` | text |
| `--pencil` | `#5B6469` | `#8F989D` | secondary text (AA on frost and paper) |
| `--rule` / `--rule-strong` | `#D3D8DB` / `#B9C0C4` | `#2C3337` / `#434C51` | hairlines, control borders |
| `--spruce` | `#004643` | `#5FB3A9` | primary action, chart, focus |
| `--signal` | `#A3302A` | `#D9746C` | "знову", errors, destructive links |
| `--metal` / `--metal-line` | gradients | gradients | silver edges: review card, active deck, active tab, avatar ring |

No warm cream, no second accent. Silver appears only as edges and lines, never as fills or text.

## Type

- **Alumni Sans** (`--display`, condensed): the wordmark, big numbers (review counters, stats),
  the question on the review card, section titles. Never for running text or controls.
  Its `%` glyph is poor: set units in `--sans` (`.tile-unit`).
- **Golos Text** (`--sans`): everything else. 15px body, 13px secondary, 16px/500 list titles.
- Both are self-hosted via `@fontsource-variable/*` and cover Cyrillic.

## Shape and structure

- Radius 6px everywhere (3px for small inner details); no pills except the avatar.
- Lists are hairline-separated rows, not cards. The only card is the review index card.
- Meta information is spaced items (`.meta`), not strings joined with `·`.
- No arrows stapled to links, no all-caps labels.

## Ground

- Wide screens get liquid silver at the left and right edges (`body::before`, a static SVG
  turbulence drifting over 140s), masked out of the central 1040px band where content sits.
  Below that width the ground is plain frost. A 5% paper grain (`body::after`) sits under everything.
- Nothing decorative ever goes inside the content band: no filler text, shapes or icons.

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
- `prefers-reduced-motion` turns all of it off; the shuffle is skipped in JS.
