# Business context

- Anyone with a Google account can sign in; the first sign-in creates the
  account. There are no passwords, so there is nothing to leak or reset.
- Identity and the application user are separate modules (`identity` and
  `accounts`) so another provider can be added without touching user data.
- Sessions last 30 days and slide: an active user is renewed at most once an
  hour. Only the SHA-256 of the session token is stored.
- The session cookie is `HttpOnly`, `SameSite=Lax`, `Secure` in production.
  Writes from a foreign `Origin` are refused by the gateway check, which is
  the CSRF protection.
- `return_to` after sign-in accepts only same-site paths, so sign-in cannot be
  used as an open redirect.
- Deleting the account is final: the subscription and billing data, cards,
  assistant chats, files, sessions and agent tokens are deleted before the user row.
