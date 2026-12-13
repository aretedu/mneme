package fakepay

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"uuid"

	"github.com/aretedu/mneme/internal/billing/subscriptions/usecase"
)

const (
	Name            = "fake"
	SignatureHeader = "Mneme-Fake-Signature"
	tokenPrefix     = "fake_pm_"
)

type Card struct {
	Number   string
	Checkout string
	Renewal  string
	Note     string
}

var Cards = []Card{
	{Number: "4242424242424242", Note: "pays and renews"},
	{Number: "4000000000000341", Renewal: "card_declined", Note: "pays now, every renewal is declined"},
	{
		Number: "4000000000009995", Checkout: "insufficient_funds", Renewal: "insufficient_funds",
		Note: "declined: insufficient funds",
	},
	{Number: "4000000000000002", Checkout: "card_declined", Renewal: "card_declined", Note: "declined"},
}

func cardFor(number string) (Card, bool) {
	for _, c := range Cards {
		if c.Number == number {
			return c, true
		}
	}

	return Card{}, false
}

func lookupLast4(last4 string) Card {
	for _, c := range Cards {
		if strings.HasSuffix(c.Number, last4) {
			return c
		}
	}

	return Card{}
}

type Provider struct {
	secret  []byte
	mu      sync.Mutex
	charges map[uuid.UUID]usecase.ChargeResult
}

var _ usecase.Provider = (*Provider)(nil)

func New(secret string) (*Provider, error) {
	if len(secret) < 16 {
		return nil, errors.New("fake provider secret must have at least 16 characters")
	}

	return &Provider{secret: []byte(secret), charges: map[uuid.UUID]usecase.ChargeResult{}}, nil
}

func (p *Provider) Name() string {
	return Name
}

func (p *Provider) CreateCheckout(_ context.Context, req usecase.CheckoutRequest) (usecase.CheckoutSession, error) {
	return usecase.CheckoutSession{
		Ref: "fake_cs_" + req.ID.String(), URL: "/billing/fake-checkout/" + req.ID.String(),
	}, nil
}

func (p *Provider) Charge(_ context.Context, req usecase.ChargeRequest) (usecase.ChargeResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if res, ok := p.charges[req.PaymentID]; ok {
		return res, nil
	}

	last4, ok := strings.CutPrefix(req.Token, tokenPrefix)
	if !ok || len(last4) < 4 {
		return usecase.ChargeResult{}, fmt.Errorf("unknown fake payment method %q", req.Token)
	}

	res := usecase.ChargeResult{Ref: "fake_ch_" + random(), Status: usecase.ChargeSucceeded}
	if failure := lookupLast4(last4[:4]).Renewal; failure != "" {
		res.Status, res.Failure = usecase.ChargeFailed, failure
	}

	p.charges[req.PaymentID] = res

	return res, nil
}

func (p *Provider) ForgetMethod(context.Context, string) error {
	return nil
}

type method struct {
	Token string `json:"token"`
	Label string `json:"label"`
}

type payload struct {
	Type       string    `json:"type"`
	CheckoutID uuid.UUID `json:"checkoutId"`
	PaymentID  uuid.UUID `json:"paymentId"`
	Ref        string    `json:"ref"`
	Method     *method   `json:"method,omitempty"`
	Failure    string    `json:"failure,omitempty"`
}

func (p *Provider) ParseWebhook(header http.Header, body []byte) (usecase.Event, error) {
	got, err := hex.DecodeString(header.Get(SignatureHeader))
	if err != nil || !hmac.Equal(got, p.sign(body)) {
		return usecase.Event{}, errors.New("bad webhook signature")
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()

	var in payload
	if err := dec.Decode(&in); err != nil {
		return usecase.Event{}, fmt.Errorf("decode webhook: %w", err)
	}

	event := usecase.Event{
		Kind: usecase.EventKind(in.Type), CheckoutID: in.CheckoutID, PaymentID: in.PaymentID,
		Ref: in.Ref, Failure: in.Failure,
	}
	if in.Method != nil {
		event.MethodToken, event.MethodLabel = in.Method.Token, in.Method.Label
	}

	return event, nil
}

func (p *Provider) Sign(body []byte) string {
	return hex.EncodeToString(p.sign(body))
}

func (p *Provider) sign(body []byte) []byte {
	mac := hmac.New(sha256.New, p.secret)
	mac.Write(body)

	return mac.Sum(nil)
}

func (p *Provider) pay(checkoutID uuid.UUID, number string) payload {
	card, known := cardFor(number)
	if known && card.Checkout != "" {
		return payload{
			Type: string(usecase.EventCheckoutFailed), CheckoutID: checkoutID,
			Ref: "fake_cs_" + checkoutID.String(), Failure: card.Checkout,
		}
	}

	last4 := number[len(number)-4:]

	return payload{
		Type:       string(usecase.EventCheckoutPaid),
		CheckoutID: checkoutID,
		Ref:        "fake_ch_" + random(),
		Method:     &method{Token: tokenPrefix + last4 + "_" + random(), Label: "Visa •••• " + last4},
	}
}

func random() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

func validNumber(number string) bool {
	if len(number) < 12 || len(number) > 19 {
		return false
	}

	sum := 0

	for i := range len(number) {
		d := int(number[len(number)-1-i] - '0')
		if d < 0 || d > 9 {
			return false
		}

		if i%2 == 1 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}

		sum += d
	}

	return sum%10 == 0
}
