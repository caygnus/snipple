package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
)

const (
	liveWorkers     = 8
	bulkWorkers     = 3
	fetchWorkers    = 4
	periodicWorkers = 2
)

const gracefulStop = 110 * time.Second

func WorkerModule() fx.Option {
	return fx.Module("worker", fx.Invoke(runWorker))
}

func newWorkerClient(pool *pgxpool.Pool, an *analytics.Client, logger *zap.Logger, registrations []WorkerReg, periodic []*river.PeriodicJob) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	for _, register := range registrations {
		register(workers)
	}

	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema: "river",
		Queues: map[string]river.QueueConfig{
			jobs.QueueLive:     {MaxWorkers: liveWorkers},
			jobs.QueueBulk:     {MaxWorkers: bulkWorkers},
			jobs.QueueFetch:    {MaxWorkers: fetchWorkers},
			jobs.QueuePeriodic: {MaxWorkers: periodicWorkers},
		},
		Workers:      workers,
		PeriodicJobs: periodic,
		Plugins:      []rivertype.Plugin{jobLogging(an, logger)},
	})
}

func runWorker(lc fx.Lifecycle, pool *pgxpool.Pool, an *analytics.Client, logger *zap.Logger, registrations []WorkerReg, periodic []*river.PeriodicJob, background []Background) error {
	client, err := newWorkerClient(pool, an, logger, registrations, periodic)
	if err != nil {
		return err
	}

	var cancelRun context.CancelFunc

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			for _, b := range background {
				if err := b.Start(ctx); err != nil {
					return err
				}
			}

			if len(registrations) == 0 {
				logger.Warn("no_workers_registered")

				return nil
			}

			runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
			cancelRun = cancel

			if err := client.Start(runCtx); err != nil {
				cancel()

				return err
			}

			return nil
		},
		OnStop: func(ctx context.Context) error {
			if len(registrations) == 0 {
				return nil
			}

			defer cancelRun()

			stopWorker(ctx, client, background)

			return nil
		},
	})

	return nil
}

func stopWorker(ctx context.Context, client *river.Client[pgx.Tx], background []Background) {
	stopCtx, cancel := context.WithTimeout(ctx, gracefulStop)
	defer cancel()

	if err := client.Stop(stopCtx); err != nil {
		_ = client.StopAndCancel(ctx)
	}

	for _, b := range background {
		_ = b.Stop(ctx)
	}
}

type jobOutcome string

const (
	outcomeOK        jobOutcome = "ok"
	outcomeSnoozed   jobOutcome = "snoozed"
	outcomeError     jobOutcome = "error"
	outcomeCancelled jobOutcome = "cancelled" //nolint:misspell // the logged outcome is spelled so
)

var errPanic = errors.New("job panicked")

func jobLogging(an *analytics.Client, logger *zap.Logger) river.WorkerMiddlewareFunc {
	return river.WorkerMiddlewareFunc(func(ctx context.Context, job *rivertype.JobRow, doInner func(context.Context) error) (err error) {
		start := time.Now()

		fields := []zap.Field{
			zap.String("job_kind", job.Kind), zap.Int64("job_id", job.ID), zap.Int("attempt", job.Attempt),
		}

		var args struct {
			UserID uuid.UUID `json:"user_id"`
		}

		if json.Unmarshal(job.EncodedArgs, &args) == nil && args.UserID != uuid.Nil {
			fields = append(fields, zap.String("user_id", args.UserID.String()))
		}

		logger.Info("job_started", fields...)

		defer func() {
			recovered := recover()
			if recovered != nil {
				err = fmt.Errorf("%w: %v", errPanic, recovered)
			}

			outcome := outcomeOf(err)
			if outcome == outcomeError {
				an.CaptureError(ctx, err, map[string]string{"job_id": strconv.FormatInt(job.ID, 10), "job_kind": job.Kind})
			}

			logger.Info("job_finished", append(fields,
				zap.Int64("duration_ms", time.Since(start).Milliseconds()), zap.String("outcome", string(outcome)))...)

			if recovered != nil {
				panic(recovered) //nolint:forbidigo // re-raise after reporting, so River records the panic
			}
		}()

		return doInner(ctx)
	})
}

func outcomeOf(err error) jobOutcome {
	if err == nil {
		return outcomeOK
	}

	if _, ok := errors.AsType[*rivertype.JobSnoozeError](err); ok {
		return outcomeSnoozed
	}

	if _, ok := errors.AsType[*rivertype.JobCancelError](err); ok {
		return outcomeCancelled
	}

	return outcomeError
}
