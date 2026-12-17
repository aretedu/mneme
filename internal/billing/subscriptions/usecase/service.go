package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
	"github.com/aretedu/mneme/kit/audit"
	"github.com/aretedu/mneme/kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme/internal/billing/subscriptions/usecase"

var (
	checkouts = telemetry.Counter(
		instrumentation, "mneme.billing.checkouts", "{checkout}", "Checkouts by plan and outcome",
	)
	renewals = telemetry.Counter(instrumentation, "mneme.billing.renewals", "{charge}", "Renewal charges by outcome")
)

type Settings struct {
	Catalog       domain.Catalog
	Calendar      domain.Calendar
	RetryDelays   []time.Duration
	CheckoutTTL   time.Duration
	ReturnURL     string
	PendingAfter  time.Duration
	RenewalBatch  int
	RenewalPeriod time.Duration
}

type Service struct {
	settings Settings
	repo     Repository
	provider Provider
	now      Clock
	audit    audit.Recorder
}

func NewService(settings Settings, repo Repository, provider Provider, now Clock) *Service {
	return &Service{settings: settings, repo: repo, provider: provider, now: now, audit: audit.Discard}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	if recorder != nil {
		s.audit = recorder
	}
}

func subscriptionSubject(userID uuid.UUID) audit.Subject {
	return audit.Subject{Type: "subscription", ID: userID.String()}
}

func (s *Service) Catalog() domain.Catalog {
	return s.settings.Catalog
}

func (s *Service) ProviderName() string {
	return s.provider.Name()
}

type Entitlements struct {
	Plan   domain.PlanID
	Limits domain.Limits
}

func (s *Service) Entitlements(ctx context.Context, userID uuid.UUID) (Entitlements, error) {
	sub, err := s.repo.Subscription(ctx, userID)
	if err != nil {
		return Entitlements{}, err
	}

	return s.entitlements(sub), nil
}

func (s *Service) entitlements(sub *domain.Subscription) Entitlements {
	id := domain.EffectivePlan(sub)

	plan, ok := s.settings.Catalog.Plan(id)
	if !ok {
		plan, _ = s.settings.Catalog.Plan(domain.Free)
	}

	return Entitlements{Plan: plan.ID, Limits: plan.Limits}
}

type Overview struct {
	Subscription *domain.Subscription
	Method       *domain.Method
	LastPayment  *domain.Payment
	Entitlements Entitlements
}

func (s *Service) Overview(ctx context.Context, userID uuid.UUID) (Overview, error) {
	sub, err := s.repo.Subscription(ctx, userID)
	if err != nil {
		return Overview{}, err
	}

	method, err := s.repo.Method(ctx, userID)
	if err != nil {
		return Overview{}, err
	}

	last, err := s.repo.LastPaid(ctx, userID)
	if err != nil {
		return Overview{}, err
	}

	if !sub.Current() {
		sub = nil
	}

	return Overview{Subscription: sub, Method: method, LastPayment: last, Entitlements: s.entitlements(sub)}, nil
}

func (s *Service) Quote(
	ctx context.Context, userID uuid.UUID, plan domain.PlanID, period domain.Period,
) (domain.Quote, error) {
	sub, err := s.repo.Subscription(ctx, userID)
	if err != nil {
		return domain.Quote{}, err
	}

	return domain.NewQuote(s.settings.Catalog, sub, plan, period, s.now())
}

func (s *Service) StartCheckout(
	ctx context.Context, userID uuid.UUID, plan domain.PlanID, period domain.Period,
) (domain.Checkout, error) {
	quote, err := s.Quote(ctx, userID, plan, period)
	if err != nil {
		return domain.Checkout{}, err
	}

	now := s.now()
	c := domain.Checkout{
		ID:        uuid.NewV7(),
		UserID:    userID,
		Plan:      plan,
		Period:    period,
		Price:     quote.Price,
		Credit:    quote.Credit,
		Amount:    quote.Amount,
		Status:    domain.CheckoutOpen,
		Provider:  s.provider.Name(),
		CreatedAt: now,
		ExpiresAt: now.Add(s.settings.CheckoutTTL),
	}

	session, err := s.provider.CreateCheckout(ctx, CheckoutRequest{
		ID:          c.ID,
		UserID:      userID,
		Amount:      c.Amount,
		Description: description(plan, period),
		ReturnURL:   s.settings.ReturnURL + "?checkout=" + c.ID.String(),
		ExpiresAt:   c.ExpiresAt,
	})
	if err != nil {
		return domain.Checkout{}, fmt.Errorf("create checkout at %s: %w", s.provider.Name(), err)
	}

	c.ProviderRef, c.URL = session.Ref, session.URL
	if err := s.repo.InsertCheckout(ctx, c); err != nil {
		return domain.Checkout{}, err
	}

	checkouts.Add(ctx, 1, metric.WithAttributes(
		attribute.String("plan", string(plan)), attribute.String("outcome", "started"),
	))
	s.audit.Record(ctx, userID, "checkout_started", audit.Subject{Type: "checkout", ID: c.ID.String()}, map[string]any{
		"plan": string(plan), "period": string(period), "amount": c.Amount.Amount, "currency": c.Amount.Currency,
	})

	return c, nil
}

