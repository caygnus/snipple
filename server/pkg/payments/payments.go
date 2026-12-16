package payments

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.uber.org/fx"
)

type Config struct {
	APIKey      string
	WebhookKey  string
	Environment string
	BaseURL     string
	Timeout     time.Duration
}

type Status string

const (
	StatusActive    Status = "active"
	StatusOnHold    Status = "on_hold"
	StatusCancelled Status = "cancelled" //nolint:misspell // Dodo's own spelling
	StatusFailed    Status = "failed"
	StatusExpired   Status = "expired"
	StatusPending   Status = "pending"
	StatusPaused    Status = "paused"
	StatusPastDue   Status = "past_due"
)

type Subscription struct {
	ID                string
	CustomerID        string
	Status            Status
	PeriodEnd         time.Time
	CancelAtPeriodEnd bool
	Metadata          map[string]string
}

type CheckoutRequest struct {
	ProductID  string
	CustomerID string
	ReturnURL  string
	Metadata   map[string]string
}

type EventKind string

const (
	KindSubscription  EventKind = "subscription"
	KindPaymentFailed EventKind = "payment_failed"
	KindOther         EventKind = "other"
)

type Event struct {
	ID              string
	Type            string
	Kind            EventKind
	SubscriptionIDs []string
	CustomerID      string
	Metadata        map[string]string
}

var (
	ErrInvalidSignature = errors.New("payments: invalid webhook signature")
	ErrNotFound         = errors.New("payments: not found")
)

type Provider interface {
	CreateCustomer(ctx context.Context, email, name string) (customerID string, err error)
	Checkout(ctx context.Context, r CheckoutRequest) (url string, err error)
	Portal(ctx context.Context, customerID, returnURL string) (url string, err error)
	Subscription(ctx context.Context, id string) (Subscription, error)
	CancelAtPeriodEnd(ctx context.Context, subscriptionID string) error
	VerifyWebhook(body []byte, h http.Header) (Event, error)
}

func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("payments", fx.Provide(fx.Annotate(NewDodo, fx.As(new(Provider)))))
}
