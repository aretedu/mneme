# Frontend structure

- `web/src/App.tsx` `Screens`: on load calls `api.auth.status()`, then
  `api.users.me()`; any 401 from the API client flips the app to signed-out.
- `web/src/components/SignIn.tsx`: white wordmark on the sky, one Google
  button linking to `signInUrl(returnTo)`; shows `auth_error` messages.
- `web/src/lib/auth.ts`: `authErrorMessage`, `withoutAuthError`, `initials`.
- `web/src/components/AccountMenu.tsx`: avatar menu with "ШІ-агенти",
  sign out and a two-step account deletion.
- The API client (`web/src/lib/api.ts`) sends cookies same-origin and the
  `X-Timezone` header; it never handles tokens.
