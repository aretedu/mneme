---
id: glossary
type: glossary
title: mneme glossary
summary: Terms used in code and UI (Ukrainian UI words with their code names): deck/набір, registry, library, character, lesson, plugin node, AI lock, stanza key.
tags: [glossary]
related: [system-overview]
sources: [cards/README.md, drive/README.md, audio/README.md, poetry/README.md, web/src/lib/route.ts]
status: active
confidence: verified
last_verified: 2026-11-30@9fdf879
---
# Glossary

| term (code) | UI (uk) | meaning |
|---|---|---|
| deck | набір (since 2026-11-29; was «колода») | named set of cards, belongs to one user, may sit in a folder |
| folder | тека | nesting for decks or poems, at most 6 levels, only empty ones can be deleted |
| card | картка | belongs to exactly one deck; front and back are block documents |
| document (card side) | — | `{"blocks":[...]}`: paragraphs of text and inline plugin nodes, plus block plugin nodes |
| plugin node | — | `{"type":"plugin","plugin","version","params"}` validated against the plugin manifest schema |
| deck document | JSON | `{"format":"mneme-deck","version":1,...}` used for import, export, the JSON editor and MCP |
| registry | реєстр | public catalog: decks, plugins, characters; copying gives an independent private copy |
| library | бібліотека | the user's own files in drive with quota, plus own characters and plugins |
| visibility | доступ | `private`, `shared` (link token, rotatable), `public` (listed) |
| origin | — | source deck and first author carried through copies of copies |
| AI lock (`ai_locked`) | «Не змінюється ШІ» | blocks MCP writes to a deck; only people toggle it |
| retire | вивчена | a card leaves the due queue after `retireAfter` good answers in a row |
| stale queue | давно не бачені | reviewed cards ordered by oldest review |
| character | персонаж | voice preset: base voice, speed, pitch, pause, expressiveness |
| lesson | аудіоурок | one Opus file rendered from a deck and a script; the only audio a user keeps |
| owner service | — | service that stores files in drive and implements `FileOwnerService` |
| stanza key | — | first 16 bytes of sha256 of a stanza's normalized line keys; keys poetry progress |
| line key | — | words of a line lowercased without stress or punctuation; anchors drawings |
| PAT | персональний токен | personal access token for agents (`mneme_pat_...`), scope read or write |
