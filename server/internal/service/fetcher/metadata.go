package fetcher

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/fetcher"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const metaKeySuffix = ":meta"

func metaGap() fetch.Gap { return fetch.Gap{Min: time.Second, Max: time.Second, Serial: true} }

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
	attempts, err := w.repo.StartAttempts(ctx, lo.Map(group, func(i domain.Item, _ int) string { return i.ID }))
	if err != nil {
		return nil, err
	}

	return lo.FilterMap(group, func(i domain.Item, _ int) (*run, bool) {
		n, started := attempts[i.ID]

		return &run{w: w, job: job, item: i, url: i.URL, attempts: n, start: time.Now()}, started
	}), nil
}

func (r *run) metaResult(found map[string]sources.SavedPost, lookupErr error) result {
	if lookupErr != nil {
		return r.retry(fetch.ErrFetchFailed)
	}

	post, ok := found[r.item.URL]
	if !ok {
		return r.gone()
	}

	return done(depthText, func(ctx context.Context) error {
		return r.w.writePost(ctx, r.item.ID, post, thumbnail(post, nil))
	})
}

func (w *FetchWorker) metaFallback(ctx context.Context, job *river.Job[jobs.FetchItem], key string, runs []*run) error {
	if _, _, err := w.pacing.Block(ctx, key); err != nil {
		return err
	}

	args := job.Args
	inline := len(args.ItemIDs) == 1

	err := db.WithGroupTx(ctx, w.pool, func(ctx context.Context) error {
		_, err := w.items.UpdateMany(ctx, lo.Map(runs, func(r *run, _ int) string { return r.item.ID }), items.Changes{
			Only: types.Only{Statuses: []string{statusFetching}}, Status: new(statusQueued), Error: new(""),
		})
		if err != nil || inline {
			return err
		}

		_, err = w.queue.InsertMany(ctx, lo.Map(runs, func(r *run, _ int) river.InsertManyParams {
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

type pacing struct {
	repo domain.Repository
	now  func() time.Time
	mu   sync.Mutex
	live map[string]time.Time
}

func newPacing(repo domain.Repository) *pacing {
	return &pacing{repo: repo, now: time.Now, live: map[string]time.Time{}}
}

func (p *pacing) Acquire(ctx context.Context, key string, g fetch.Gap, live bool) (func(ok bool), time.Duration, error) {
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

	err := p.repo.UpdatePacing(ctx, key, func(s fetch.State) fetch.State {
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

		_ = p.repo.UpdatePacing(rctx, key, func(s fetch.State) fetch.State {
			s = fetch.Release(s, g, p.now(), rand.Float64()) //nolint:gosec // jitter, not security
			if ok {
				s = fetch.OK(s)
			}

			return s
		})
	}

	return release, 0, nil
}

func (p *pacing) Block(ctx context.Context, key string) (time.Time, time.Duration, error) {
	var (
		until   time.Time
		backoff time.Duration
	)

	err := p.repo.UpdatePacing(ctx, key, func(s fetch.State) fetch.State {
		next, u := fetch.Block(s, p.now())
		until, backoff = u, next.Backoff

		return next
	})
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("block fetch key %q: %w", key, err)
	}

	return until, backoff, nil
}
