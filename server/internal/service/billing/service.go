package billing

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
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

var endedStatuses = []payments.Status{payments.StatusCancelled, payments.StatusExpired, payments.StatusFailed} //nolint:gochecknoglobals // read-only list

func (s *Service) CancelSubscription(ctx context.Context, userID uuid.UUID) error {
	if !s.cfg.BillingEnabled() {
		return nil
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return err
	}

	if !u.DodoSubscriptionID.Valid || u.DodoSubscriptionID.String == "" {
		return nil
	}

	id := u.DodoSubscriptionID.String

	sub, err := s.paymentProvider.Subscription(ctx, id)
	if errors.Is(err, payments.ErrNotFound) {
		s.logger.Warn("billing_cancel_missing", zap.String("subscription_id", id))

		return nil
	}

	if err != nil {
		return s.providerFailed("get_subscription", err)
	}

	if sub.CancelAtPeriodEnd || lo.Contains(endedStatuses, sub.Status) {
		return nil
	}

	if err := s.paymentProvider.CancelAtPeriodEnd(ctx, id); err != nil {
		return s.providerFailed("cancel_subscription", err)
	}

	return nil
}

func (s *Service) IsPaid(ctx context.Context, userID uuid.UUID) (bool, error) {
	if !s.cfg.BillingEnabled() {
		return true, nil
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return false, err
	}

	return types.Plan(u.Plan) == types.PlanPaid && (!u.PaidUntil.Valid || s.now().Before(u.PaidUntil.Time)), nil
}
