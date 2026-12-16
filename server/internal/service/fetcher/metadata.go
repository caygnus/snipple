package fetcher

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/fetcher"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/fetcher"
	"github.com/omkar273/snipple/server/internal/repository/postgres/fetcher/dbgen"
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
				return err
			}

			if started {
				runs = append(runs, &run{w: w, job: job, item: group[i], url: group[i].URL, attempts: attempts, start: time.Now()})
			}
		}

		return nil
	})

	return runs, err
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
			return err
		}

		if inline {
			return nil
		}

		_, err := river.ClientFromContext[pgx.Tx](ctx).InsertManyTx(ctx, tx, lo.Map(runs, func(r *run, _ int) river.InsertManyParams {
			return river.InsertManyParams{Args: jobs.FetchItem{UserID: args.UserID, ItemIDs: []string{r.item.ID}, Want: args.Want, Live: args.Live}}
		}))

		return err
	})
	if err != nil || !inline {
		return err
	}

	return w.fetchOne(ctx, job, runs[0].item)
}

const (
	liveGrace      = 5 * time.Second
	releaseTimeout = 10 * time.Second
)

type Pacing struct {
	pool *pgxpool.Pool
	now  func() time.Time
	mu   sync.Mutex
	live map[string]time.Time
}

func NewPacing(pool *pgxpool.Pool) *Pacing {
	return &Pacing{pool: pool, now: time.Now, live: map[string]time.Time{}}
}

func (p *Pacing) Acquire(ctx context.Context, key string, g fetch.Gap, live bool) (func(ok bool), time.Duration, error) {
	noop := func(bool) {}
	if g == (fetch.Gap{}) {
		return noop, 0, nil
	}

	now := p.now()

	if !live {
		p.mu.Lock()
		hint := p.live[key]
		p.mu.Unlock()

		if wait := hint.Add(liveGrace).Sub(now); wait > 0 {
			return noop, wait, nil
		}
	}

	var wait time.Duration

	err := p.apply(ctx, key, func(s fetch.State) fetch.State {
		var next fetch.State

		next, wait = fetch.Acquire(s, g, now)

		return next
	})
	if err != nil {
		return noop, 0, fmt.Errorf("acquire fetch slot %q: %w", key, err)
	}

	if wait > 0 {
		if live {
			p.mu.Lock()
			p.live[key] = now.Add(wait)
			p.mu.Unlock()
		}

		return noop, wait, nil
	}

	release := func(ok bool) {
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), releaseTimeout)
		defer cancel()

		_ = p.apply(rctx, key, func(s fetch.State) fetch.State {
			s = fetch.Release(s, g, p.now(), rand.Float64()) //nolint:gosec // jitter, not security
			if ok {
				s = fetch.OK(s)
			}

			return s
		})
	}

	return release, 0, nil
}

func (p *Pacing) Block(ctx context.Context, key string) (time.Time, time.Duration, error) {
	var (
		until   time.Time
		backoff time.Duration
	)

	err := p.apply(ctx, key, func(s fetch.State) fetch.State {
		next, u := fetch.Block(s, p.now())
		until, backoff = u, next.Backoff

		return next
	})
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("block fetch key %q: %w", key, err)
	}

	return until, backoff, nil
}

func (p *Pacing) Paused(ctx context.Context) (map[string]bool, error) {
	var keys []string

	err := db.WithSystem(ctx, p.pool, func(tx pgx.Tx) error {
		var err error

		keys, err = dbgen.New(tx).PausedFetchKeys(ctx)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read paused fetch keys: %w", err)
	}

	return lo.SliceToMap(keys, func(k string) (string, bool) { return k, true }), nil
}

func (p *Pacing) apply(ctx context.Context, key string, rule func(fetch.State) fetch.State) error {
	return db.WithSystem(ctx, p.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		if err := q.EnsureFetchPacing(ctx, key); err != nil {
			return err
		}

		row, err := q.LockFetchPacing(ctx, key)
		if err != nil {
			return err
		}

		before := fetch.State{
			NextAllowedAt: row.NextAllowedAt.Time,
			PausedUntil:   row.PausedUntil.Time,
			Backoff:       time.Duration(row.BackoffSeconds) * time.Second,
		}

		after := rule(before)
		if after == before {
			return nil
		}

		return q.SaveFetchPacing(ctx, dbgen.SaveFetchPacingParams{
			Platform:       key,
			NextAllowedAt:  pgtype.Timestamptz{Time: after.NextAllowedAt, Valid: true},
			PausedUntil:    pgtype.Timestamptz{Time: after.PausedUntil, Valid: true},
			BackoffSeconds: int32(after.Backoff / time.Second), //nolint:gosec // at most 86400
		})
	})
}
