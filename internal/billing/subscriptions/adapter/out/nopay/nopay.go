package nopay

import (
	"context"
	"errors"
	"net/http"

	"github.com/aretedu/mneme/internal/billing/subscriptions/domain"
	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
)

const Name = "none"

type Provider struct{}

var _ usecase.Provider = Provider{}

func (Provider) Name() string {
	return Name
}

func (Provider) CreateCheckout(context.Context, usecase.CheckoutRequest) (usecase.CheckoutSession, error) {
	return usecase.CheckoutSession{}, domain.ErrSalesClosed
}

func (Provider) Charge(context.Context, usecase.ChargeRequest) (usecase.ChargeResult, error) {
	return usecase.ChargeResult{Status: usecase.ChargeFailed, Failure: "sales_closed"}, nil
}

func (Provider) ParseWebhook(http.Header, []byte) (usecase.Event, error) {
	return usecase.Event{}, errors.New("no payment provider sends webhooks")
}

func (Provider) ForgetMethod(context.Context, string) error {
	return nil
}
