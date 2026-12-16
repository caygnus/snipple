package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
	"github.com/omkar273/snipple/server/pkg/payments"
)

var errCustomerMismatch = errors.New("subscription belongs to another customer")

func isStaleSubscription(u dbgen.GetBillingUserForUpdateRow, sub payments.Subscription) bool {
	return u.DodoSubscriptionID.Valid && u.DodoSubscriptionID.String != sub.ID &&
		u.SubscriptionStatus.String == statusActive && sub.Status != payments.StatusActive
}

func (s *Service) applySubscription(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], userID uuid.UUID, u dbgen.GetBillingUserForUpdateRow, sub payments.Subscription) (*[2]string, error) {
	if u.DodoCustomerID.Valid && u.DodoCustomerID.String != sub.CustomerID {
		s.logger.Error("billing_customer_mismatch", zap.String("user_id", userID.String()), zap.String("subscription_id", sub.ID))
		s.analytics.CaptureError(ctx, errCustomerMismatch, map[string]string{"op": "apply_subscription", "subscription_id": sub.ID})

		return nil, nil //nolint:nilnil // a mismatched subscription is skipped, not an error
	}

	if isStaleSubscription(u, sub) {
		s.logger.Info("billing_stale_subscription_ignored", zap.String("user_id", userID.String()), zap.String("subscription_id", sub.ID))

		return nil, nil //nolint:nilnil // a lapsed older subscription must not downgrade the active one
	}

	var stored *time.Time
	if u.PaidUntil.Valid {
		stored = &u.PaidUntil.Time
	}

	plan, paidUntil := decide(sub.Status, sub.PeriodEnd, stored, s.now())

	err := dbgen.New(tx).UpdatePlan(ctx, dbgen.UpdatePlanParams{
		Plan:               plan,
		SubscriptionStatus: string(sub.Status),
		SubscriptionID:     sub.ID,
		CustomerID:         sub.CustomerID,
		PaidUntil:          pgtype.Timestamptz{Time: lo.FromPtr(paidUntil), Valid: paidUntil != nil},
	})
	if err != nil {
		return nil, fmt.Errorf("update plan: %w", err)
	}

	if u.Plan == plan {
		return nil, nil //nolint:nilnil // no plan change to report
	}

	if plan == planPaid {
		if _, err := rc.InsertTx(ctx, tx, jobs.RequeueOverQuota{UserID: userID}, nil); err != nil {
			return nil, fmt.Errorf("enqueue requeue: %w", err)
		}
	}

	s.logger.Info("billing_plan_changed",
		zap.String("user_id", userID.String()), zap.String("from", u.Plan), zap.String("to", plan),
		zap.String("subscription_status", string(sub.Status)))

	return &[2]string{u.Plan, plan}, nil
}
