package app

import (
	"context"
	"time"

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

func WorkerModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("worker", fx.Provide(newWorkerClient), fx.Invoke(runWorker))
}

type workerParams struct {
	fx.In

	Pool      *pgxpool.Pool
	Analytics *analytics.Client
	Logger    *zap.Logger
	Workers   []WorkerReg
	Periodic  []*river.PeriodicJob
}

func newWorkerClient(p workerParams) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	for _, register := range p.Workers {
		register(workers)
	}

	return river.NewClient(riverpgxv5.New(p.Pool), &river.Config{ //nolint:wrapcheck // River names the failure
		Schema: "river",
		Queues: map[string]river.QueueConfig{
			jobs.QueueLive:     {MaxWorkers: liveWorkers},
			jobs.QueueBulk:     {MaxWorkers: bulkWorkers},
			jobs.QueueFetch:    {MaxWorkers: fetchWorkers},
			jobs.QueuePeriodic: {MaxWorkers: periodicWorkers},
		},
		Workers:      workers,
		PeriodicJobs: p.Periodic,
		Plugins:      []rivertype.Plugin{jobs.LoggingMiddleware(p.Analytics, p.Logger)},
	})
}

type runParams struct {
	fx.In

	Lifecycle  fx.Lifecycle
	Client     *river.Client[pgx.Tx]
	Logger     *zap.Logger
	Workers    []WorkerReg
	Background []Background
}

func runWorker(p runParams) {
	var cancelRun context.CancelFunc

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			for _, b := range p.Background {
				if err := b.Start(ctx); err != nil {
					return err //nolint:wrapcheck // the service names itself
				}
			}

			if len(p.Workers) == 0 {
				p.Logger.Warn("no_workers_registered")

				return nil
			}

			runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
			cancelRun = cancel

			if err := p.Client.Start(runCtx); err != nil {
				cancel()

				return err //nolint:wrapcheck // River names the failure
			}

			return nil
		},
		OnStop: func(ctx context.Context) error {
			if len(p.Workers) == 0 {
				return nil
			}

			defer cancelRun()

			stopCtx, cancel := context.WithTimeout(ctx, gracefulStop)
			defer cancel()

			if err := p.Client.Stop(stopCtx); err != nil {
				_ = p.Client.StopAndCancel(ctx)
			}

			for _, b := range p.Background {
				_ = b.Stop(ctx)
			}

			return nil
		},
	})
}
