package billing

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/payments"
)

type Service struct {
	pool            *pgxpool.Pool
	cfg             *config.Configuration
	paymentProvider payments.Provider
	analytics       *analytics.Client
	logger          *zap.Logger
	now             func() time.Time
	track           func(ctx context.Context, userID uuid.UUID, event string, props map[string]any)

	afterBatch func()
}

type Params struct {
	fx.In
	service.Params

	PaymentProvider payments.Provider
}

func New(p Params) *Service {
	return &Service{
		pool:            p.Pool,
		cfg:             p.Config,
		paymentProvider: p.PaymentProvider,
		analytics:       p.Analytics,
		logger:          p.Logger,
		now:             time.Now,
		track:           p.Analytics.Track,
	}
}

func PaymentsConfig(c *config.Configuration) payments.Config {
	return payments.Config{
		APIKey:      c.Billing.Dodo.APIKey,
		WebhookKey:  c.Billing.Dodo.WebhookKey,
		Environment: c.Billing.Dodo.Environment,
	}
}
