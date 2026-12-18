# mneme design: white page, porcelain stages, action blue

A light, airy interface. White is the page, cool porcelain stages group related
things, and white fragments float on the stages with a soft shadow. Blue is
concentrated in actions, progress and a short glow at the top of the home and
sign-in screens. The style language comes from an outside design study
(alloy.app); its artwork, names and copy are not reused. It is light only for
now; a dark theme is a separate task.

`src/styles.css` holds the tokens and the shared rules. `home.css` is the home
page's own layout, and `admin.css`, `billing.css` and `usage.css` style their
pages; all of them use the tokens at the top of `styles.css`.

## Colour

| token | value | role |
|---|---|---|
| `--canvas` | `#FFFFFF` | page, fragments, fields, modals |
| `--panel` | `#F6F6FA` | stages: the pale backing that groups fragments |
| `--offwhite` / `--hover` / `--press` | `#FAFAFC` / `#EEEEF3` / `#E7E8EE` | hover and pressed fills |
| `--soft` (+ `-hover`) | `#EBECF0` | compact secondary actions (`.link`) |
| `--rail` / `--edge` / `--control-edge` | `#ECECF2` / `#E4E5E9` / `#DCDEE3` | hairlines / outlines / field edges |
| `--ink` / `--body` / `--slate` / `--muted` / `--faint` | `#000000` / `#303036` / `#5B5D63` / `#5D5E63` / `#8B8C94` | headings / text / lead lines / secondary / placeholders |
| `--blue` (+ `-hover`) | `#006EFF` | primary actions, progress, chart bars, the user's chat bubbles |
| `--blue-deep` / `--blue-wash` | `#0052C2` / `#E9F1FF` | selected state: text and fill |
| `--glow` | `#143CDE` | the blurred radial glow behind the opening |
| `--focus` | `#097BFF` | focus rings |
| `--signal` (+ `-hover`, `-wash`) | `#D92D3A` | «не знаю», errors, destructive actions |
| `--emblem` | blue gradient | deck icons, empty-state icons, the assistant |

## Type

- **Manrope** (`--display`, weight 500) for page titles, the greeting, big
  numbers, card fronts and modal titles. **Inter** (`--sans`) for everything
  else, with `cv01` and `ss03` on. **IBM Plex Mono** (`--mono`) only for code,
  tokens and the JSON editor. All three cover Cyrillic.
- Tracking stays normal everywhere; the softness comes from the letterforms.
- Body 15px/1.6. Page titles 40px/1.15 (30px on phones). Greeting and sign-in
  headline 52px/1.2. Section titles inside pages are Inter 600 20px. Numbers are
  Manrope 500 with tabular figures.
- The fonts are fixed: there is no runtime font picker.

## Shape and depth

- Actions are pills (28px corners): `.primary` blue, `.ghost` white with a 2px
  outline, `.link` the compact grey 32px action. `.large` is the 45px pair used
  in openings, `.small` the 30px one inside fragments.
- Fields 12px corners with a blue focus ring. Chips and tags 8px.
- Fragments (cards, tiles, file and token rows, menus): 16px, white,
  `--shadow-float`. Stages (`.panel`, lists, grids, review, charts): 24px on
  desktop, 20px on phones, flat `--panel` fill with no border and no shadow.
- Modals and popovers are white with 24px corners and `--shadow-stage`.
- Switches (deck tabs, statistics scope) are a stage-grey track with a white
  floating pill on the active item.

## Layout

- The header is full-width, sticky, 60px, 95% white with a blur and a hairline:
  the brand on the left, the section links in the middle (the active one on a
  blue-wash pill), the account on the right. On phones the links move to a
  second row.
- The account menu is a white popover: avatar and name, then full-width rows
  with icons (Підписка, Адмінка for admins), then Вийти below a hairline.
- Content sits in a 1240px column with 24px gutters (16px on phones).
- Lists are stages holding fragments: the decks browser, the card list (two
  columns when there is room), registry shelves and plugins, library files,
  agent tokens.
