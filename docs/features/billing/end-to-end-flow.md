# End-to-end flow

1. The user opens «підписка» from the account menu (`/billing`); the page loads plans, the
   current subscription, the last succeeded payment (date and amount) and the payment history
   (20 rows, «показати ще» asks for 20 more up to 100).
2. «оформити» / «перейти й доплатити» → `POST /api/billing/checkouts`. billing quotes the price
   (minus unused days on an upgrade), asks the provider for a checkout and returns its `url`.
3. The browser goes to the url. With the fake provider that is `/billing/fake-checkout/{id}`: the
   user enters a test card; the simulator signs a webhook body and hands it to billing exactly as a
   real provider's webhook would be handled.
4. `checkout.paid` → one transaction: checkout paid, payment row, saved method, subscription
   active from now. Repeated webhooks change nothing.
5. The page returns to `/billing?checkout={id}`, polls the checkout and shows the result.
6. drive and assistant ask `EntitlementService` on each upload or AI request, so limits change at once.
7. At period end the renewal worker charges the saved method. Failure → past due with retries
   (1d, 3d, 5d) and a «оплатити зараз» button; after the last failure the plan ends.
8. Cancel keeps the plan until the period end; a scheduled downgrade is applied at renewal.
9. Deleting the account runs the billing hook first, so no renewal runs after it.
