package payments

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/option"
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
	webhook, err := standardwebhooks.NewWebhook(cfg.WebhookKey)
	if err != nil {
		return nil, fmt.Errorf("payments: webhook key: %w", err)
	}
	client := dodopayments.NewClient(
		option.WithBearerToken(cfg.APIKey),
		option.WithBaseURL(baseURL),
		option.WithRequestTimeout(timeout),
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
