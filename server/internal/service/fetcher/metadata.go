package fetcher

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/fetcher"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/fetcher"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const metaKeySuffix = ":meta"

func metaGap() fetch.Gap { return fetch.Gap{Min: time.Second, Max: time.Second, Serial: true} }

//nolint:ireturn // the adapter capability is an interface
func (w *FetchWorker) metaSource(slug string) (sources.MetadataSource, bool) {
	a, _ := w.registry.Lookup(slug)
	m, ok := a.(sources.MetadataSource)

	return m, ok
}

func (w *FetchWorker) fetchMeta(ctx context.Context, job *river.Job[jobs.FetchItem], slug string, src sources.MetadataSource, group []domain.Item) error {
	key := slug + metaKeySuffix

	release, wait, err := w.pacing.Acquire(ctx, key, metaGap(), job.Args.Live)
	if err != nil {
		return err
	}

	if wait > 0 {
		return river.JobSnooze(wait)
	}

	var runs []*run

	defer func() { release(lo.SomeBy(runs, func(r *run) bool { return r.ok })) }()

	runs, err = w.startRuns(ctx, job, group)
	if err != nil || len(runs) == 0 {
		return err
	}

	found, err := src.Lookup(ctx, w.httpClient, lo.Map(runs, func(r *run, _ int) sources.SavedPost {
		return sources.SavedPost{URL: r.item.URL, Platform: r.item.Platform, ExternalID: r.item.ExternalID}
	}))
	if errors.Is(err, sources.ErrNoMetadata) {
		return w.metaFallback(ctx, job, key, runs)
	}

	byURL := lo.KeyBy(found, func(p sources.SavedPost) string { return p.URL })

	var snooze time.Duration

	for _, r := range runs {
		res := r.metaResult(byURL, err)
		snooze = max(snooze, res.snooze)

		if res.snooze > 0 {
			continue
		}

		if err := r.conclude(ctx, res); err != nil {
			return err
		}
	}

	if snooze > 0 {
		return river.JobSnooze(snooze)
	}

	return nil
}

func (w *FetchWorker) startRuns(ctx context.Context, job *river.Job[jobs.FetchItem], group []domain.Item) ([]*run, error) {
	var runs []*run

	err := db.WithUser(ctx, w.pool, job.Args.UserID, func(tx pgx.Tx) error {
		for i := range group {
			attempts, started, err := repo.StartAttempt(ctx, tx, job.Args.UserID, group[i].ID)
			if err != nil {
				return err //nolint:wrapcheck // the job logger records the failure
			}

			if started {
				runs = append(runs, &run{w: w, job: job, item: group[i], url: group[i].URL, attempts: attempts, start: time.Now()})
			}
		}

		return nil
	})

	return runs, err //nolint:wrapcheck // the job logger records the failure
}

func (r *run) metaResult(found map[string]sources.SavedPost, lookupErr error) result {
	if lookupErr != nil {
		return r.retry(fetch.ErrFetchFailed)
	}

	post, ok := found[r.item.URL]
	if !ok {
		return r.gone()
	}

	return done(depthText, func(ctx context.Context, tx pgx.Tx) error {
		return writePost(ctx, tx, r.job.Args.UserID, r.item.ID, post, thumbnail(post, nil))
	})
}

func (w *FetchWorker) metaFallback(ctx context.Context, job *river.Job[jobs.FetchItem], key string, runs []*run) error {
	if _, _, err := w.pacing.Block(ctx, key); err != nil {
		return err
	}

	args := job.Args
	inline := len(args.ItemIDs) == 1

	err := db.WithUser(ctx, w.pool, args.UserID, func(tx pgx.Tx) error {
		if err := repo.RequeueForFetcher(ctx, tx, args.UserID, lo.Map(runs, func(r *run, _ int) string { return r.item.ID })); err != nil {
			return err //nolint:wrapcheck // the job logger records the failure
		}

		if inline {
			return nil
		}

		_, err := river.ClientFromContext[pgx.Tx](ctx).InsertManyTx(ctx, tx, lo.Map(runs, func(r *run, _ int) river.InsertManyParams {
			return river.InsertManyParams{Args: jobs.FetchItem{UserID: args.UserID, ItemIDs: []string{r.item.ID}, Want: args.Want, Live: args.Live}}
		}))

		return err //nolint:wrapcheck // the job logger records the failure
	})
	if err != nil || !inline {
		return err //nolint:wrapcheck // the job logger records the failure
	}

	return w.fetchOne(ctx, job, runs[0].item)
}
