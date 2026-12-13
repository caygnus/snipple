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

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/domain/jobs"
)

// Worker counts per queue.
const (
	liveWorkers     = 8
	bulkWorkers     = 3
	fetchWorkers    = 4
	periodicWorkers = 2
)

// gracefulStop lets running jobs finish before they are canceled; the worker's fx stop timeout is 115 s.
const gracefulStop = 110 * time.Second

// WorkerModule is the worker mode: a River client on the four queues running every lane's workers and periodic jobs.
func WorkerModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("worker", fx.Provide(newWorkerClient), fx.Invoke(runWorker))
}

type workerParams struct {
	fx.In

	Pool      *pgxpool.Pool
	Analytics *analytics.Client
	Logger    *zap.Logger
	Workers   []WorkerReg          `group:"workers"`
	Periodic  []*river.PeriodicJob `group:"periodic"`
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
	Workers    []WorkerReg  `group:"workers"`
	Background []Background `group:"background"`
}

func runWorker(p runParams) {
	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			for _, b := range p.Background {
				if err := b.Start(ctx); err != nil {
					return err //nolint:wrapcheck // the service names itself
				}
			}

			// River refuses to start with no worker; until a lane registers one the process idles.
			if len(p.Workers) == 0 {
				p.Logger.Warn("no_workers_registered")

				return nil
			}

			return p.Client.Start(ctx) //nolint:wrapcheck // River names the failure
		},
		OnStop: func(ctx context.Context) error {
			if len(p.Workers) == 0 {
				return nil
			}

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
