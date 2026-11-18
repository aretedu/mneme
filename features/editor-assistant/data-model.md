# Data model

No database. State per instance in memory: the current UTC day, requests per
user that day, and a one-minute window counter for the instance.

Request: `{mode, document, messages: [{role: user|model, text}]}`.
Model answer: `{reply: string, document: string | null}`; the HTTP answer adds
`remaining`.
