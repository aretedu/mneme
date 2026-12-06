# Data model

No tables of its own. The daily AI budget is the `ai_usage` table of the
`usage` module (one row per person and UTC day, micro-dollars spent); in memory
only the one-minute window counter for the instance.

Request: `{mode, document, messages: [{role: user|model, text}]}`.
Model answer: `{reply: string, document: string | null}`.
