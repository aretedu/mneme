## mneme-web

The mneme UI: React + TypeScript + Vite. Talks only to the gateway from
[mneme-infra](../infra); in development Vite proxies `/api` to it
(`MNEME_API`, default `http://localhost:8000`), so no CORS is needed.

```
task install
task dev        # http://localhost:5173, needs `task up` in ../infra
task test
task build
```

Until sign-in exists the user id sent in `X-User-ID` is generated once and kept
in `localStorage`; click it in the header to switch users.
