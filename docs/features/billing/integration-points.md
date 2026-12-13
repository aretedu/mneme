# Integration points

- gRPC `mneme.billing.v1.EntitlementService/GetEntitlements` ← drive (upload, usage), assistant (editor, chat).
- gRPC `mneme.billing.v1.UserDataService/DeleteUserData` ← users, first deletion hook.
- HTTP `POST /api/billing/webhooks/{provider}` ← payment provider, routed by Caddy without auth.
- Provider port `usecase.Provider` → today `fakepay`; a real provider is a new adapter.
