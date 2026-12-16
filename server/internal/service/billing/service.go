package billing

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/payments"
)

type BillingService interface {
	ports.BillingService
	Checkout(ctx context.Context, userID uuid.UUID) (string, error)
	Portal(ctx context.Context, userID uuid.UUID) (string, error)
	Webhook(ctx context.Context, rc *river.Client[pgx.Tx], in WebhookInput) error
	MonthlyReset(ctx context.Context, rc *river.Client[pgx.Tx]) error
	Requeue(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID) error
}

type billingService struct {
	pool            *pgxpool.Pool
	cfg             *config.Configuration
	paymentProvider payments.Provider
	analytics       *analytics.Client
	logger          *zap.Logger
	now             func() time.Time
	track           func(ctx context.Context, userID uuid.UUID, event string, props map[string]any)

	afterBatch func()
}

func NewBillingService(p service.Params, paymentProvider payments.Provider) BillingService {
	return &billingService{
		pool:            p.Pool,
		cfg:             p.Config,
		paymentProvider: paymentProvider,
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

func (s *billingService) CancelSubscription(ctx context.Context, userID uuid.UUID) error {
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

func (s *billingService) IsPaid(ctx context.Context, userID uuid.UUID) (bool, error) {
	if !s.cfg.BillingEnabled() {
		return true, nil
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return false, err
	}

	return types.Plan(u.Plan) == types.PlanPaid && (!u.PaidUntil.Valid || s.now().Before(u.PaidUntil.Time)), nil
}

const statusActive = "active"

func (s *billingService) returnURL() string { return s.cfg.WebAppURL() + "/settings?billing=return" }

func (s *billingService) billingUser(ctx context.Context, userID uuid.UUID) (dbgen.GetBillingUserRow, error) {
	var u dbgen.GetBillingUserRow

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		u, err = dbgen.New(tx).GetBillingUser(ctx)

		return err
	})
	if err != nil {
		return u, fmt.Errorf("read billing user: %w", err)
	}

	return u, nil
}

func (s *billingService) providerFailed(op string, err error) error {
	s.logger.Error("billing_provider_failed", zap.String("op", op), zap.Error(err))

	return fmt.Errorf("billing provider %s: %w", op, err)
}

func (s *billingService) Checkout(ctx context.Context, userID uuid.UUID) (string, error) {
	if !s.cfg.BillingEnabled() {
		return "", ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	if !s.cfg.Billing.UpgradeEnabled {
		return "", ierr.New(ierr.CodeUpgradeUnavailable, "upgrading is not open yet")
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return "", err
	}

	if types.Plan(u.Plan) == types.PlanPaid && u.SubscriptionStatus.String == statusActive {
		return s.portal(ctx, u)
	}

	customerID, err := s.ensureCustomer(ctx, userID, u)
	if err != nil {
		return "", err
	}

	url, err := s.paymentProvider.Checkout(ctx, payments.CheckoutRequest{
		ProductID:  s.cfg.Billing.Dodo.ProductID,
		CustomerID: customerID,
		ReturnURL:  s.returnURL(),
		Metadata:   map[string]string{"user_id": userID.String()},
	})
	if err != nil {
		return "", s.providerFailed("checkout", err)
	}

	return url, nil
}

func (s *billingService) Portal(ctx context.Context, userID uuid.UUID) (string, error) {
	if !s.cfg.BillingEnabled() {
		return "", ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return "", err
	}

	return s.portal(ctx, u)
}

func (s *billingService) portal(ctx context.Context, u dbgen.GetBillingUserRow) (string, error) {
	if !u.DodoCustomerID.Valid {
		return "", ierr.New(ierr.CodeNoCustomer, "there is no billing account yet")
	}

	url, err := s.paymentProvider.Portal(ctx, u.DodoCustomerID.String, s.returnURL())
	if err != nil {
		return "", s.providerFailed("portal", err)
	}

	return url, nil
}

func (s *billingService) ensureCustomer(ctx context.Context, userID uuid.UUID, u dbgen.GetBillingUserRow) (string, error) {
	if u.DodoCustomerID.Valid {
		return u.DodoCustomerID.String, nil
	}

	if !u.Email.Valid || u.Email.String == "" {
		return "", nil
	}

	name, _, _ := strings.Cut(u.Email.String, "@")

	created, err := s.paymentProvider.CreateCustomer(ctx, u.Email.String, name)
	if err != nil {
		return "", s.providerFailed("create_customer", err)
	}

	var stored string

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		id, err := dbgen.New(tx).SetCustomerIfNull(ctx, created)
		if err != nil {
			return err
		}

		stored = id.String

		return nil
	})
	if err != nil {
		return "", fmt.Errorf("store customer: %w", err)
	}

	return stored, nil
}

