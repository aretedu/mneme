package fakepay_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-billing/internal/subscriptions/adapter/out/fakepay"
	"github.com/aretedu/mneme-billing/internal/subscriptions/domain"
	"github.com/aretedu/mneme-billing/internal/subscriptions/usecase"
	"github.com/aretedu/mneme-kit/auth"
)

type billing struct {
	provider *fakepay.Provider
	checkout domain.Checkout
	events   []usecase.Event
	ended    int
}

func (b *billing) Checkout(_ context.Context, userID, id uuid.UUID) (domain.Checkout, error) {
	if id != b.checkout.ID || userID != b.checkout.UserID {
		return domain.Checkout{}, domain.ErrNotFound
	}

	return b.checkout, nil
}

func (b *billing) HandleWebhook(_ context.Context, _ string, header http.Header, body []byte) error {
	event, err := b.provider.ParseWebhook(header, body)
	if err != nil {
		return err
	}

	b.events = append(b.events, event)
	if event.Kind == usecase.EventCheckoutPaid {
		b.checkout.Status = domain.CheckoutPaid
	}

	return nil
}

func (b *billing) EndPeriodNow(context.Context, uuid.UUID) error {
	b.ended++
	return nil
}

func setup(t *testing.T) (*billing, http.Handler) {
	t.Helper()
	p, err := fakepay.New("test-secret-0123456789")
	require.NoError(t, err)
	b := &billing{provider: p, checkout: domain.Checkout{
		ID: uuid.NewV7(), UserID: uuid.NewV7(), Plan: domain.Plus, Period: domain.Month,
		Amount: domain.Money{Amount: 100, Currency: "USD"}, Status: domain.CheckoutOpen, ExpiresAt: time.Now().Add(time.Hour),
	}}
	mux := http.NewServeMux()
	fakepay.NewSimulator(p, b).Routes(mux)

	return b, mux
}

func do(h http.Handler, user uuid.UUID, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(auth.WithUserID(req.Context(), user))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func TestPayWithTestCard(t *testing.T) {
	b, h := setup(t)
	path := "/api/billing/fake/checkouts/" + b.checkout.ID.String()
	rec := do(h, b.checkout.UserID, http.MethodGet, path, "")
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "4242424242424242")

	rec = do(h, b.checkout.UserID, http.MethodPost, path, `{"card":"4242 4242 4242 4242"}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Len(t, b.events, 1)
	assert.Equal(t, usecase.EventCheckoutPaid, b.events[0].Kind)
	assert.True(t, strings.HasPrefix(b.events[0].MethodToken, "fake_pm_4242_"))
	assert.Equal(t, "Visa •••• 4242", b.events[0].MethodLabel)

	rec = do(h, b.checkout.UserID, http.MethodPost, path, `{"card":"4242424242424242"}`)
	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestDeclinedCardAndValidation(t *testing.T) {
	b, h := setup(t)
	path := "/api/billing/fake/checkouts/" + b.checkout.ID.String()
	assert.Equal(t, http.StatusUnprocessableEntity, do(h, b.checkout.UserID, http.MethodPost, path, `{"card":"4242424242424241"}`).Code)
	assert.Equal(t, http.StatusNotFound, do(h, uuid.NewV7(), http.MethodPost, path, `{"card":"4242424242424242"}`).Code)

	rec := do(h, b.checkout.UserID, http.MethodPost, path, `{"card":"4000000000000002"}`)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, b.events, 1)
	assert.Equal(t, usecase.EventCheckoutFailed, b.events[0].Kind)
	assert.Equal(t, "card_declined", b.events[0].Failure)
}

func TestEndPeriod(t *testing.T) {
	b, h := setup(t)
	assert.Equal(t, http.StatusNoContent, do(h, b.checkout.UserID, http.MethodPost, "/api/billing/fake/end-period", "").Code)
	assert.Equal(t, 1, b.ended)
}

func TestChargeIsIdempotentAndFollowsTheCard(t *testing.T) {
	p, err := fakepay.New("test-secret-0123456789")
	require.NoError(t, err)
	ctx := context.Background()
	req := usecase.ChargeRequest{PaymentID: uuid.NewV7(), Token: "fake_pm_4242_x", Amount: domain.Money{Amount: 100, Currency: "USD"}}
	first, err := p.Charge(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, usecase.ChargeSucceeded, first.Status)
	again, err := p.Charge(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, first, again)

	declined, err := p.Charge(ctx, usecase.ChargeRequest{PaymentID: uuid.NewV7(), Token: "fake_pm_0341_x"})
	require.NoError(t, err)
	assert.Equal(t, usecase.ChargeFailed, declined.Status)
	assert.Equal(t, "card_declined", declined.Failure)

	_, err = p.Charge(ctx, usecase.ChargeRequest{PaymentID: uuid.NewV7(), Token: "tok_live"})
	require.Error(t, err)
}

func TestWebhookSignature(t *testing.T) {
	p, err := fakepay.New("test-secret-0123456789")
	require.NoError(t, err)
	body := []byte(`{"type":"charge.succeeded","checkoutId":"00000000-0000-0000-0000-000000000000","paymentId":"0193c0de-0000-7000-8000-000000000001","ref":"r"}`)
	header := http.Header{}
	header.Set(fakepay.SignatureHeader, p.Sign(body))
	event, err := p.ParseWebhook(header, body)
	require.NoError(t, err)
	assert.Equal(t, usecase.EventChargeSucceeded, event.Kind)

	header.Set(fakepay.SignatureHeader, p.Sign(append(body, ' ')))
	_, err = p.ParseWebhook(header, body)
	require.Error(t, err)

	_, err = fakepay.New("short")
	require.Error(t, err)
}
