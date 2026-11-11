## mneme-web

The mneme UI: React + TypeScript + Vite. Talks only to the gateway from
[mneme-infra](../infra), which also builds this repo and serves it on
http://localhost. With hot reload Vite proxies `/api` and `/auth` to the gateway
(`MNEME_API`, default `http://localhost`), so the session cookie stays
first-party and no CORS is needed; set `MNEME_PUBLIC_ORIGIN=http://localhost:5173`
in the infra `.env` so sign-in returns to the dev server.

```
task install
task dev        # http://localhost:5173 with hot reload, needs `task up` in ../infra
task test
task build
```

Sign-in goes through Google (the mock provider locally): the app asks
`/auth/status` on load, shows the sign-in screen when there is no session, and
returns to it whenever the API answers 401. The avatar menu signs out or
deletes the account with everything in it.
