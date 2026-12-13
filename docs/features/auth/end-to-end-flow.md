# End-to-end flow

## Sign in

1. The web app calls `GET /auth/status`; when not signed in it shows
   `SignIn` with a link to `/auth/google/login?return_to=<current path>`.
2. users `identity` stores a login attempt (`state`, `nonce`, PKCE verifier,
   `return_to`, 10 minutes) in `login_attempts` and redirects to Google.
3. Google redirects to `/auth/google/callback`. identity takes the attempt
   (single use), exchanges the code, verifies the ID token and its nonce.
4. identity calls `accounts.SignIn` through the app bridge: the
   `(provider, subject)` identity is found or a user is created.
5. A random session token is created; its hash goes to `sessions`, the token to
   the `mneme_session` cookie. The browser is sent to `return_to`.
   Errors go to `/?auth_error=cancelled|expired|rejected|failed`.

## Every API call

1. The browser calls `/api/...` with the cookie.
2. Caddy strips any client-sent `X-User-ID` and asks users
   `GET /auth/session` (`forward_auth`), forwarding the method.
3. identity looks up the session hash, refuses non-safe methods from a foreign
   `Origin` (403), renews the expiry if older than an hour and answers 204 with
   `X-User-ID`.
4. Caddy copies `X-User-ID` to the upstream request; the app trusts it via
   `kit/auth.TrustedHeader`.

## Delete the account

1. `DELETE /api/users/me` → accounts runs delete hooks in order:
   billing, cards, assistant and drive `DeleteUserData` (the `UserData` hook),
   identity sessions, agents tokens, users audit events, then deletes the user.
2. The web app signs out and shows the sign-in page.
