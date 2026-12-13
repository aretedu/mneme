# Integration points

| with | how | breaks if it changes |
| --- | --- | --- |
| cards | `deckops.Cards`, implemented by `internal/mneme/agent.go::agentDecks`; a `Locked` refusal means the AI lock | lock detection, deck tools |
| ai-agents | shares `deckops` with the MCP tools and SKILL.md with the prompt | both surfaces change together |
| users | calls `assistant.Group.DeleteUserData` through the `UserData` hook | account deletion stops if it fails |
| gateway | routes `/api/assistant/*` with the session | — |
| web `lib/api.ts` | the failed-call log feeds reports; `X-Timezone` picks the greeting | reports lose context |
| TypeSafe AI | `POST /v1/systemone`, model pinned to `jev-1.14.0`; classification and the reply gate | a new model needs both eval runs; down means templates only |
| Anthropic | Messages API with tools, `claude-haiku-5-5` | tool loop, refusals |
| webhook | `POST` text or Slack JSON with a link to `/reports?id=` | — |
