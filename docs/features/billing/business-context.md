# Business context

- Free stays useful: 128 MiB, 50 editor requests and 100 chat messages a day.
- Plus ($1/month, $10/year): 2 GiB, ×3 AI. Pro ($5/month, $50/year): 10 GiB, ×10 AI.
- AI is metered as daily request counts, not tokens or credits (owner's choice, 2026-12-02).
- The owner has not chosen a payment provider yet; the design is provider-neutral so a Stripe or a
  Ukrainian provider (LiqPay, WayForPay, monobank) adapter can be added without touching the rest.
- Downgrades never delete files: an over-quota library only blocks new uploads.
- Prices and limits are configuration, not code.
