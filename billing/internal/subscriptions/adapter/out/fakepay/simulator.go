package fakepay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme-billing/internal/subscriptions/domain"
	"github.com/aretedu/mneme-kit/auth"
	"github.com/aretedu/mneme-kit/httpx"
)

const maxBody = 4 << 10

type Billing interface {
	Checkout(ctx context.Context, userID, id uuid.UUID) (domain.Checkout, error)
	HandleWebhook(ctx context.Context, provider string, header http.Header, body []byte) error
	EndPeriodNow(ctx context.Context, userID uuid.UUID) error
}

type Router interface {
	Handle(pattern string, handler http.Handler)
}

type Simulator struct {
	provider *Provider
	billing  Billing
}

func NewSimulator(provider *Provider, billing Billing) *Simulator {
	return &Simulator{provider: provider, billing: billing}
}

func (s *Simulator) Routes(r Router) {
	r.Handle("GET /api/billing/fake/checkouts/{id}", handle(s.show))
	r.Handle("POST /api/billing/fake/checkouts/{id}", handle(s.submit))
	r.Handle("POST /api/billing/fake/end-period", handle(s.endPeriod))
}

func handle(fn httpx.HandlerFunc) http.Handler {
	return httpx.Handle(fn, mapError)
}

type cardResponse struct {
	Number string `json:"number"`
	Note   string `json:"note"`
}

type checkoutResponse struct {
	ID        uuid.UUID      `json:"id"`
	Plan      string         `json:"plan"`
	Period    string         `json:"period"`
	Amount    int64          `json:"amount"`
	Credit    int64          `json:"credit"`
	Currency  string         `json:"currency"`
	Status    string         `json:"status"`
	Failure   string         `json:"failure"`
	ExpiresAt time.Time      `json:"expiresAt"`
	Cards     []cardResponse `json:"cards"`
}

func (s *Simulator) show(w http.ResponseWriter, r *http.Request) error {
	c, err := s.checkout(r)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, toResponse(c))
}

type submitRequest struct {
	Card string `json:"card"`
}

func (s *Simulator) submit(w http.ResponseWriter, r *http.Request) error {
	c, err := s.checkout(r)
	if err != nil {
		return err
	}

	if c.Status != domain.CheckoutOpen {
		return httpx.NewError(http.StatusConflict, "this checkout is "+string(c.Status))
	}

	req, err := httpx.DecodeJSON[submitRequest](w, r, maxBody)
	if err != nil {
		return err
	}

	number := strings.NewReplacer(" ", "", "-", "").Replace(req.Card)
	if !validNumber(number) {
		return httpx.NewError(http.StatusUnprocessableEntity, "the card number is not valid")
	}

	event := s.provider.pay(c.ID, number)

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	header := http.Header{}
	header.Set(SignatureHeader, s.provider.Sign(body))

	if err := s.billing.HandleWebhook(r.Context(), Name, header, body); err != nil {
		return err
	}

	return s.show(w, r)
}

func (s *Simulator) endPeriod(w http.ResponseWriter, r *http.Request) error {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return err
	}

	if err := s.billing.EndPeriodNow(r.Context(), userID); err != nil {
		return err
	}

	httpx.NoContent(w)

	return nil
}

func (s *Simulator) checkout(r *http.Request) (domain.Checkout, error) {
	userID, err := auth.RequireUserID(r.Context())
	if err != nil {
		return domain.Checkout{}, err
	}

	id, ok := httpx.PathUUID(r, "id")
	if !ok {
		return domain.Checkout{}, domain.ErrNotFound
	}

	return s.billing.Checkout(r.Context(), userID, id)
}

func toResponse(c domain.Checkout) checkoutResponse {
	cards := make([]cardResponse, 0, len(Cards))
	for _, card := range Cards {
		cards = append(cards, cardResponse{Number: card.Number, Note: card.Note})
	}

	return checkoutResponse{
		ID:        c.ID,
		Plan:      string(c.Plan),
		Period:    string(c.Period),
		Amount:    c.Amount.Amount,
		Credit:    c.Credit,
		Currency:  c.Amount.Currency,
		Status:    string(c.Status),
		Failure:   c.Failure,
		ExpiresAt: c.ExpiresAt,
		Cards:     cards,
	}
}

func mapError(err error) *httpx.Error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, "checkout not found")
	case errors.Is(err, domain.ErrNoSubscription):
		return httpx.NewError(http.StatusConflict, domain.ErrNoSubscription.Error())
	}

	return nil
}
