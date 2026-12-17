package rest

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
	"github.com/aretedu/mneme/kit/auth"
	"github.com/aretedu/mneme/kit/httpx"
)

const (
	maxBody         = 4 << 10
	maxWebhookBody  = 64 << 10
	defaultPayments = 20
	maxPayments     = 100
)

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Handler struct {
	billing *usecase.Service
}

func NewHandler(billing *usecase.Service) *Handler {
	return &Handler{billing: billing}
}

func (h *Handler) Routes(r Router) {
	r.Handle("GET /api/billing/plans", handle(h.plans))
	r.Handle("GET /api/billing/subscription", handle(h.subscription))
	r.Handle("POST /api/billing/quote", handle(h.quote))
	r.Handle("POST /api/billing/checkouts", handle(h.startCheckout))
	r.Handle("GET /api/billing/checkouts/{id}", handle(h.checkout))
	r.Handle("POST /api/billing/subscription/cancel", handle(h.cancel))
	r.Handle("POST /api/billing/subscription/resume", handle(h.resume))
	r.Handle("POST /api/billing/subscription/schedule", handle(h.schedule))
	r.Handle("GET /api/billing/payments", handle(h.payments))
}

func (h *Handler) PublicRoutes(mux *http.ServeMux) {
	mux.Handle("POST /api/billing/webhooks/{provider}", handle(h.webhook))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type limitsResponse struct {
	StorageBytes  int64 `json:"storageBytes"`
	AIDailyMicros int64 `json:"aiDailyMicros"`
}

type planResponse struct {
	ID     string           `json:"id"`
	Limits limitsResponse   `json:"limits"`
	Prices map[string]int64 `json:"prices"`
}

type plansResponse struct {
	Currency string         `json:"currency"`
	Provider string         `json:"provider"`
	Plans    []planResponse `json:"plans"`
}

func (h *Handler) plans(w http.ResponseWriter, _ *http.Request) error {
	catalog := h.billing.Catalog()

	out := plansResponse{Currency: catalog.Currency(), Provider: h.billing.ProviderName(), Plans: []planResponse{}}
	for _, p := range catalog.Plans() {
		prices := map[string]int64{}
		for period, amount := range p.Prices {
			prices[string(period)] = amount
		}

		out.Plans = append(out.Plans, planResponse{ID: string(p.ID), Limits: toLimits(p.Limits), Prices: prices})
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

type nextResponse struct {
	Plan   string `json:"plan"`
	Period string `json:"period"`
}

type subscriptionResponse struct {
	Plan              string        `json:"plan"`
	Period            string        `json:"period"`
	Status            string        `json:"status"`
	PeriodStart       time.Time     `json:"periodStart"`
	PeriodEnd         time.Time     `json:"periodEnd"`
	CancelAtPeriodEnd bool          `json:"cancelAtPeriodEnd"`
	Next              *nextResponse `json:"next"`
	RetryAt           *time.Time    `json:"retryAt"`
	Retries           int           `json:"retries"`
}

type overviewResponse struct {
	Plan         string                `json:"plan"`
	Limits       limitsResponse        `json:"limits"`
	Subscription *subscriptionResponse `json:"subscription"`
	Method       *string               `json:"method"`
	LastPayment  *lastPaymentResponse  `json:"lastPayment"`
}

type lastPaymentResponse struct {
	Plan     string    `json:"plan"`
	Period   string    `json:"period"`
	Amount   int64     `json:"amount"`
	Currency string    `json:"currency"`
	PaidAt   time.Time `json:"paidAt"`
}

func (h *Handler) subscription(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	o, err := h.billing.Overview(r.Context(), userID)
	if err != nil {
		return err
	}

	out := overviewResponse{Plan: string(o.Entitlements.Plan), Limits: toLimits(o.Entitlements.Limits)}
	if o.Method != nil {
		out.Method = &o.Method.Label
	}

	if p := o.LastPayment; p != nil {
		paid := p.CreatedAt
		if p.SettledAt != nil {
			paid = *p.SettledAt
		}

		out.LastPayment = &lastPaymentResponse{
			Plan: string(p.Plan), Period: string(p.Period),
			Amount: p.Amount.Amount, Currency: p.Amount.Currency, PaidAt: paid,
		}
	}

	if s := o.Subscription; s != nil {
		sub := &subscriptionResponse{
			Plan:              string(s.Plan),
			Period:            string(s.Period),
			Status:            string(s.Status),
			PeriodStart:       s.PeriodStart,
			PeriodEnd:         s.PeriodEnd,
			CancelAtPeriodEnd: s.CancelAtPeriodEnd,
			Retries:           s.Retries,
		}
		if s.NextPlan != "" {
			sub.Next = &nextResponse{Plan: string(s.NextPlan), Period: string(s.NextPeriod)}
		}

		if s.Status == domain.PastDue {
			retry := s.NextAttemptAt
			sub.RetryAt = &retry
		}

		out.Subscription = sub
	}

	return httpx.WriteJSON(w, http.StatusOK, out)
}

type planRequest struct {
	Plan   string `json:"plan"`
	Period string `json:"period"`
}

func (p planRequest) parse() (domain.PlanID, domain.Period, error) {
	plan, err := domain.ParsePlan(p.Plan)
	if err != nil {
		return "", "", err
	}

	if plan == domain.Free {
		return plan, domain.Month, nil
	}

	period, err := domain.ParsePeriod(p.Period)

	return plan, period, err
}

type quoteResponse struct {
	Price    int64  `json:"price"`
	Credit   int64  `json:"credit"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

func (h *Handler) quote(w http.ResponseWriter, r *http.Request) error {
	userID, plan, period, err := h.planInput(w, r)
	if err != nil {
		return err
	}

	q, err := h.billing.Quote(r.Context(), userID, plan, period)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, quoteResponse{
		Price: q.Price.Amount, Credit: q.Credit, Amount: q.Amount.Amount, Currency: q.Amount.Currency,
	})
}

type checkoutResponse struct {
	ID        uuid.UUID `json:"id"`
	URL       string    `json:"url"`
	Plan      string    `json:"plan"`
	Period    string    `json:"period"`
	Amount    int64     `json:"amount"`
	Credit    int64     `json:"credit"`
	Currency  string    `json:"currency"`
	Status    string    `json:"status"`
	Failure   string    `json:"failure"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (h *Handler) startCheckout(w http.ResponseWriter, r *http.Request) error {
	userID, plan, period, err := h.planInput(w, r)
	if err != nil {
		return err
	}

	c, err := h.billing.StartCheckout(r.Context(), userID, plan, period)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, toCheckout(c))
}

func (h *Handler) checkout(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.ErrNotFound
	}

	c, err := h.billing.Checkout(r.Context(), userID, id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toCheckout(c))
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	if err := h.billing.Cancel(r.Context(), userID); err != nil {
		return err
	}

	return h.subscription(w, r)
}

func (h *Handler) resume(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	if err := h.billing.Resume(r.Context(), userID); err != nil {
		return err
	}

	return h.subscription(w, r)
}

func (h *Handler) schedule(w http.ResponseWriter, r *http.Request) error {
	userID, plan, period, err := h.planInput(w, r)
	if err != nil {
		return err
	}

	if err := h.billing.Schedule(r.Context(), userID, plan, period); err != nil {
		return err
	}

	return h.subscription(w, r)
}

type paymentResponse struct {
	ID        uuid.UUID  `json:"id"`
	Kind      string     `json:"kind"`
	Plan      string     `json:"plan"`
	Period    string     `json:"period"`
	Amount    int64      `json:"amount"`
	Currency  string     `json:"currency"`
	Status    string     `json:"status"`
	Failure   string     `json:"failure"`
	CreatedAt time.Time  `json:"createdAt"`
	SettledAt *time.Time `json:"settledAt"`
}

func (h *Handler) payments(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	limit := defaultPayments

	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxPayments {
			return httpx.NewError(http.StatusBadRequest, "limit must be 1-100")
		}

		limit = n
	}

	list, err := h.billing.Payments(r.Context(), userID, limit)
	if err != nil {
		return err
	}

	out := make([]paymentResponse, 0, len(list))
	for _, p := range list {
		out = append(out, paymentResponse{
			ID: p.ID, Kind: string(p.Kind), Plan: string(p.Plan), Period: string(p.Period),
			Amount: p.Amount.Amount, Currency: p.Amount.Currency, Status: string(p.Status),
			Failure: p.Failure, CreatedAt: p.CreatedAt, SettledAt: p.SettledAt,
		})
	}

	return httpx.WriteJSON(w, http.StatusOK, map[string]any{"payments": out})
}

func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) error {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBody))
	if err != nil {
		return httpx.NewError(http.StatusRequestEntityTooLarge, "webhook body is too large")
	}

	if err := h.billing.HandleWebhook(r.Context(), r.PathValue("provider"), r.Header, body); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func (h *Handler) planInput(w http.ResponseWriter, r *http.Request) (uuid.UUID, domain.PlanID, domain.Period, error) {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return uuid.UUID{}, "", "", err
	}

	req, err := httpx.DecodeJSON[planRequest](w, r, maxBody)
	if err != nil {
		return uuid.UUID{}, "", "", err
	}

	plan, period, err := req.parse()

	return userID, plan, period, err
}

func toLimits(l domain.Limits) limitsResponse {
	return limitsResponse{StorageBytes: l.StorageBytes, AIDailyMicros: l.AIDailyMicros}
}

func toCheckout(c domain.Checkout) checkoutResponse {
	return checkoutResponse{
		ID: c.ID, URL: c.URL, Plan: string(c.Plan), Period: string(c.Period),
		Amount: c.Amount.Amount, Credit: c.Credit, Currency: c.Amount.Currency,
		Status: string(c.Status), Failure: c.Failure, ExpiresAt: c.ExpiresAt,
	}
}

func mapError(err error) *httpx.Error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrInvalid):
		return httpx.NewError(http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrSamePlan), errors.Is(err, domain.ErrScheduleOnly),
		errors.Is(err, domain.ErrNeedsCheckout), errors.Is(err, domain.ErrNoSubscription),
		errors.Is(err, domain.ErrNotCancelled):
		return httpx.NewError(http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrSalesClosed):
		return httpx.NewError(http.StatusConflict, domain.ErrSalesClosed.Error())
	}

	return nil
}
