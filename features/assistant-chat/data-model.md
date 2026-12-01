# Data model

Database `assistant`, migrations table `concierge_schema_migrations`.

| table | what | notes |
| --- | --- | --- |
| `concierge_conversations` | `id`, `user_id`, `awaiting` (`''` or `clarify`), `pending_text`, timestamps | the latest one younger than 24 h is reused |
| `concierge_messages` | `id`, `conversation_id` (cascade), `user_id`, `role` user/assistant, `text`, `created_at` | daily limit counts user rows since UTC midnight |
| `concierge_classifications` | `message_id`, `user_id`, scores and decision as JSON, classifier, model, latency | one per classified user message |
| `concierge_reports` | `id`, `user_id`, `conversation_id` (set null), `kind`, `status`, `title`, `summary`, `context` JSON, timestamps | status new/seen/fixed/wontfix |
| `concierge_pending_actions` | `id`, `user_id`, `conversation_id`, `kind`, deck id and name, card ids, questions, `expires_at` | taken (deleted) on confirm or cancel |

Report `context` JSON: `route`, `tone`, `scores`, `aboutMneme`, `hasTarget`,
`uncertain`, `page {route, deckId}`, `clientErrors [{method, path, status,
at}]`, `userAgent`, `appVersion`, `toolErrors`, `messages`.

Invariants: every query filters by `user_id`; a pending action is used at most
once; the cleanup job deletes conversations untouched for `RETENTION` (90
days), reports stay until the account is deleted.
