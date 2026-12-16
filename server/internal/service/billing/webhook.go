package billing

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
	"github.com/omkar273/snipple/server/pkg/payments"
)

type WebhookInput struct {
	ID        string
	Timestamp string
	Signature string
	Body      []byte
}

func (s *Service) Webhook(ctx context.Context, rc *river.Client[pgx.Tx], in WebhookInput) error {
	if !s.cfg.BillingEnabled() {
		return ierr.New(ierr.CodeNotFound, "not found")
	}

	h := http.Header{}
	h.Set("Webhook-Id", in.ID)
	h.Set("Webhook-Timestamp", in.Timestamp)
	h.Set("Webhook-Signature", in.Signature)

	ev, err := s.paymentProvider.VerifyWebhook(in.Body, h)
	if err != nil {
		s.logger.Warn("billing_webhook_rejected", zap.String("webhook_id", in.ID), zap.Error(err))

		return ierr.Wrap(err, ierr.CodeInvalidSignature, "invalid webhook signature")
	}

	changes, err := s.processEvent(ctx, rc, ev)
	if err != nil {
		s.analytics.CaptureError(ctx, err, map[string]string{"webhook_id": ev.ID, "event_type": ev.Type, "op": "webhook"})

		return err
	}

	for userID, change := range changes {
		s.track(ctx, userID, "plan_changed", map[string]any{"from": change[0], "to": change[1]})
	}

	return nil
}

func (s *Service) processEvent(ctx context.Context, rc *river.Client[pgx.Tx], ev payments.Event) (map[uuid.UUID][2]string, error) {
	var seen bool

	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		var err error

		seen, err = dbgen.New(tx).PaymentEventSeen(ctx, ev.ID)

		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return nil, fmt.Errorf("check payment event: %w", err)
	}

	if seen {
		return nil, nil //nolint:nilnil // a replay has nothing to apply
	}

	var subs []string
	if ev.Kind != payments.KindOther {
		subs = ev.SubscriptionIDs
	}

	userID, found, err := s.webhookUser(ctx, ev)
	if err != nil {
		return nil, err
	}

	if len(subs) == 0 || !found {
		if len(subs) > 0 {
			s.logger.Warn("billing_webhook_unknown_user", zap.String("webhook_id", ev.ID), zap.String("event_type", ev.Type))
		}

		return nil, s.recordEvent(ctx, ev)
	}

	changes := map[uuid.UUID][2]string{}

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		return s.applyEvent(ctx, tx, rc, ev, userID, subs, changes)
	})
	if err != nil {
		return nil, fmt.Errorf("apply webhook: %w", err)
	}

	return changes, nil
}

func (s *Service) applyEvent(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], ev payments.Event, userID uuid.UUID, subs []string, changes map[uuid.UUID][2]string) error {
	q := dbgen.New(tx)

	n, err := q.InsertPaymentEvent(ctx, dbgen.InsertPaymentEventParams{WebhookID: ev.ID, Type: ev.Type})
	if err != nil {
		return fmt.Errorf("record payment event: %w", err)
	}

	if n == 0 {
		return nil
	}

	u, err := q.GetBillingUserForUpdate(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("lock billing user: %w", err)
	}

	for _, id := range subs {
		sub, err := s.paymentProvider.Subscription(ctx, id)
		if errors.Is(err, payments.ErrNotFound) {
			s.logger.Warn("billing_subscription_not_found", zap.String("webhook_id", ev.ID), zap.String("subscription_id", id))

			continue
		}

		if err != nil {
			return s.providerFailed("subscription", err)
		}

		change, err := s.applySubscription(ctx, tx, rc, userID, u, sub)
		if err != nil {
			return err
		}

		if change != nil {
			changes[userID] = *change
		}
	}

	return nil
}

func (s *Service) webhookUser(ctx context.Context, ev payments.Event) (uuid.UUID, bool, error) {
	if ev.CustomerID != "" {
		var id uuid.UUID

		err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
			var err error

			id, err = dbgen.New(tx).UserForDodoCustomer(ctx, ev.CustomerID)

			return err //nolint:wrapcheck // wrapped below
		})
		if err == nil {
			return id, true, nil
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, false, fmt.Errorf("find user by customer: %w", err)
		}
	}

	id, err := uuid.Parse(ev.Metadata["user_id"])

	return id, err == nil, nil
}

func (s *Service) recordEvent(ctx context.Context, ev payments.Event) error {
	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := dbgen.New(tx).InsertPaymentEvent(ctx, dbgen.InsertPaymentEventParams{WebhookID: ev.ID, Type: ev.Type})

		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return fmt.Errorf("record payment event: %w", err)
	}

	return nil
}