func (s *Service) Checkout(ctx context.Context, userID, id uuid.UUID) (domain.Checkout, error) {
	c, err := s.repo.Checkout(ctx, userID, id)
	if err != nil {
		return domain.Checkout{}, err
	}

	c.Status = c.EffectiveStatus(s.now())

	return c, nil
}

func (s *Service) Payments(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Payment, error) {
	return s.repo.Payments(ctx, userID, limit)
}

func (s *Service) Cancel(ctx context.Context, userID uuid.UUID) error {
	err := s.change(ctx, userID, func(sub *domain.Subscription, now time.Time) error { return sub.Cancel(now) })
	if err == nil {
		s.audit.Record(ctx, userID, "cancelled", subscriptionSubject(userID), nil)
	}

	return err
}

func (s *Service) Resume(ctx context.Context, userID uuid.UUID) error {
	err := s.change(ctx, userID, func(sub *domain.Subscription, now time.Time) error { return sub.Resume(now) })
	if err == nil {
		s.audit.Record(ctx, userID, "resumed", subscriptionSubject(userID), nil)
	}

	return err
}

func (s *Service) Schedule(ctx context.Context, userID uuid.UUID, plan domain.PlanID, period domain.Period) error {
	err := s.change(ctx, userID, func(sub *domain.Subscription, now time.Time) error {
		return sub.Schedule(s.settings.Catalog, plan, period, now)
	})
	if err == nil {
		s.audit.Record(ctx, userID, "plan_scheduled", subscriptionSubject(userID), map[string]any{
			"plan": string(plan), "period": string(period),
		})
	}

	return err
}

func (s *Service) GrantPlan(ctx context.Context, userID uuid.UUID, plan domain.PlanID, until time.Time) error {
	if _, ok := s.settings.Catalog.Plan(plan); !ok || plan == domain.Free {
		return fmt.Errorf("%w: plan %q cannot be granted", domain.ErrInvalid, plan)
	}

	now := s.now()
	if !until.After(now) {
		return fmt.Errorf("%w: grant must end in the future", domain.ErrInvalid)
	}

	err := s.repo.InTx(ctx, func(tx Tx) error {
		prev, err := tx.LockSubscription(ctx, userID)
		if err != nil {
			return err
		}

		if prev != nil && prev.RenewingPaymentID != nil {
			return fmt.Errorf("%w: a renewal is in flight, try again later", domain.ErrInvalid)
		}

		period := domain.Month
		if prev.Current() && prev.Period != "" {
			period = prev.Period
		}

		granted := domain.Activate(prev, userID, plan, period, s.settings.Calendar, now)
		granted.PeriodEnd, granted.NextAttemptAt = until, until
		granted.CancelAtPeriodEnd = true

		return tx.SaveSubscription(ctx, granted)
	})
	if err != nil {
		return err
	}

	s.audit.Record(ctx, userID, "plan_granted", subscriptionSubject(userID), map[string]any{
		"plan": string(plan), "until": until.UTC().Format(time.RFC3339),
	})

	return nil
}

func (s *Service) Checkouts(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Checkout, error) {
	list, err := s.repo.Checkouts(ctx, userID, limit)
	if err != nil {
		return nil, err
	}

	now := s.now()
	for i := range list {
		list[i].Status = list[i].EffectiveStatus(now)
	}

	return list, nil
}

