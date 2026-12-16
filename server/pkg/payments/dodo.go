package payments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/option"
	"github.com/dodopayments/dodopayments-go/shared"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

const (
	testModeURL    = "https://test.dodopayments.com/"
	liveModeURL    = "https://live.dodopayments.com/"
	defaultTimeout = 10 * time.Second
)

var errUnknownEnvironment = errors.New("payments: unknown environment")

type Dodo struct {
	client  *dodopayments.Client
	webhook *standardwebhooks.Webhook
}

func NewDodo(cfg Config) (*Dodo, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		switch cfg.Environment {
		case "test_mode":
			baseURL = testModeURL
		case "live_mode":
			baseURL = liveModeURL
		default:
			return nil, fmt.Errorf("%w: %q", errUnknownEnvironment, cfg.Environment)
		}
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	var webhook *standardwebhooks.Webhook
	if cfg.WebhookKey != "" {
		var err error
		webhook, err = standardwebhooks.NewWebhook(cfg.WebhookKey)
		if err != nil {
			return nil, fmt.Errorf("payments: webhook key: %w", err)
		}
	}
	client := dodopayments.NewClient(
		option.WithBearerToken(cfg.APIKey),
		option.WithBaseURL(baseURL),
		option.WithRequestTimeout(timeout),
		option.WithMaxRetries(1),
	)

	return &Dodo{client: client, webhook: webhook}, nil
}

type envelope struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type eventData struct {
	SubscriptionID  string   `json:"subscription_id"`
	SubscriptionIDs []string `json:"subscription_ids"`
	Customer        struct {
		CustomerID string `json:"customer_id"`
	} `json:"customer"`
	Metadata map[string]string `json:"metadata"`
}

func (d *Dodo) VerifyWebhook(body []byte, h http.Header) (Event, error) {
	if d.webhook == nil {
		return Event{}, fmt.Errorf("%w: no webhook key is set", ErrInvalidSignature)
	}
	if err := d.webhook.Verify(body, h); err != nil {
		return Event{}, errors.Join(ErrInvalidSignature, err)
	}
	ev := Event{ID: h.Get("Webhook-Id"), Kind: KindOther}
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return ev, nil //nolint:nilerr // a signed body we cannot decode is recorded as KindOther, never retried
	}
	ev.Type = env.Type
	var data eventData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		return ev, nil //nolint:nilerr // a signed body we cannot decode is recorded as KindOther, never retried
	}
	ev.CustomerID = data.Customer.CustomerID
	ev.Metadata = data.Metadata
	switch {
	case strings.HasPrefix(env.Type, "subscription."):
		ev.Kind = KindSubscription
		ev.SubscriptionIDs = []string{data.SubscriptionID}
	case env.Type == "payment.failed":
		ev.Kind = KindPaymentFailed
		ev.SubscriptionIDs = data.SubscriptionIDs
	}

	return ev, nil
}

func (d *Dodo) CreateCustomer(ctx context.Context, email, name string) (string, error) {
	c, err := d.client.Customers.New(ctx, dodopayments.CustomerNewParams{
		Email: dodopayments.F(email),
		Name:  dodopayments.F(name),
	})
	if err != nil {
		return "", fmt.Errorf("payments: create customer: %w", err)
	}

	return c.CustomerID, nil
}

func (d *Dodo) Checkout(ctx context.Context, r CheckoutRequest) (string, error) {
	req := dodopayments.CheckoutSessionRequestParam{
		ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
			ProductID: dodopayments.F(r.ProductID),
			Quantity:  dodopayments.F(int64(1)),
		}}),
		Metadata:  dodopayments.F(metadataParam(r.Metadata)),
		ReturnURL: dodopayments.F(r.ReturnURL),
	}
	if r.CustomerID != "" {
		req.Customer = dodopayments.F[dodopayments.CustomerRequestUnionParam](
			dodopayments.AttachExistingCustomerParam{CustomerID: dodopayments.F(r.CustomerID)},
		)
	}
	s, err := d.client.CheckoutSessions.New(ctx, dodopayments.CheckoutSessionNewParams{CheckoutSessionRequest: req})
	if err != nil {
		return "", fmt.Errorf("payments: checkout: %w", err)
	}

	return s.CheckoutURL, nil
}

func (d *Dodo) Portal(ctx context.Context, customerID, returnURL string) (string, error) {
	s, err := d.client.Customers.CustomerPortal.New(ctx, customerID, dodopayments.CustomerCustomerPortalNewParams{
		ReturnURL: dodopayments.F(returnURL),
	})
	if err != nil {
		return "", fmt.Errorf("payments: portal: %w", err)
	}

	return s.Link, nil
}

func (d *Dodo) Subscription(ctx context.Context, id string) (Subscription, error) {
	s, err := d.client.Subscriptions.Get(ctx, id, dodopayments.SubscriptionGetParams{})
	if err != nil {
		var apiErr *dodopayments.Error
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			return Subscription{}, fmt.Errorf("%w: subscription", ErrNotFound)
		}

		return Subscription{}, fmt.Errorf("payments: get subscription: %w", err)
	}

	return Subscription{
		ID:                s.SubscriptionID,
		CustomerID:        s.Customer.CustomerID,
		Status:            Status(s.Status),
		PeriodEnd:         s.NextBillingDate,
		CancelAtPeriodEnd: s.CancelAtNextBillingDate,
		Metadata:          metadataMap(s.Metadata),
	}, nil
}

func (d *Dodo) CancelAtPeriodEnd(ctx context.Context, subscriptionID string) error {
	_, err := d.client.Subscriptions.Update(ctx, subscriptionID, dodopayments.SubscriptionUpdateParams{
		CancelAtNextBillingDate: dodopayments.F(true),
	})
	if err != nil {
		return fmt.Errorf("payments: cancel at period end: %w", err)
	}

	return nil
}

func metadataParam(m map[string]string) dodopayments.MetadataParam {
	out := make(dodopayments.MetadataParam, len(m))
	for k, v := range m {
		out[k] = shared.UnionString(v)
	}

	return out
}

func metadataMap(m dodopayments.Metadata) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = fmt.Sprint(v)
	}

	return out
}
