# Business context

- Writing JSON by hand is slow; an assistant that edits the document together
  with the user makes the editor useful for everyone.
- The user stays in control: every answer is a proposal shown as a diff; the
  editor's plan step still lists deletions before anything is saved.
- One platform key on the free Gemini tier keeps it free for users, so the
  service limits use: 50 requests per user per UTC day and 8 per minute for
  the whole instance. A request the model rejected as busy does not count.
- On the free tier Google may use requests to improve its models; the panel
  says this and asks not to send personal data.
- The assistant ignores the deck lock on purpose: it only proposes, a person
  applies.
