package imports

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/imports"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	tickInterval = 30 * time.Second
	metaSuffix   = ":meta"
	metaBatch    = 50

	captionPerUser, captionTotal = 20, 100
	batchPerUser, batchTotal     = 50, 200
	singlePerUser, singleTotal   = 10, 40
)

type ImportTickWorker struct {
	river.WorkerDefaults[jobs.ImportTick]

	service *Service
}

func Register(p service.Params, reg *sources.Registry, store *media.Store) func(*river.Workers) {
	s := &Service{pool: p.Pool, registry: reg, store: store, cfg: p.Config, analytics: p.Analytics, logger: p.Logger}

	return func(ws *river.Workers) {
		river.AddWorker(ws, &ImportFileWorker{service: s})
		river.AddWorker(ws, &ImportTickWorker{service: s})
	}
}

func PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{river.NewPeriodicJob(
		river.PeriodicInterval(tickInterval),
		func() (river.JobArgs, *river.InsertOpts) { return jobs.ImportTick{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)}
}

func (w *ImportTickWorker) Work(ctx context.Context, _ *river.Job[jobs.ImportTick]) error {
	var (
		queued   int
		finished []domain.Finished
	)

	err := db.WithSystem(ctx, w.service.pool, func(tx pgx.Tx) error {
		var err error

		if queued, err = w.enqueue(ctx, tx); err != nil {
			return err
		}

		finished, err = repo.FinishImports(ctx, tx)

		return err //nolint:wrapcheck // the job logger records the failure
	})
	if err != nil {
		return err //nolint:wrapcheck // the job logger records the failure
	}

	for _, f := range finished {
		w.service.analytics.Track(ctx, f.UserID, "import_finished", map[string]any{keyPlatform: f.Platform, "count": f.Count, "failed": f.Failed})
	}

	w.service.logger.Info("import_tick", zap.Int("queued", queued), zap.Int("finished", len(finished)))

	return nil
}

func (w *ImportTickWorker) lists(ctx context.Context, tx pgx.Tx) (meta, paused []string, err error) { //nolint:nonamedreturns // two slices of one type
	keys, err := repo.PausedKeys(ctx, tx)
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // the job logger records the failure
	}

	slugs := lo.Map(w.service.registry.All(), func(i sources.Info, _ int) string { return i.Slug })

	paused = lo.Filter(slugs, func(s string, _ int) bool { return lo.Contains(keys, s) })
	meta = lo.Filter(slugs, func(s string, _ int) bool {
		a, _ := w.service.registry.Lookup(s)
		_, ok := a.(sources.MetadataSource)

		return ok && !lo.Contains(keys, s+metaSuffix)
	})

	return meta, paused, nil
}

func (w *ImportTickWorker) enqueue(ctx context.Context, tx pgx.Tx) (int, error) {
	meta, paused, err := w.lists(ctx, tx)
	if err != nil {
		return 0, err
	}

	captions, err := repo.NextItems(ctx, tx, captionPerUser, captionTotal, nil, []string{}, true)
	if err != nil {
		return 0, err //nolint:wrapcheck // the job logger records the failure
	}

	batched, err := repo.NextItems(ctx, tx, batchPerUser, batchTotal, meta, paused, false)
	if err != nil {
		return 0, err //nolint:wrapcheck // the job logger records the failure
	}

	singles, err := repo.NextItems(ctx, tx, singlePerUser, singleTotal, nil, lo.Uniq(append(append([]string{}, meta...), paused...)), false)
	if err != nil {
		return 0, err //nolint:wrapcheck // the job logger records the failure
	}

	params := lo.Map(captions, func(p domain.Picked, _ int) river.InsertManyParams {
		return river.InsertManyParams{Args: jobs.ProcessItem{UserID: p.UserID, ItemID: p.ItemID, Depth: "text"}}
	})

	groups := lo.GroupBy(batched, func(p domain.Picked) [2]string { return [2]string{p.UserID.String(), p.Platform} })
	for _, group := range groups {
		for _, chunk := range lo.Chunk(group, metaBatch) {
			params = append(params, river.InsertManyParams{Args: jobs.FetchItem{
				UserID: chunk[0].UserID, Want: string(fetch.WantMetadata),
				ItemIDs: lo.Map(chunk, func(p domain.Picked, _ int) string { return p.ItemID }),
			}})
		}
	}

	params = append(params, lo.Map(singles, func(p domain.Picked, _ int) river.InsertManyParams {
		return river.InsertManyParams{Args: jobs.FetchItem{UserID: p.UserID, ItemIDs: []string{p.ItemID}, Want: string(fetch.WantMetadata)}}
	})...)

	if len(params) == 0 {
		return 0, nil
	}

	_, err = river.ClientFromContext[pgx.Tx](ctx).InsertManyTx(ctx, tx, params)

	return len(params), err //nolint:wrapcheck // the job logger records the failure
}
