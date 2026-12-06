# Business context

- Writing JSON by hand is slow; an assistant that edits the document together
  with the user makes the editor useful for everyone.
- The user stays in control: every answer is a proposal shown as a diff; the
  editor's plan step still lists deletions before anything is saved.
- One platform key pays for every user, so the service limits use: 50 requests per user per UTC day and 8 per minute for
  the whole instance. A request the model rejected as busy does not count.
- The panel names where messages go (Anthropic and Jev, or Google on the
  Gemini fallback, whose free tier may use requests to improve its models)
  and asks not to send personal data.
- Jev checks every message first (ADR-0022): attempts to reveal the
  instructions, smuggle content or send data out are refused, requests that
  have nothing to do with the deck get a short "only this deck" answer.
- The assistant ignores the deck lock on purpose: it only proposes, a person
  applies.