func (s *Service) Plans(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]domain.PlanID, error) {
	subs, err := s.repo.Subscriptions(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	out := make(map[uuid.UUID]domain.PlanID, len(userIDs))
	for _, id := range userIDs {
		out[id] = domain.Free
	}

	for i := range subs {
		out[subs[i].UserID] = domain.EffectivePlan(&subs[i])
	}

	return out, nil
}

func (s *Service) change(ctx context.Context, userID uuid.UUID, fn func(*domain.Subscription, time.Time) error) error {
	return s.repo.InTx(ctx, func(tx Tx) error {
		sub, err := tx.LockSubscription(ctx, userID)
		if err != nil {
			return err
		}

		if !sub.Current() {
			return domain.ErrNoSubscription
		}

		if err := fn(sub, s.now()); err != nil {
			return err
		}

		return tx.SaveSubscription(ctx, *sub)
	})
}

func (s *Service) HandleWebhook(ctx context.Context, provider string, header http.Header, body []byte) error {
	if provider != s.provider.Name() {
		return fmt.Errorf("%w: unknown provider %q", domain.ErrInvalid, provider)
	}

	event, err := s.provider.ParseWebhook(header, body)
	if err != nil {
		return fmt.Errorf("%w: %w", domain.ErrInvalid, err)
	}

	return s.HandleEvent(ctx, event)
}

func (s *Service) HandleEvent(ctx context.Context, event Event) error {
	switch event.Kind {
	case EventCheckoutPaid:
		return s.checkoutPaid(ctx, event)
	case EventCheckoutFailed:
		return s.checkoutFailed(ctx, event)
	case EventChargeSucceeded:
		return s.settle(ctx, event.PaymentID, ChargeResult{Ref: event.Ref, Status: ChargeSucceeded})
	case EventChargeFailed:
		return s.settle(
			ctx, event.PaymentID, ChargeResult{Ref: event.Ref, Status: ChargeFailed, Failure: event.Failure},
		)
	}

	return fmt.Errorf("%w: unknown event %q", domain.ErrInvalid, event.Kind)
}

func (s *Service) checkoutPaid(ctx context.Context, event Event) error {
	var (
		plan domain.PlanID
		paid domain.Checkout
	)

	err := s.repo.InTx(ctx, func(tx Tx) error {
		c, err := tx.LockCheckout(ctx, event.CheckoutID)
		if err != nil {
			return err
		}

		if c.Status == domain.CheckoutPaid {
			return nil
		}

		now := s.now()

		sub, err := tx.LockSubscription(ctx, c.UserID)
		if err != nil {
			return err
		}

		if sub != nil && sub.RenewingPaymentID != nil {
			slog.WarnContext(ctx, "checkout paid while a renewal is in flight",
				"user_id", c.UserID, "payment_id", *sub.RenewingPaymentID)
		}

		checkoutID := c.ID
		if err := tx.InsertPayment(ctx, domain.Payment{
			ID:          uuid.NewV7(),
			UserID:      c.UserID,
			Kind:        domain.PaymentCheckout,
			Plan:        c.Plan,
			Period:      c.Period,
			Amount:      c.Amount,
			Status:      domain.PaymentSucceeded,
			Provider:    c.Provider,
			ProviderRef: event.Ref,
			CheckoutID:  &checkoutID,
			CreatedAt:   now,
			SettledAt:   &now,
		}); err != nil {
			return err
		}

		if event.MethodToken != "" {
			method := domain.Method{
				UserID: c.UserID, Provider: c.Provider, Token: event.MethodToken,
				Label: event.MethodLabel, CreatedAt: now,
			}
			if err := tx.SaveMethod(ctx, method); err != nil {
				return err
			}
		}

		activated := domain.Activate(sub, c.UserID, c.Plan, c.Period, s.settings.Calendar, now)
		if err := tx.SaveSubscription(ctx, activated); err != nil {
			return err
		}

		c.Status, c.CompletedAt, c.Failure = domain.CheckoutPaid, &now, ""
		if event.Ref != "" {
			c.ProviderRef = event.Ref
		}

		plan, paid = c.Plan, c

		return tx.SaveCheckout(ctx, c)
	})
	if err == nil && plan != "" {
		checkouts.Add(ctx, 1, metric.WithAttributes(
			attribute.String("plan", string(plan)), attribute.String("outcome", "paid"),
		))
		s.audit.Record(ctx, paid.UserID, "checkout_paid", audit.Subject{Type: "checkout", ID: paid.ID.String()},
			map[string]any{
				"plan": string(paid.Plan), "period": string(paid.Period),
				"amount": paid.Amount.Amount, "currency": paid.Amount.Currency,
			})
	}

	return err
}

func (s *Service) checkoutFailed(ctx context.Context, event Event) error {
	var failed *domain.Checkout

	err := s.repo.InTx(ctx, func(tx Tx) error {
		c, err := tx.LockCheckout(ctx, event.CheckoutID)
		if err != nil {
			return err
		}

		if c.Status != domain.CheckoutOpen {
			return nil
		}

		now := s.now()
		c.Status, c.CompletedAt, c.Failure = domain.CheckoutFailed, &now, event.Failure
		checkouts.Add(ctx, 1, metric.WithAttributes(
			attribute.String("plan", string(c.Plan)), attribute.String("outcome", "failed"),
		))

		failed = &c

		return tx.SaveCheckout(ctx, c)
	})
	if err == nil && failed != nil {
		s.audit.Record(ctx, failed.UserID, "checkout_failed", audit.Subject{Type: "checkout", ID: failed.ID.String()},
			map[string]any{"plan": string(failed.Plan), "failure": failed.Failure})
	}

	return err
}

type renewal struct {
	payment domain.Payment
	token   string
}

func (s *Service) RenewDue(ctx context.Context) (int, error) {
	var due []renewal

	err := s.repo.InTx(ctx, func(tx Tx) error {
		now := s.now()

		subs, err := tx.ClaimDue(ctx, now, s.settings.RenewalBatch)
		if err != nil {
			return err
		}

		for _, sub := range subs {
			r, err := s.beginRenewal(ctx, tx, sub, now)
			if err != nil {
				return err
			}

			if r != nil {
				due = append(due, *r)
			}
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	stale, err := s.repo.StalePayments(ctx, s.now().Add(-s.settings.PendingAfter), s.settings.RenewalBatch)
	if err != nil {
		return 0, err
	}

	for _, p := range stale {
		method, err := s.repo.Method(ctx, p.UserID)
		if err != nil {
			return 0, err
		}

		token := ""
		if s.chargeable(method) {
			token = method.Token
		}

		due = append(due, renewal{payment: p, token: token})
	}

	for _, r := range due {
		s.charge(ctx, r)
	}

	return len(due), nil
}

func (s *Service) beginRenewal(ctx context.Context, tx Tx, sub domain.Subscription, now time.Time) (*renewal, error) {
	if !sub.BeginRenewal(now) {
		return nil, tx.SaveSubscription(ctx, sub)
	}

	method, err := tx.Method(ctx, sub.UserID)
	if err != nil {
		return nil, err
	}

	price, err := s.settings.Catalog.Price(sub.Plan, sub.Period)
	if !s.chargeable(method) || err != nil {
		slog.WarnContext(ctx, "subscription ended without a way to renew",
			"user_id", sub.UserID, "has_method", method != nil, "provider", s.provider.Name(), "err", err)
		sub.End(now)

		return nil, tx.SaveSubscription(ctx, sub)
	}

	p := domain.Payment{
		ID:        uuid.NewV7(),
		UserID:    sub.UserID,
		Kind:      domain.PaymentRenewal,
		Plan:      sub.Plan,
		Period:    sub.Period,
		Amount:    price,
		Status:    domain.PaymentPending,
		Provider:  s.provider.Name(),
		CreatedAt: now,
	}
	if err := tx.InsertPayment(ctx, p); err != nil {
		return nil, err
	}

	sub.RenewingPaymentID = &p.ID
	if err := tx.SaveSubscription(ctx, sub); err != nil {
		return nil, err
	}

	return &renewal{payment: p, token: method.Token}, nil
}

func (s *Service) chargeable(method *domain.Method) bool {
	return method != nil && method.Provider == s.provider.Name()
}

func (s *Service) charge(ctx context.Context, r renewal) {
	result := ChargeResult{Status: ChargeFailed, Failure: "no payment method"}

	if r.token != "" {
		var err error

		result, err = s.provider.Charge(ctx, ChargeRequest{
			PaymentID:   r.payment.ID,
			UserID:      r.payment.UserID,
			Token:       r.token,
			Amount:      r.payment.Amount,
			Description: description(r.payment.Plan, r.payment.Period),
		})
		if err != nil {
			slog.ErrorContext(ctx, "renewal charge failed to reach the provider; it will be retried",
				"payment_id", r.payment.ID, "err", err)
			renewals.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", "error")))

			return
		}
	}

	if err := s.settle(ctx, r.payment.ID, result); err != nil {
		slog.ErrorContext(ctx, "settle renewal", "payment_id", r.payment.ID, "err", err)
	}
}

func (s *Service) settle(ctx context.Context, paymentID uuid.UUID, result ChargeResult) error {
	if result.Status == ChargePending {
		renewals.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", string(ChargePending))))
		return nil
	}

	var settled *domain.Payment

	err := s.repo.InTx(ctx, func(tx Tx) error {
		p, err := tx.LockPayment(ctx, paymentID)
		if err != nil {
			return err
		}

		if p.Status != domain.PaymentPending {
			return nil
		}

		now := s.now()

		p.SettledAt = &now
		if result.Ref != "" {
			p.ProviderRef = result.Ref
		}

		if result.Status == ChargeSucceeded {
			p.Status = domain.PaymentSucceeded
		} else {
			p.Status, p.Failure = domain.PaymentFailed, result.Failure
		}

		if err := tx.SavePayment(ctx, p); err != nil {
			return err
		}

		renewals.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", string(p.Status))))

		settled = &p

		sub, err := tx.LockSubscription(ctx, p.UserID)
		if err != nil {
			return err
		}

		if sub == nil || sub.RenewingPaymentID == nil || *sub.RenewingPaymentID != p.ID {
			if p.Status == domain.PaymentSucceeded {
				slog.WarnContext(ctx, "renewal succeeded for a subscription that moved on; refund it by hand",
					"payment_id", p.ID, "user_id", p.UserID)
			}

			return nil
		}

		if p.Status == domain.PaymentSucceeded {
			sub.Renewed(s.settings.Calendar, now)
		} else {
			sub.RenewalFailed(s.settings.RetryDelays, now)
		}

		return tx.SaveSubscription(ctx, *sub)
	})
	if err == nil && settled != nil {
		kind := "renewal_charged"
		if settled.Status != domain.PaymentSucceeded {
			kind = "renewal_failed"
		}

		subject := audit.Subject{Type: "payment", ID: settled.ID.String()}
		s.audit.Record(ctx, settled.UserID, kind, subject, map[string]any{
			"plan": string(settled.Plan), "amount": settled.Amount.Amount, "currency": settled.Amount.Currency,
			"failure": settled.Failure,
		})
	}

	return err
}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.settings.RenewalPeriod)
	defer ticker.Stop()

	for {
		if n, err := s.RenewDue(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}

			slog.ErrorContext(ctx, "renew due subscriptions", "err", err)
		} else if n > 0 {
			slog.InfoContext(ctx, "renewals processed", "count", n)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (s *Service) EndPeriodNow(ctx context.Context, userID uuid.UUID) error {
	err := s.repo.InTx(ctx, func(tx Tx) error {
		sub, err := tx.LockSubscription(ctx, userID)
		if err != nil {
			return err
		}

		if !sub.Current() {
			return domain.ErrNoSubscription
		}

		now := s.now()
		if sub.Status == domain.Active {
			sub.PeriodEnd = now
		}

		sub.NextAttemptAt = now
		sub.UpdatedAt = now

		return tx.SaveSubscription(ctx, *sub)
	})
	if err != nil {
		return err
	}

	s.audit.Record(ctx, userID, "period_ended", subscriptionSubject(userID), nil)

	_, err = s.RenewDue(ctx)

	return err
}

func (s *Service) DeleteUserData(ctx context.Context, userID uuid.UUID) (int64, error) {
	method, err := s.repo.Method(ctx, userID)
	if err != nil {
		return 0, err
	}

	if s.chargeable(method) {
		if err := s.provider.ForgetMethod(ctx, method.Token); err != nil {
			return 0, fmt.Errorf("forget payment method: %w", err)
		}
	}

	n, err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		return 0, err
	}

	if eraser, ok := s.audit.(interface {
		DeleteUser(ctx context.Context, userID uuid.UUID) (int64, error)
	}); ok {
		if _, err := eraser.DeleteUser(ctx, userID); err != nil {
			return 0, err
		}
	}

	return n, nil
}

func description(plan domain.PlanID, period domain.Period) string {
	return fmt.Sprintf("mneme %s, %s", plan, period)
}
