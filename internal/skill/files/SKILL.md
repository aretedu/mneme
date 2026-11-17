---
name: mneme-decks
description: Create, convert and edit flashcard decks for mneme, a spaced repetition platform. Use when the user wants flashcards, a deck to import into mneme, or changes to an existing mneme deck JSON; produces a mneme-deck JSON document with questions, answers, formulas, code, cloze gaps, voice and photo links.
---

# mneme decks

mneme imports and exports a deck as one JSON document. Produce exactly this
document when the user asks for a deck, cards or changes to a deck. The user
then imports it on the decks page (**імпорт**), pastes it into the deck's JSON
editor, or you write it directly through the mneme MCP server.

## Document

```json
{
  "format": "mneme-deck",
  "version": 1,
  "deck": { "name": "Irregular verbs", "description": "B1, past simple" },
  "cards": [
    { "question": "go", "answer": "went" },
    { "question": "cat", "answer": "кіт", "image": "https://upload.example.org/cat.jpg" }
  ]
}
```

Rules the importer enforces; a document that breaks one is rejected with a
list of problems per card:

- `format` is exactly `"mneme-deck"`, `version` is exactly `1`.
- Only the fields shown in this file are allowed. Unknown fields anywhere are
  an error, so never add comments, `tags`, `notes` or anything else.
- `deck.name`: up to 200 characters. `deck.description`: optional, up to 5000.
- `cards`: 1 to 5000 cards. Every card needs a front and a back:
  `question` or `front`, and `answer` or `back`.
- `question` and `answer` are plain text up to 5000 characters each. Line
  breaks are kept. No HTML, no Markdown: it is shown literally.
- `id` is only for editing an existing deck (see below). Leave it out when
  creating cards.
- `image` is optional: a public `https://` link to a JPEG, PNG or WebP image
  (up to 10 MB, port 443, no login, no `localhost` or private addresses), or
  the id of a file in the user's mneme library. mneme downloads the image and
  stores its own copy, so the link only has to work at import time. At most
  100 different links per document. Prefer stable links such as Wikimedia
  Commons; never invent URLs.
- Output valid JSON only: double quotes, no trailing commas, no comments.

## Rich sides

Use `front` instead of `question` and `back` instead of `answer` when a side
needs a formula, code, a gap or a voice button. A side is a document of blocks:

```json
{ "blocks": [
  { "type": "paragraph", "content": [
    { "type": "text", "text": "Area of a circle: " },
    { "type": "plugin", "plugin": "math", "version": 1, "params": { "latex": "\\pi r^2" } }
  ] },
  { "type": "plugin", "plugin": "code", "version": 1, "params": { "language": "python", "code": "print(3.14 * r ** 2)" } }
] }
```

- A block is either a `paragraph` with `content` (a list of `text` and inline
  `plugin` nodes) or a `plugin` block.
- At most 40 blocks and 200 nodes per side, 5000 characters of text.
- Plugins, all with `"version": 1`:

| plugin | where | params |
| --- | --- | --- |
| `math` | inline or block | `latex` (required, up to 2000 chars, KaTeX syntax; `\href`, `\url`, `\def`, `\newcommand` and similar are refused), `speak` (optional, how to read it aloud) |
| `code` | block | `code` (required, up to 4000 chars, spaces kept), `language`: `plain`, `go`, `javascript`, `typescript`, `python`, `java`, `kotlin`, `swift`, `c`, `cpp`, `csharp`, `rust`, `php`, `ruby`, `sql`, `bash`, `json`, `yaml`, `xml`, `css`, `markdown` |
| `cloze` | inline | `answer` (required, up to 300 chars, hidden until the card is turned), `hint` (optional, up to 100) |
| `voice` | block | `voice` (optional: `voice:uk-lada`, `voice:uk-mykyta`, `voice:uk-tetiana`, `voice:en-kristin`, `voice:en-norman`, `voice:en-joe`, `voice:en-alba`, or `character:<id>` of the user's character), `text` (optional, what to read; empty reads the side), `autoplay` (optional boolean) |

Every card side already gets a speaker button with a default voice for its
language, so add `voice` only for a specific voice, different text or
autoplay.

Inside JSON strings backslashes must be doubled: LaTeX `\frac{a}{b}` is
written `"\\frac{a}{b}"`.

## Writing good cards

- One fact per card. Short question, short answer.
- Ask in the direction the user wants to recall (word → translation, term →
  definition, problem → method). Make reverse cards only when asked.
- Keep the language of the user's material; translations go on the other side.
- Use `cloze` for sentences where one word or phrase must be recalled.
- Use `math` for formulas instead of writing them as text.
- Group large material into several decks of 20 to 200 cards.
- Do not repeat the same card. Do not add explanations the user did not ask
  for; put a short hint in the answer instead.

## Editing an existing deck

In the JSON editor and through the MCP tool `get_deck` every card has an
`id`. The edited document replaces the whole deck:

- a card with its `id` is updated if its text changed;
- a card without `id` is created;
- a card whose `id` is missing from the document is **deleted together with
  its review progress**;
- removing `image` from a card removes its photo; another library id or https
  link replaces it.

Keep every `id` you do not mean to delete, and never invent ids. The editor
shows the planned changes before they are applied.

## MCP server

mneme has an MCP server at `<mneme origin>/mcp` (Streamable HTTP, OAuth or a
personal access token from the account menu). Tools: `list_decks`,
`get_deck`, `create_deck`, `add_cards`, `update_cards`, `delete_cards`,
`update_deck`, `delete_deck`. The owner can lock a deck against changes by
AI; such a deck can be read but every change is refused. Read-only tokens
only see the read tools. Before deleting cards or a deck, say what will be
deleted and ask the user.

## Checking

`schema.json` next to this file is a JSON Schema of the document. Validate
before handing the document to the user when you can.
