package fetcher

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/repository/postgres/fetcher/dbgen"
	"github.com/omkar273/snipple/server/pkg/fetch"
)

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

		return err //nolint:wrapcheck // wrapped below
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
			return err //nolint:wrapcheck // callers wrap
		}

		row, err := q.LockFetchPacing(ctx, key)
		if err != nil {
			return err //nolint:wrapcheck // callers wrap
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

		return q.SaveFetchPacing(ctx, dbgen.SaveFetchPacingParams{ //nolint:wrapcheck // callers wrap
			Platform:       key,
			NextAllowedAt:  pgtype.Timestamptz{Time: after.NextAllowedAt, Valid: true},
			PausedUntil:    pgtype.Timestamptz{Time: after.PausedUntil, Valid: true},
			BackoffSeconds: int32(after.Backoff / time.Second), //nolint:gosec // at most 86400
		})
	})
}
