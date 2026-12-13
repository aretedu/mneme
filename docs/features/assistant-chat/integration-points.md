# Integration points

| with | how | breaks if it changes |
| --- | --- | --- |
| cards | gRPC `mneme.cards.v1.AgentService` through `deckops.Ops`; `FailedPrecondition` means the AI lock | lock detection, deck tools |
| ai-agents | shares `deckops` with the MCP tools and SKILL.md with the prompt | both surfaces change together |
| users | calls `mneme.assistant.v1.UserDataService/DeleteUserData` (`MNEME_ASSISTANT_GRPC_TARGET`) | account deletion fails if the assistant is down |
| gateway | routes `/api/assistant/*` with the session | — |
| web `lib/api.ts` | the failed-call log feeds reports; `X-Timezone` picks the greeting | reports lose context |
| TypeSafe AI | `POST /v1/systemone`, model pinned to `jev-1.14.0`; classification and the reply gate | a new model needs both eval runs; down means templates only |
| Anthropic | Messages API with tools, `claude-haiku-5-5` | tool loop, refusals |
| webhook | `POST` text or Slack JSON with a link to `/reports?id=` | — |
