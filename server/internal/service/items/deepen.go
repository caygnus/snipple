package items

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/pkg/sources"
)

var deepenStatuses = []string{"ready", "failed", "needs_retry"} //nolint:gochecknoglobals // the closed set of statuses an open may deepen

func deepenable(reg *sources.Registry, t domain.DeepenTarget) bool {
	a, known := reg.Lookup(t.Platform)

	return t.Depth == "text" && known && a.Info().HasMedia && lo.Contains(deepenStatuses, t.Status)
}

var errItemGone = errors.New("item missing or archived")

type deepenWorker struct {
	river.WorkerDefaults[jobs.DeepenItem]

	pool     *pgxpool.Pool
	registry *sources.Registry
}

func RegisterDeepen(pool *pgxpool.Pool, reg *sources.Registry) func(*river.Workers) {
	w := &deepenWorker{pool: pool, registry: reg}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *deepenWorker) Work(ctx context.Context, job *river.Job[jobs.DeepenItem]) error {
	a := job.Args

	return db.WithUser(ctx, w.pool, a.UserID, func(tx pgx.Tx) error { //nolint:wrapcheck // the job logger records the failure
		targets, err := repo.LockDeepenTargets(ctx, tx, a.UserID, []string{a.ItemID})
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		t, found := lo.First(targets)
		switch {
		case !found:
			return river.JobCancel(errItemGone)
		case !deepenable(w.registry, t):
			return nil
		}

		if err := repo.MarkDeepenQueued(ctx, tx, t.ID); err != nil {
			return err //nolint:wrapcheck // see above
		}

		fetch := jobs.FetchItem{UserID: a.UserID, ItemIDs: []string{t.ID}, Want: "media", Live: true}
		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, fetch, nil)

		return err //nolint:wrapcheck // see above
	})
}
