# Frontend structure

- `web/src/components/BillingPage.tsx` — current plan, past-due warning, plan cards with a period
  switch, last payment date, payment history with an empty state and «показати ще», cancel dialog, checkout result polling, test-mode banner.
- `web/src/components/FakeCheckoutPage.tsx` — the fake provider's checkout page.
- `web/src/lib/billing.ts` — names, prices, the plan action rule mirroring the server, failure texts.
- `web/src/billing.css` — styles of both pages.
- Routes `/billing[?checkout=id]` and `/billing/fake-checkout/{id}` in `web/src/lib/route.ts`;
  the account menu links to `/billing`.
