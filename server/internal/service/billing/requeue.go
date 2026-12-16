package billing

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
)

const requeueBatch = 100

type requeueWorker struct {
	river.WorkerDefaults[jobs.RequeueOverQuota]

	service *Service
}

func RegisterRequeue(s *Service) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, &requeueWorker{service: s}) }
}

func (w *requeueWorker) Work(ctx context.Context, job *river.Job[jobs.RequeueOverQuota]) error {
	err := w.service.requeueUser(ctx, river.ClientFromContext[pgx.Tx](ctx), job.Args.UserID, false)

	return err
}

func (s *Service) requeueUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID, liveOnly bool) error {
	total := 0

	for after := ""; ; {
		var ids []string

		err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
			q := dbgen.New(tx)

			var err error

			ids, err = q.OverQuotaBatch(ctx, dbgen.OverQuotaBatchParams{AfterID: after, LiveOnly: liveOnly, BatchLimit: requeueBatch})
			if err != nil || len(ids) == 0 {
				return err //nolint:wrapcheck // wrapped below
			}

			n, err := q.RequeueItems(ctx, ids)
			if err != nil {
				return err //nolint:wrapcheck // wrapped below
			}

			total += int(n)

			_, err = rc.InsertManyTx(ctx, tx, lo.Map(ids, func(id string, _ int) river.InsertManyParams {
				return river.InsertManyParams{Args: jobs.ProcessItem{UserID: userID, ItemID: id, Depth: "text"}}
			}))

			return err //nolint:wrapcheck // wrapped below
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
