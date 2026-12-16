package resurface

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
)

type hourly struct{}

func (hourly) Next(t time.Time) time.Time { return t.Truncate(time.Hour).Add(time.Hour) }

func DigestPeriodicJob() *river.PeriodicJob {
	return river.NewPeriodicJob(hourly{}, func() (river.JobArgs, *river.InsertOpts) { return jobs.DigestTick{}, nil }, nil)
}

type DigestTickWorker struct {
	river.WorkerDefaults[jobs.DigestTick]
	pool   *pgxpool.Pool
	now    func() time.Time
	logger *zap.Logger
}

func newDigestTickWorker(pool *pgxpool.Pool, logger *zap.Logger) *DigestTickWorker {
	return &DigestTickWorker{pool: pool, now: time.Now, logger: logger}
}

func RegisterDigestTick(w *DigestTickWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *DigestTickWorker) Work(ctx context.Context, _ *river.Job[jobs.DigestTick]) error {
	var due int

	err := db.WithSystem(ctx, w.pool, func(tx pgx.Tx) error {
		ids, err := repo.UsersDueForDigest(ctx, tx, w.now())
		if err != nil || len(ids) == 0 {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		due = len(ids)
		opts := &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: time.Hour}}

		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertManyTx(ctx, tx, lo.Map(ids, func(id uuid.UUID, _ int) river.InsertManyParams {
			return river.InsertManyParams{Args: jobs.WeeklyDigest{UserID: id}, InsertOpts: opts}
		}))

		return err //nolint:wrapcheck // an unclassified queue error is a generic 500
	})
	if err != nil {
		return fmt.Errorf("digest tick: %w", err)
	}

	w.logger.Info("digest_tick", zap.Int("due", due))

	return nil
}
