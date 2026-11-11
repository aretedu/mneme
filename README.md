## mneme-web

The mneme UI: React + TypeScript + Vite. Talks only to the gateway from
[mneme-infra](../infra); in development Vite proxies `/api` and `/auth` to it
(`MNEME_API`, default `http://localhost:8000`), so the session cookie stays
first-party and no CORS is needed.

```
task install
task dev        # http://localhost:5173, needs `task up` in ../infra
task test
task build
```

Sign-in goes through Google (the mock provider locally): the app asks
`/auth/status` on load, shows the sign-in screen when there is no session, and
returns to it whenever the API answers 401. The avatar menu signs out or
deletes the account with everything in it.
