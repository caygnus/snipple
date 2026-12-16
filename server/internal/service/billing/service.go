package billing

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/billing"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/payments"
)

type RequeueScope string

const (
	RequeueEverything RequeueScope = "everything"
	RequeueLiveSaves  RequeueScope = "live_saves"
)

type BillingService interface {
	ports.BillingService
	Checkout(ctx context.Context) (string, error)
	Portal(ctx context.Context) (string, error)
	Webhook(ctx context.Context, in *dto.DodoWebhookInput) error
	MonthlyReset(ctx context.Context) error
	Requeue(ctx context.Context, scope RequeueScope) error
}

type billingService struct {
	pool            *pgxpool.Pool
	repo            domain.Repository
	items           items.Repository
	queue           ports.JobQueue
	cfg             *config.Configuration
	paymentProvider payments.Provider
	analytics       *analytics.Client
	logger          *zap.Logger
	now             func() time.Time
	track           func(ctx context.Context, event string, props map[string]any)
}

func NewBillingService(
	p service.Params, repo domain.Repository, itemRepository items.Repository, queue ports.JobQueue, paymentProvider payments.Provider,
) BillingService {
	return &billingService{
		pool:            p.Pool,
		repo:            repo,
		items:           itemRepository,
		queue:           queue,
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

var endedStatuses = []payments.Status{payments.StatusCancelled, payments.StatusExpired, payments.StatusFailed}

func (s *billingService) CancelSubscription(ctx context.Context) error {
	if !s.cfg.BillingEnabled() {
		return nil
	}

	u, err := s.billingUser(ctx)
	if err != nil {
		return err
	}

	if u.SubscriptionID == "" {
		return nil
	}

	id := u.SubscriptionID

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

func (s *billingService) IsPaid(ctx context.Context) (bool, error) {
	if !s.cfg.BillingEnabled() {
		return true, nil
	}

	u, err := s.billingUser(ctx)
	if err != nil {
		return false, err
	}

	return u.Plan == types.PlanPaid && (u.PaidUntil == nil || s.now().Before(*u.PaidUntil)), nil
}

const statusActive = "active"

func (s *billingService) returnURL() string { return s.cfg.WebAppURL() + "/settings?billing=return" }

func (s *billingService) billingUser(ctx context.Context) (*domain.Account, error) {
	u, err := s.repo.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("read billing user: %w", err)
	}

	return u, nil
}

func (s *billingService) providerFailed(op string, err error) error {
	s.logger.Error("billing_provider_failed", zap.String("op", op), zap.Error(err))

	return fmt.Errorf("billing provider %s: %w", op, err)
}

func (s *billingService) Checkout(ctx context.Context) (string, error) {
	userID := types.UserID(ctx)

	if !s.cfg.BillingEnabled() {
		return "", ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	if !s.cfg.Billing.UpgradeEnabled {
		return "", ierr.New(ierr.CodeUpgradeUnavailable, "upgrading is not open yet")
	}

	u, err := s.billingUser(ctx)
	if err != nil {
		return "", err
	}

	if u.Plan == types.PlanPaid && u.SubscriptionStatus == statusActive {
		return s.portal(ctx, u)
	}

	customerID, err := s.ensureCustomer(ctx, u)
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

func (s *billingService) Portal(ctx context.Context) (string, error) {
	if !s.cfg.BillingEnabled() {
		return "", ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	u, err := s.billingUser(ctx)
	if err != nil {
		return "", err
	}

	return s.portal(ctx, u)
}

func (s *billingService) portal(ctx context.Context, u *domain.Account) (string, error) {
	if u.CustomerID == "" {
		return "", ierr.New(ierr.CodeNoCustomer, "there is no billing account yet")
	}

	url, err := s.paymentProvider.Portal(ctx, u.CustomerID, s.returnURL())
	if err != nil {
		return "", s.providerFailed("portal", err)
	}

	return url, nil
}

func (s *billingService) ensureCustomer(ctx context.Context, u *domain.Account) (string, error) {
	if u.CustomerID != "" {
		return u.CustomerID, nil
	}

	if u.Email == "" {
		return "", nil
	}

	name, _, _ := strings.Cut(u.Email, "@")

	created, err := s.paymentProvider.CreateCustomer(ctx, u.Email, name)
	if err != nil {
		return "", s.providerFailed("create_customer", err)
	}

	stored, err := s.repo.Update(ctx, domain.Changes{CustomerID: &created})
	if err != nil {
		return "", fmt.Errorf("store customer: %w", err)
	}

	return stored.CustomerID, nil
}

func (s *billingService) Webhook(ctx context.Context, in *dto.DodoWebhookInput) error {
	if !s.cfg.BillingEnabled() {
		return ierr.New(ierr.CodeNotFound, "not found")
	}

	h := http.Header{}
	h.Set("Webhook-Id", in.WebhookID)
	h.Set("Webhook-Timestamp", in.WebhookTimestamp)
	h.Set("Webhook-Signature", in.WebhookSignature)

	ev, err := s.paymentProvider.VerifyWebhook(in.RawBody, h)
	if err != nil {
		s.logger.Warn("billing_webhook_rejected", zap.String("webhook_id", in.WebhookID), zap.Error(err))

		return ierr.Wrap(err, ierr.CodeInvalidSignature, "invalid webhook signature")
	}

	changes, err := s.processEvent(ctx, ev)
	if err != nil {
		s.analytics.CaptureError(ctx, err, map[string]string{"webhook_id": ev.ID, "event_type": ev.Type, "op": "webhook"})

		return err
	}

	for userID, change := range changes {
		s.track(types.WithUserID(ctx, userID), "plan_changed", map[string]any{"from": change[0], "to": change[1]})
	}

	return nil
}

func (s *billingService) processEvent(ctx context.Context, ev payments.Event) (map[uuid.UUID][2]string, error) {
	seen, err := s.repo.EventSeen(ctx, ev.ID)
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

	ctx = types.WithUserID(ctx, userID)
	changes := map[uuid.UUID][2]string{}

	err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) error { return s.applyEvent(ctx, ev, subs, changes) })
	if err != nil {
		return nil, fmt.Errorf("apply webhook: %w", err)
	}

	return changes, nil
}

func (s *billingService) applyEvent(ctx context.Context, ev payments.Event, subs []string, changes map[uuid.UUID][2]string) error {
	userID := types.UserID(ctx)

	recorded, err := s.repo.RecordEvent(ctx, ev.ID, ev.Type)
	if err != nil {
		return fmt.Errorf("record payment event: %w", err)
	}

	if !recorded {
		return nil
	}

	u, err := s.repo.Lock(ctx)
	if ierr.Is(err, ierr.CodeNotFound) {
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

		change, err := s.applySubscription(ctx, u, sub)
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
		//lint:all-users a signed webhook names only the customer, so its user is looked up
		id, err := s.repo.UserForCustomerAllUsers(ctx, ev.CustomerID)
		if err == nil {
			return id, true, nil
		}

		if !ierr.Is(err, ierr.CodeNotFound) {
			return uuid.Nil, false, fmt.Errorf("find user by customer: %w", err)
		}
	}

	id, err := uuid.Parse(ev.Metadata["user_id"])

	return id, err == nil, nil
}

func (s *billingService) recordEvent(ctx context.Context, ev payments.Event) error {
	if _, err := s.repo.RecordEvent(ctx, ev.ID, ev.Type); err != nil {
		return fmt.Errorf("record payment event: %w", err)
	}

	return nil
}

var errCustomerMismatch = errors.New("subscription belongs to another customer")

func isStaleSubscription(u *domain.Account, sub payments.Subscription) bool {
	return u.SubscriptionID != "" && u.SubscriptionID != sub.ID &&
		u.SubscriptionStatus == statusActive && sub.Status != payments.StatusActive
}

func (s *billingService) applySubscription(ctx context.Context, u *domain.Account, sub payments.Subscription) (*[2]string, error) {
	userID := types.UserID(ctx)

	if u.CustomerID != "" && u.CustomerID != sub.CustomerID {
		s.logger.Error("billing_customer_mismatch", zap.String("user_id", userID.String()), zap.String("subscription_id", sub.ID))
		s.analytics.CaptureError(ctx, errCustomerMismatch, map[string]string{"op": "apply_subscription", "subscription_id": sub.ID})

		return nil, nil //nolint:nilnil // a mismatched subscription is skipped, not an error
	}

	if isStaleSubscription(u, sub) {
		s.logger.Info("billing_stale_subscription_ignored", zap.String("user_id", userID.String()), zap.String("subscription_id", sub.ID))

		return nil, nil //nolint:nilnil // a lapsed older subscription must not downgrade the active one
	}

	plan, paidUntil := decide(sub.Status, sub.PeriodEnd, u.PaidUntil, s.now())

	_, err := s.repo.Update(ctx, domain.Changes{
		Plan: &plan, SubscriptionStatus: new(string(sub.Status)), SubscriptionID: &sub.ID, CustomerID: &sub.CustomerID, PaidUntil: paidUntil,
	})
	if err != nil {
		return nil, fmt.Errorf("update plan: %w", err)
	}

	if u.Plan == plan {
		return nil, nil //nolint:nilnil // no plan change to report
	}

	if plan == types.PlanPaid {
		if err := s.queue.Insert(ctx, jobs.RequeueOverQuota{UserID: userID}, nil); err != nil {
			return nil, fmt.Errorf("enqueue requeue: %w", err)
		}
	}

	s.logger.Info("billing_plan_changed",
		zap.String("user_id", userID.String()), zap.String("from", string(u.Plan)), zap.String("to", string(plan)),
		zap.String("subscription_status", string(sub.Status)))

	return &[2]string{string(u.Plan), string(plan)}, nil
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
