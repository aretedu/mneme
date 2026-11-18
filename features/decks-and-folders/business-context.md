# Business context

- Users collect many decks (languages, exams, hobbies), so a flat list does
  not scale; folders mirror how people already organise files.
- Folders nest at most 6 levels and a user has at most 500 folders. A folder
  can be deleted only when it is empty, so a click never deletes study
  progress by accident.
- Deleting a deck deletes its cards, photos and review progress; the UI asks
  for confirmation and says so.
- Every page has a URL (`/decks/f/<folder>`, `/deck/<id>/review`), so the
  browser back button and bookmarks work.
- "Не змінюється ШІ" (`aiLocked`) lets the owner keep a deck safe from AI
  agents that otherwise may edit and delete; only a person can change it.
