# Known gotchas

- `MNEME_IDENTITY_PUBLIC_ORIGIN` must match the address in the browser: it is
  the OAuth redirect base and the only `Origin` allowed to write. With Vite on
  :5173 set it to `http://localhost:5173`.
- Locally the "Google" issuer is the mock at `http://oidc.localhost:8090/google`;
  the container resolves `oidc.localhost` through `extra_hosts`.
- `/auth/status` is not behind `forward_auth`; it reads the cookie itself and
  clears it when the session is gone.
- Delete hooks run one by one before the user row is deleted. A failing hook
  stops the deletion with the account still present, but the hooks that ran
  before it have already removed their data; every hook is idempotent, so the
  user can simply retry.
- Test proxies that inject `X-User-ID` must also stub `/auth/status`, or the
  web app shows the sign-in page.