type WebhookInput struct {
	ID        string
	Timestamp string
	Signature string
	Body      []byte
}

func (s *billingService) Webhook(ctx context.Context, rc *river.Client[pgx.Tx], in WebhookInput) error {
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

func (s *billingService) processEvent(ctx context.Context, rc *river.Client[pgx.Tx], ev payments.Event) (map[uuid.UUID][2]string, error) {
	var seen bool

	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		var err error

		seen, err = dbgen.New(tx).PaymentEventSeen(ctx, ev.ID)

		return err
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

func (s *billingService) applyEvent(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], ev payments.Event, userID uuid.UUID, subs []string, changes map[uuid.UUID][2]string) error {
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

func (s *billingService) webhookUser(ctx context.Context, ev payments.Event) (uuid.UUID, bool, error) {
	if ev.CustomerID != "" {
		var id uuid.UUID

		err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
			var err error

			id, err = dbgen.New(tx).UserForDodoCustomer(ctx, ev.CustomerID)

			return err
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

func (s *billingService) recordEvent(ctx context.Context, ev payments.Event) error {
	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := dbgen.New(tx).InsertPaymentEvent(ctx, dbgen.InsertPaymentEventParams{WebhookID: ev.ID, Type: ev.Type})

		return err
	})
	if err != nil {
		return fmt.Errorf("record payment event: %w", err)
	}

	return nil
}

var errCustomerMismatch = errors.New("subscription belongs to another customer")

func isStaleSubscription(u dbgen.GetBillingUserForUpdateRow, sub payments.Subscription) bool {
	return u.DodoSubscriptionID.Valid && u.DodoSubscriptionID.String != sub.ID &&
		u.SubscriptionStatus.String == statusActive && sub.Status != payments.StatusActive
}

func (s *billingService) applySubscription(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], userID uuid.UUID, u dbgen.GetBillingUserForUpdateRow, sub payments.Subscription) (*[2]string, error) {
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
		Plan:               string(plan),
		SubscriptionStatus: string(sub.Status),
		SubscriptionID:     sub.ID,
		CustomerID:         sub.CustomerID,
		PaidUntil:          pgtype.Timestamptz{Time: lo.FromPtr(paidUntil), Valid: paidUntil != nil},
	})
	if err != nil {
		return nil, fmt.Errorf("update plan: %w", err)
	}

	if types.Plan(u.Plan) == plan {
		return nil, nil //nolint:nilnil // no plan change to report
	}

	if plan == types.PlanPaid {
		if _, err := rc.InsertTx(ctx, tx, jobs.RequeueOverQuota{UserID: userID}, nil); err != nil {
			return nil, fmt.Errorf("enqueue requeue: %w", err)
		}
	}

	s.logger.Info("billing_plan_changed",
		zap.String("user_id", userID.String()), zap.String("from", u.Plan), zap.String("to", string(plan)),
		zap.String("subscription_status", string(sub.Status)))

	return &[2]string{u.Plan, string(plan)}, nil
}

func decide(status payments.Status, periodEnd time.Time, storedPaidUntil *time.Time, now time.Time) (types.Plan, *time.Time) {
	if status == payments.StatusActive {
		return types.PlanPaid, &periodEnd
	}

	if storedPaidUntil != nil && now.Before(*storedPaidUntil) {
		return types.PlanPaid, storedPaidUntil
	}

	return types.PlanFree, storedPaidUntil
}
