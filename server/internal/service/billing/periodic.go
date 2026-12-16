package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/billing"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/payments"
)

type dailyAt struct{ hour, minute int }

func (d dailyAt) Next(t time.Time) time.Time {
	t = t.UTC()
	next := time.Date(t.Year(), t.Month(), t.Day(), d.hour, d.minute, 0, 0, time.UTC)

	if !next.After(t) {
		next = next.AddDate(0, 0, 1)
	}

	return next
}

//nolint:ireturn // river.PeriodicJobConstructor returns the interface
func monthlyResetArgs() (river.JobArgs, *river.InsertOpts) { return jobs.MonthlyQuotaReset{}, nil }

func periodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(dailyAt{hour: 0, minute: 5}, monthlyResetArgs, &river.PeriodicJobOpts{RunOnStart: false}),
	}
}

func PeriodicJobs() []*river.PeriodicJob { return periodicJobs() }

type monthlyResetWorker struct {
	river.WorkerDefaults[jobs.MonthlyQuotaReset]

	service BillingService
}

func RegisterMonthlyReset(s BillingService) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, &monthlyResetWorker{service: s}) }
}

func (w *monthlyResetWorker) Work(ctx context.Context, _ *river.Job[jobs.MonthlyQuotaReset]) error {
	return w.service.MonthlyReset(ctx)
}

func (s *billingService) MonthlyReset(ctx context.Context) error {
	var errs []error

	if s.cfg.BillingEnabled() {
		//lint:all-users each user due a sync is synced in their own context
		ids, err := s.repo.DueSyncAllUsers(ctx)
		errs = append(errs, s.eachUser("billing_sync_failed", ids, err, func(id uuid.UUID) error {
			return s.syncUser(types.WithUserID(ctx, id))
		})...)
	}

	if s.now().UTC().Day() == 1 {
		//lint:all-users each user with waiting saves is requeued in their own context
		ids, err := s.repo.OverQuotaAllUsers(ctx)
		errs = append(errs, s.eachUser("billing_requeue_failed", ids, err, func(id uuid.UUID) error {
			return s.Requeue(types.WithUserID(ctx, id), RequeueLiveSaves)
		})...)
	}

	return errors.Join(errs...)
}

func (s *billingService) eachUser(event string, ids []uuid.UUID, listErr error, do func(uuid.UUID) error) []error {
	if listErr != nil {
		return []error{fmt.Errorf("%s: list users: %w", event, listErr)}
	}

	return lo.FilterMap(ids, func(id uuid.UUID, _ int) (error, bool) {
		err := do(id)
		if err != nil {
			s.logger.Error(event, zap.String("user_id", id.String()), zap.Error(err))
		}

		return err, err != nil
	})
}

func (s *billingService) syncUser(ctx context.Context) error {
	var change *[2]string

	err := db.WithGroupTx(ctx, s.pool, func(ctx context.Context) (err error) {
		change, err = s.syncLocked(ctx)

		return err
	})
	if err != nil {
		return fmt.Errorf("sync user: %w", err)
	}

	if change != nil {
		s.track(ctx, "plan_changed", map[string]any{"from": change[0], "to": change[1]})
	}

	return nil
}

func (s *billingService) syncLocked(ctx context.Context) (*[2]string, error) {
	u, err := s.repo.Lock(ctx)
	if ierr.Is(err, ierr.CodeNotFound) {
		return nil, nil //nolint:nilnil // the user is gone, nothing to sync
	}

	if err != nil {
		return nil, fmt.Errorf("lock billing user: %w", err)
	}

	if u.SubscriptionID != "" {
		sub, err := s.paymentProvider.Subscription(ctx, u.SubscriptionID)
		if err == nil {
			return s.applySubscription(ctx, u, sub)
		}

		if !errors.Is(err, payments.ErrNotFound) {
			return nil, s.providerFailed("subscription", err)
		}
	}

	plan, _ := decide("", time.Time{}, u.PaidUntil, s.now())
	if u.Plan == plan {
		return nil, nil //nolint:nilnil // no plan change to report
	}

	if _, err := s.repo.Update(ctx, domain.Changes{Plan: &plan}); err != nil {
		return nil, fmt.Errorf("update plan: %w", err)
	}

	s.logger.Info("billing_plan_changed", zap.String("user_id", types.UserID(ctx).String()), zap.String("from", string(u.Plan)), zap.String("to", string(plan)))

	return &[2]string{string(u.Plan), string(plan)}, nil
}

const (
	requeueBatch = 100
	sourceImport = "import"
)

type itemStatus string

const (
	itemOverQuota itemStatus = "over_quota"
	itemQueued    itemStatus = "queued"
)

type requeueWorker struct {
	river.WorkerDefaults[jobs.RequeueOverQuota]

	service BillingService
}

func RegisterRequeue(s BillingService) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, &requeueWorker{service: s}) }
}

func (w *requeueWorker) Work(ctx context.Context, job *river.Job[jobs.RequeueOverQuota]) error {
	return w.service.Requeue(types.WithUserID(ctx, job.Args.UserID), RequeueEverything)
}

func (s *billingService) Requeue(ctx context.Context, scope RequeueScope) error {
	userID, total := types.UserID(ctx), 0

	filter := items.ListFilter{Statuses: []string{string(itemOverQuota)}, SortOrder: types.SortOldest, Limit: requeueBatch}
	if scope == RequeueLiveSaves {
		filter.ExceptSources = []string{sourceImport}
	}

	for {
		page, err := s.items.List(ctx, filter)
		if err != nil {
			return fmt.Errorf("list over quota: %w", err)
		}

		err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) error {
			ids, err := s.items.UpdateMany(ctx, lo.Map(page.Items, func(c items.Card, _ int) string { return c.ID }), items.Changes{
				Only: types.Only{Statuses: []string{string(itemOverQuota)}}, Status: new(string(itemQueued)),
			})
			if err != nil {
				return err
			}

			total += len(ids)

			_, err = s.queue.InsertMany(ctx, lo.Map(ids, func(id string, _ int) river.InsertManyParams {
				return river.InsertManyParams{Args: jobs.ProcessItem{UserID: userID, ItemID: id, Depth: "text"}}
			}))

			return err
		})
		if err != nil {
			return fmt.Errorf("requeue batch: %w", err)
		}

		if !page.HasMore {
			break
		}

		filter.Cursor = page.NextCursor
	}

	s.logger.Info("billing_requeued", zap.String("user_id", userID.String()), zap.Int("count", total))

	return nil
}
