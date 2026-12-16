package jobqueue

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
)

type Queue struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
}

func New(pool *pgxpool.Pool, riverClient *river.Client[pgx.Tx]) *Queue {
	return &Queue{pool: pool, riverClient: riverClient}
}

func (q *Queue) Insert(ctx context.Context, job river.JobArgs, opts *river.InsertOpts) error {
	return db.WithTx(ctx, q.pool, func(tx pgx.Tx) error {
		_, err := q.riverClient.InsertTx(ctx, tx, job, opts)

		return err
	})
}

func (q *Queue) InsertMany(ctx context.Context, jobs []river.InsertManyParams) (queued int, err error) {
	if len(jobs) == 0 {
		return 0, nil
	}

	err = db.WithTx(ctx, q.pool, func(tx pgx.Tx) error {
		results, err := q.riverClient.InsertManyTx(ctx, tx, jobs)
		queued = lo.CountBy(results, func(r *rivertype.JobInsertResult) bool { return !r.UniqueSkippedAsDuplicate })

		return err
	})

	return queued, err
}