- Every page opens the same way: the blue glow
  (`Atmosphere.tsx`, rendered once in the shell) sits behind a centered
  `.page-head` with a 48px title, an 18px lead and, where the page has them,
  the main actions or the search field. Tab switches sit centered under it.
- Inside a folder or deck the full path sits above the title in a white
  floating bar; it also takes drops when moving decks and folders. On phones it
  stays on one line and the last item is cut with an ellipsis.
- The home page opens with a greeting and the action pair, then recent decks
  next to today's progress, three capability scenes and «Незабаром». A deck card
  has a one-line status and a round blue play button.
- A deck page puts its tabs and a round settings button on one row; adding a
  card lives in the cards list toolbar.
- The sign-in screen presents mneme as a memory training platform: one large
  Manrope headline (up to 104px, 12ch wide) over the lead and the Google
  button, then the list of methods with cards available and the rest marked
  «незабаром».
- Once the page scrolls the header turns into the usual white bar; when the
  hero button leaves the screen a «Увійти через Google» button fades into the
  header, and on phones it docks at the bottom in thumb reach instead.
- The headline forgets (`FadingTitle.tsx`): after a short pause each letter
  fades and blurs on its own forgetting curve down to 18% opacity. Passing the
  pointer over faded letters recalls them with a brief blue flash and doubles
  their half-life, the way spaced repetition does; a tap recalls the whole
  line. Screen readers get the plain text, and with reduced motion the
  headline stays still.

## Review

- The card shows only the question, then the answer: no badges, hints or
  next-interval notes.
- Two answers: «не знаю» (red ghost, ←) and «знаю» (primary, →); on phones
  they sit in one row of two. The card flies to the answer's side.
- No mode switches and no «last seen» dates: long-unseen cards come back on
  their own. «перевірити ще» on the empty and done screens starts one more round
  over the whole deck. Every pass has one «залишилось» counter, plus «не знаю»
  while repeats wait; cards are never called «нові» (stats say «вперше»).
- The pass lives on the server: the page shows what it returns and keeps no
  queue. Undo is a 32px icon-only link (↶) in the review tools and on the done
  screen, hidden when there is nothing to take back; «почати знову» is a text
  link in the review tools that asks first, and the done screen leaves it out
  because «перевірити ще» already starts over. No redo.

## Assistant

- The floating button opens a 420px popover: emblem, the conversation switcher
  (current title and a menu with «нова розмова» and the other conversations) and
  today's AI meter in the head, icon buttons for a new conversation, the full page
  and closing.
- The full page is a porcelain stage under the page opening, sized to fit one
  screen: a 248px list of conversations on the left (a blue-wash «нова розмова»
  pill, rows with the current one as a white fragment, rename and delete icons on
  hover, delete confirmed inline) and the chat with a slim head (AI meter). Below
  760px the list hides and the head shows the switcher.
- An empty conversation shows «Чим допомогти?» and example requests; clicking one
  fills the composer. Follow-up suggestions are blue-wash pills.
- The assistant's messages are plain text next to a small emblem; the user's are
  blue bubbles. Deck links are white fragments, delete confirmations are white
  fragments with a red action, and a three-dot pulse shows the current step.
- The composer is a white rounded box with an auto-growing field, the ask-mode
  menu (each mode with its explanation) and a round send button that becomes
  stop while a reply streams. The privacy note sits under it on first use.
- On phones the floating button is hidden; the assistant is in the top nav.

## Motion

- Buttons and links change in 80ms ease-out and press to 98%. Switch pills slide
  in 220ms.
- Review keeps its motion: the card flips in 3D, flies left or right on an answer,
  and a riffle plays when a session starts or on «перемішати». Card lists do not
  tilt or roll.
- Fades run on `.face`, never on `.flashcard`: opacity on a 3D container flattens it.
- Lists animate in place with Motion (`AnimatePresence`, `layout="position"`).
- Page scroll is inertial (Lenis, `src/lib/smoothScroll.ts`).
- `prefers-reduced-motion` turns off CSS motion, the shuffle and Lenis.

## Next

- Phones: a bottom tab bar instead of the second header row.
- A dark theme.
