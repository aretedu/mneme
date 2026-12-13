package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme/internal/billing/subscriptions/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
)

type Querier interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	db      Querier
	queries *dbgen.Queries
}

var (
	_ usecase.Repository = (*Repository)(nil)
	_ usecase.Tx         = (*tx)(nil)
)

func NewRepository(db Querier) *Repository {
	return &Repository{db: db, queries: dbgen.New(db)}
}

func (r *Repository) InTx(ctx context.Context, fn func(usecase.Tx) error) error {
	dbTx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer func() { _ = dbTx.Rollback(ctx) }()

	if err := fn(&tx{q: r.queries.WithTx(dbTx)}); err != nil {
		return err
	}

	if err := dbTx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

func (r *Repository) Subscription(ctx context.Context, userID uuid.UUID) (*domain.Subscription, error) {
	return optional(r.queries.GetSubscription(ctx, userID))
}

func (r *Repository) Method(ctx context.Context, userID uuid.UUID) (*domain.Method, error) {
	return method(r.queries.GetMethod(ctx, userID))
}

func (r *Repository) Checkout(ctx context.Context, userID, id uuid.UUID) (domain.Checkout, error) {
	row, err := r.queries.GetCheckout(ctx, dbgen.GetCheckoutParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Checkout{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Checkout{}, fmt.Errorf("select checkout: %w", err)
	}

	return toCheckout(row), nil
}

func (r *Repository) InsertCheckout(ctx context.Context, c domain.Checkout) error {
	if err := r.queries.InsertCheckout(ctx, dbgen.InsertCheckoutParams{
		ID:          c.ID,
		UserID:      c.UserID,
		Plan:        string(c.Plan),
		Period:      string(c.Period),
		Price:       c.Price.Amount,
		Credit:      c.Credit,
		Amount:      c.Amount.Amount,
		Currency:    c.Amount.Currency,
		Status:      string(c.Status),
		Provider:    c.Provider,
		ProviderRef: c.ProviderRef,
		Url:         c.URL,
		Failure:     c.Failure,
		CreatedAt:   c.CreatedAt,
		ExpiresAt:   c.ExpiresAt,
		CompletedAt: c.CompletedAt,
	}); err != nil {
		return fmt.Errorf("insert checkout: %w", err)
	}

	return nil
}

func (r *Repository) Payments(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Payment, error) {
	rows, err := r.queries.ListPayments(ctx, dbgen.ListPaymentsParams{UserID: userID, Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select payments: %w", err)
	}

	return toPayments(rows), nil
}

func (r *Repository) Checkouts(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Checkout, error) {
	rows, err := r.queries.ListCheckouts(ctx, dbgen.ListCheckoutsParams{UserID: userID, Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select checkouts: %w", err)
	}

	out := make([]domain.Checkout, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCheckout(row))
	}

	return out, nil
}

func (r *Repository) Subscriptions(ctx context.Context, userIDs []uuid.UUID) ([]domain.Subscription, error) {
	rows, err := r.queries.ListSubscriptionsByUsers(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("select subscriptions: %w", err)
	}

	out := make([]domain.Subscription, 0, len(rows))
	for _, row := range rows {
		out = append(out, toSubscription(row))
	}

	return out, nil
}

func (r *Repository) LastPaid(ctx context.Context, userID uuid.UUID) (*domain.Payment, error) {
	row, err := r.queries.LastPaidPayment(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("select last payment: %w", err)
	}

	p := toPayment(row)

	return &p, nil
}

func (r *Repository) StalePayments(ctx context.Context, before time.Time, limit int) ([]domain.Payment, error) {
	rows, err := r.queries.StalePayments(ctx, dbgen.StalePaymentsParams{Before: before, MaxRows: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("select stale payments: %w", err)
	}

	return toPayments(rows), nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	var total int64
	err := r.InTx(ctx, func(t usecase.Tx) error {
		dbTx, ok := t.(*tx)
		if !ok {
			return fmt.Errorf("unexpected transaction type %T", t)
		}

		q := dbTx.q

		for _, del := range []func(context.Context, uuid.UUID) (int64, error){
			q.DeleteUserSubscription, q.DeleteUserMethod, q.DeleteUserCheckouts, q.DeleteUserPayments,
		} {
			n, err := del(ctx, userID)
			if err != nil {
				return fmt.Errorf("delete user billing data: %w", err)
			}

			total += n
		}

		return nil
	})

	return total, err
}

type tx struct {
	q *dbgen.Queries
}

func (t *tx) LockSubscription(ctx context.Context, userID uuid.UUID) (*domain.Subscription, error) {
	return optional(t.q.LockSubscription(ctx, userID))
}

func (t *tx) SaveSubscription(ctx context.Context, s domain.Subscription) error {
	if err := t.q.UpsertSubscription(ctx, dbgen.UpsertSubscriptionParams{
		UserID:            s.UserID,
		Plan:              string(s.Plan),
		Period:            string(s.Period),
		Status:            string(s.Status),
		PeriodStart:       s.PeriodStart,
		PeriodEnd:         s.PeriodEnd,
		CancelAtPeriodEnd: s.CancelAtPeriodEnd,
		NextPlan:          string(s.NextPlan),
		NextPeriod:        string(s.NextPeriod),
		Retries:           int32(s.Retries),
		NextAttemptAt:     s.NextAttemptAt,
		RenewingPaymentID: s.RenewingPaymentID,
		CreatedAt:         s.CreatedAt,
		UpdatedAt:         s.UpdatedAt,
	}); err != nil {
		return fmt.Errorf("save subscription: %w", err)
	}

	return nil
}

func (t *tx) ClaimDue(ctx context.Context, now time.Time, limit int) ([]domain.Subscription, error) {
	rows, err := t.q.ClaimDueSubscriptions(ctx, dbgen.ClaimDueSubscriptionsParams{Now: now, MaxRows: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("claim due subscriptions: %w", err)
	}

	subs := make([]domain.Subscription, 0, len(rows))
	for _, row := range rows {
		subs = append(subs, toSubscription(row))
	}

	return subs, nil
}

func (t *tx) LockCheckout(ctx context.Context, id uuid.UUID) (domain.Checkout, error) {
	row, err := t.q.LockCheckout(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Checkout{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Checkout{}, fmt.Errorf("lock checkout: %w", err)
	}

	return toCheckout(row), nil
}

func (t *tx) SaveCheckout(ctx context.Context, c domain.Checkout) error {
	if err := t.q.UpdateCheckout(ctx, dbgen.UpdateCheckoutParams{
		ID:          c.ID,
		Status:      string(c.Status),
		ProviderRef: c.ProviderRef,
		Failure:     c.Failure,
		CompletedAt: c.CompletedAt,
	}); err != nil {
		return fmt.Errorf("update checkout: %w", err)
	}

	return nil
}

func (t *tx) LockPayment(ctx context.Context, id uuid.UUID) (domain.Payment, error) {
	row, err := t.q.LockPayment(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Payment{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Payment{}, fmt.Errorf("lock payment: %w", err)
	}

	return toPayment(row), nil
}

func (t *tx) InsertPayment(ctx context.Context, p domain.Payment) error {
	if err := t.q.InsertPayment(ctx, dbgen.InsertPaymentParams{
		ID:          p.ID,
		UserID:      p.UserID,
		Kind:        string(p.Kind),
		Plan:        string(p.Plan),
		Period:      string(p.Period),
		Amount:      p.Amount.Amount,
		Currency:    p.Amount.Currency,
		Status:      string(p.Status),
		Provider:    p.Provider,
		ProviderRef: p.ProviderRef,
		Failure:     p.Failure,
		CheckoutID:  p.CheckoutID,
		CreatedAt:   p.CreatedAt,
		SettledAt:   p.SettledAt,
	}); err != nil {
		return fmt.Errorf("insert payment: %w", err)
	}

	return nil
}

func (t *tx) SavePayment(ctx context.Context, p domain.Payment) error {
	if err := t.q.UpdatePayment(ctx, dbgen.UpdatePaymentParams{
		ID:          p.ID,
		Status:      string(p.Status),
		ProviderRef: p.ProviderRef,
		Failure:     p.Failure,
		SettledAt:   p.SettledAt,
	}); err != nil {
		return fmt.Errorf("update payment: %w", err)
	}

	return nil
}

func (t *tx) Method(ctx context.Context, userID uuid.UUID) (*domain.Method, error) {
	return method(t.q.GetMethod(ctx, userID))
}

func (t *tx) SaveMethod(ctx context.Context, m domain.Method) error {
	if err := t.q.UpsertMethod(ctx, dbgen.UpsertMethodParams{
		UserID:    m.UserID,
		Provider:  m.Provider,
		Token:     m.Token,
		Label:     m.Label,
		CreatedAt: m.CreatedAt,
	}); err != nil {
		return fmt.Errorf("save payment method: %w", err)
	}

	return nil
}

func optional(row dbgen.Subscription, err error) (*domain.Subscription, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("select subscription: %w", err)
	}

	s := toSubscription(row)

	return &s, nil
}

func method(row dbgen.PaymentMethod, err error) (*domain.Method, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("select payment method: %w", err)
	}

	return &domain.Method{
		UserID: row.UserID, Provider: row.Provider, Token: row.Token, Label: row.Label, CreatedAt: row.CreatedAt,
	}, nil
}

func toSubscription(row dbgen.Subscription) domain.Subscription {
	return domain.Subscription{
		UserID:            row.UserID,
		Plan:              domain.PlanID(row.Plan),
		Period:            domain.Period(row.Period),
		Status:            domain.Status(row.Status),
		PeriodStart:       row.PeriodStart,
		PeriodEnd:         row.PeriodEnd,
		CancelAtPeriodEnd: row.CancelAtPeriodEnd,
		NextPlan:          domain.PlanID(row.NextPlan),
		NextPeriod:        domain.Period(row.NextPeriod),
		Retries:           int(row.Retries),
		NextAttemptAt:     row.NextAttemptAt,
		RenewingPaymentID: row.RenewingPaymentID,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

func toCheckout(row dbgen.Checkout) domain.Checkout {
	return domain.Checkout{
		ID:          row.ID,
		UserID:      row.UserID,
		Plan:        domain.PlanID(row.Plan),
		Period:      domain.Period(row.Period),
		Price:       domain.Money{Amount: row.Price, Currency: row.Currency},
		Credit:      row.Credit,
		Amount:      domain.Money{Amount: row.Amount, Currency: row.Currency},
		Status:      domain.CheckoutStatus(row.Status),
		Provider:    row.Provider,
		ProviderRef: row.ProviderRef,
		URL:         row.Url,
		Failure:     row.Failure,
		CreatedAt:   row.CreatedAt,
		ExpiresAt:   row.ExpiresAt,
		CompletedAt: row.CompletedAt,
	}
}

func toPayment(row dbgen.Payment) domain.Payment {
	return domain.Payment{
		ID:          row.ID,
		UserID:      row.UserID,
		Kind:        domain.PaymentKind(row.Kind),
		Plan:        domain.PlanID(row.Plan),
		Period:      domain.Period(row.Period),
		Amount:      domain.Money{Amount: row.Amount, Currency: row.Currency},
		Status:      domain.PaymentStatus(row.Status),
		Provider:    row.Provider,
		ProviderRef: row.ProviderRef,
		Failure:     row.Failure,
		CheckoutID:  row.CheckoutID,
		CreatedAt:   row.CreatedAt,
		SettledAt:   row.SettledAt,
	}
}

func toPayments(rows []dbgen.Payment) []domain.Payment {
	out := make([]domain.Payment, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPayment(row))
	}

	return out
}
