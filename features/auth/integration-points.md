# Integration points

| with | how | breaks if changed |
| --- | --- | --- |
| gateway | `forward_auth` → `GET /auth/session`, header `X-User-ID` | every `/api` route |
| cards | gRPC `UserService.BatchGetUsers` for author names in the registry | registry author labels |
| billing, cards, assistant, drive | gRPC `UserDataService/DeleteUserData` on account deletion | account deletion leaves data behind |
| agents | same `users` database and `/auth/agent` check for MCP | MCP access ([ai-agents](../ai-agents/FEATURE.md)) |
| web | `/auth/status`, `/auth/google/login?return_to=`, `/api/users/me` | the app shell |
