# Per-app responsibility

| app | does | must not |
| --- | --- | --- |
| web | asks `/auth/status`, shows sign-in, sends `return_to`, signs out | read or store the session token (it is `HttpOnly`) |
| gateway | strips `X-User-ID`, calls `/auth/session`, copies the header upstream | expose `/auth/session` or `/auth/agent` publicly |
| users `identity` | OIDC with Google, login attempts, sessions, the session check | know profile details beyond what accounts needs |
| users `accounts` | users and identities, profile, deletion hooks | talk to Google |
| cards, drive, billing, assistant | trust `X-User-ID`, delete user data when asked | accept requests that bypass the gateway |
