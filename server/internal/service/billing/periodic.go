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

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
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
	return w.service.MonthlyReset(ctx, river.ClientFromContext[pgx.Tx](ctx))
}

func (s *billingService) MonthlyReset(ctx context.Context, rc *river.Client[pgx.Tx]) error {
	var errs []error

	if s.cfg.BillingEnabled() {
		errs = append(errs, s.eachUser(ctx, "billing_sync_failed", (*dbgen.Queries).UsersDueBillingSync, func(id uuid.UUID) error {
			return s.syncUser(ctx, rc, id)
		})...)
	}

	if s.now().UTC().Day() == 1 {
		errs = append(errs, s.eachUser(ctx, "billing_requeue_failed", (*dbgen.Queries).UsersWithLiveOverQuota, func(id uuid.UUID) error {
			return s.requeueUser(ctx, rc, id, true)
		})...)
	}

	return errors.Join(errs...)
}

func (s *billingService) eachUser(ctx context.Context, event string, list func(*dbgen.Queries, context.Context) ([]uuid.UUID, error), do func(uuid.UUID) error) []error {
	var ids []uuid.UUID

	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		var err error

		ids, err = list(dbgen.New(tx), ctx)

		return err
	})
	if err != nil {
		return []error{fmt.Errorf("%s: list users: %w", event, err)}
	}

	return lo.FilterMap(ids, func(id uuid.UUID, _ int) (error, bool) {
		err := do(id)
		if err != nil {
			s.logger.Error(event, zap.String("user_id", id.String()), zap.Error(err))
		}

		return err, err != nil
	})
}

func (s *billingService) syncUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID) error {
	var change *[2]string

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		change, err = s.syncLocked(ctx, tx, rc, userID)

		return err
	})
	if err != nil {
		return fmt.Errorf("sync user: %w", err)
	}

	if change != nil {
		s.track(ctx, userID, "plan_changed", map[string]any{"from": change[0], "to": change[1]})
	}

	return nil
}

func (s *billingService) syncLocked(ctx context.Context, tx pgx.Tx, rc *river.Client[pgx.Tx], userID uuid.UUID) (*[2]string, error) {
	q := dbgen.New(tx)

	u, err := q.GetBillingUserForUpdate(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // the user is gone, nothing to sync
	}

	if err != nil {
		return nil, fmt.Errorf("lock billing user: %w", err)
	}

	if u.DodoSubscriptionID.Valid {
		sub, err := s.paymentProvider.Subscription(ctx, u.DodoSubscriptionID.String)
		if err == nil {
			return s.applySubscription(ctx, tx, rc, userID, u, sub)
		}

		if !errors.Is(err, payments.ErrNotFound) {
			return nil, s.providerFailed("subscription", err)
		}
	}

	var stored *time.Time
	if u.PaidUntil.Valid {
		stored = &u.PaidUntil.Time
	}

	plan, paidUntil := decide("", time.Time{}, stored, s.now())

	err = q.UpdatePlan(ctx, dbgen.UpdatePlanParams{
		Plan:               string(plan),
		SubscriptionStatus: u.SubscriptionStatus.String,
		SubscriptionID:     u.DodoSubscriptionID.String,
		CustomerID:         u.DodoCustomerID.String,
		PaidUntil:          pgtype.Timestamptz{Time: lo.FromPtr(paidUntil), Valid: paidUntil != nil},
	})
	if err != nil {
		return nil, fmt.Errorf("update plan: %w", err)
	}

	if types.Plan(u.Plan) == plan {
		return nil, nil //nolint:nilnil // no plan change to report
	}

	s.logger.Info("billing_plan_changed", zap.String("user_id", userID.String()), zap.String("from", u.Plan), zap.String("to", string(plan)))

	return &[2]string{u.Plan, string(plan)}, nil
}

const requeueBatch = 100

type requeueWorker struct {
	river.WorkerDefaults[jobs.RequeueOverQuota]

	service BillingService
}

func RegisterRequeue(s BillingService) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, &requeueWorker{service: s}) }
}

func (w *requeueWorker) Work(ctx context.Context, job *river.Job[jobs.RequeueOverQuota]) error {
	return w.service.Requeue(ctx, river.ClientFromContext[pgx.Tx](ctx), job.Args.UserID)
}

func (s *billingService) Requeue(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID) error {
	return s.requeueUser(ctx, rc, userID, false)
}

func (s *billingService) requeueUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID, liveOnly bool) error {
	total := 0

	for after := ""; ; {
		var ids []string

		err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
			q := dbgen.New(tx)

			var err error

			ids, err = q.OverQuotaBatch(ctx, dbgen.OverQuotaBatchParams{AfterID: after, LiveOnly: liveOnly, BatchLimit: requeueBatch})
			if err != nil || len(ids) == 0 {
				return err
			}

			n, err := q.RequeueItems(ctx, ids)
			if err != nil {
				return err
			}

			total += int(n)

			_, err = rc.InsertManyTx(ctx, tx, lo.Map(ids, func(id string, _ int) river.InsertManyParams {
				return river.InsertManyParams{Args: jobs.ProcessItem{UserID: userID, ItemID: id, Depth: "text"}}
			}))

			return err
		})
		if err != nil {
			return fmt.Errorf("requeue batch: %w", err)
		}

		if s.afterBatch != nil {
			s.afterBatch()
		}

		if len(ids) < requeueBatch {
			break
		}

		after = ids[len(ids)-1]
	}

	s.logger.Info("billing_requeued", zap.String("user_id", userID.String()), zap.Int("count", total))

	return nil
}
