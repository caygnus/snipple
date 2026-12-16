package billing

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/pkg/payments"
)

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
