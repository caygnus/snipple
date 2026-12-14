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
	"github.com/omkar273/snipple/server/pkg/payments"
)

type Service struct {
	pool  *pgxpool.Pool
	cfg   *config.Configuration
	pay   payments.Provider
	an    *analytics.Client
	log   *zap.Logger
	now   func() time.Time
	track func(ctx context.Context, userID uuid.UUID, event string, props map[string]any)

	afterBatch func()
}

type Params struct {
	fx.In

	Cfg       *config.Configuration
	Pool      *pgxpool.Pool
	Pay       payments.Provider
	Analytics *analytics.Client
	Logger    *zap.Logger
}

func NewAccount(p Params) *Service {
	return &Service{
		pool:  p.Pool,
		cfg:   p.Cfg,
		pay:   p.Pay,
		an:    p.Analytics,
		log:   p.Logger,
		now:   time.Now,
		track: p.Analytics.Track,
	}
}

func PaymentsConfig(c *config.Configuration) payments.Config {
	return payments.Config{
		APIKey:      c.Billing.Dodo.APIKey,
		WebhookKey:  c.Billing.Dodo.WebhookKey,
		Environment: c.Billing.Dodo.Environment,
	}
}
