package quota

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domain "github.com/omkar273/snipple/server/internal/domain/quota"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	kindSaves        ports.QuotaKind = "saves"
	kindAudioSeconds ports.QuotaKind = "audio_seconds"
	kindAsks         ports.QuotaKind = "asks"
	kindAITokens     ports.QuotaKind = "ai_tokens"
)

type itemStatus string

const (
	itemOverQuota itemStatus = "over_quota"
	itemQueued    itemStatus = "queued"
)

const requeueBatch = 100

var errBadUsage = errors.New("quota: unknown kind or negative amount")

type QuotaService interface {
	ports.QuotaService
	MonthlyReset(ctx context.Context) error
}

type quotaService struct {
	pool      *pgxpool.Pool
	cfg       *config.Configuration
	repo      domain.Repository
	items     items.Repository
	queue     ports.JobQueue
	analytics *analytics.Client
	logger    *zap.Logger
	now       func() time.Time
}

func NewQuotaService(p service.Params, repo domain.Repository, itemRepository items.Repository, queue ports.JobQueue) QuotaService {
	return &quotaService{
		pool: p.Pool, cfg: p.Config, repo: repo, items: itemRepository, queue: queue,
		analytics: p.Analytics, logger: p.Logger, now: time.Now,
	}
}

func (s *quotaService) Reserve(ctx context.Context, kind ports.QuotaKind, n int64) (bool, error) {
	if kind == kindAITokens {
		return true, s.Record(ctx, kind, n)
	}

	if n < 0 || !validKind(kind) {
		return false, errBadUsage
	}

	limit := s.limit(kind)
	if limit >= 0 && n > limit {
		s.refused(ctx, kind)

		return false, nil
	}

	ok, err := s.repo.Reserve(ctx, domain.Use{Kind: kind, N: n, At: s.now()}, limit)
	if err != nil {
		return false, fmt.Errorf("reserve: %w", err)
	}

	if !ok {
		s.refused(ctx, kind)
	}

	return ok, nil
}

func (s *quotaService) Record(ctx context.Context, kind ports.QuotaKind, n int64) error {
	if n < 0 || !validKind(kind) {
		return errBadUsage
	}

	return s.repo.Record(ctx, domain.Use{Kind: kind, N: n, At: s.now()})
}

func (s *quotaService) refused(ctx context.Context, kind ports.QuotaKind) {
	userID := types.UserID(ctx)

	s.logger.Warn("quota_refused", zap.String("user_id", userID.String()), zap.String("kind", string(kind)))
	s.analytics.Track(ctx, "quota_refused", map[string]any{"kind": string(kind)})
}

func (s *quotaService) limit(kind ports.QuotaKind) int64 {
	saves, audioSeconds, asks := s.cfg.MonthlyLimits()

	switch kind {
	case kindSaves:
		return saves
	case kindAudioSeconds:
		return audioSeconds
	default:
		return asks
	}
}

func validKind(kind ports.QuotaKind) bool {
	return lo.Contains([]ports.QuotaKind{kindSaves, kindAudioSeconds, kindAsks, kindAITokens}, kind)
}

type daily struct{}

func (daily) Next(t time.Time) time.Time {
	t = t.UTC()
	next := time.Date(t.Year(), t.Month(), t.Day(), 0, 5, 0, 0, time.UTC)

	if !next.After(t) {
		next = next.AddDate(0, 0, 1)
	}

	return next
}

func PeriodicJob() *river.PeriodicJob {
	return river.NewPeriodicJob(daily{}, func() (river.JobArgs, *river.InsertOpts) { return jobs.MonthlyQuotaReset{}, nil }, nil)
}

type monthlyResetWorker struct {
	river.WorkerDefaults[jobs.MonthlyQuotaReset]

	service QuotaService
}

func RegisterMonthlyReset(s QuotaService) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, &monthlyResetWorker{service: s}) }
}

func (w *monthlyResetWorker) Work(ctx context.Context, _ *river.Job[jobs.MonthlyQuotaReset]) error {
	return w.service.MonthlyReset(ctx)
}

func (s *quotaService) MonthlyReset(ctx context.Context) error {
	if s.now().UTC().Day() != 1 {
		return nil
	}

	//lint:all-users each user with waiting saves is requeued in their own context
	ids, err := s.repo.OverQuotaAllUsers(ctx)
	if err != nil {
		return fmt.Errorf("list users over quota: %w", err)
	}

	return errors.Join(lo.Map(ids, func(id uuid.UUID, _ int) error {
		err := s.requeue(types.WithUserID(ctx, id))
		if err != nil {
			s.logger.Error("quota_requeue_failed", zap.String("user_id", id.String()), zap.Error(err))
		}

		return err
	})...)
}

func (s *quotaService) requeue(ctx context.Context) error {
	userID, total := types.UserID(ctx), 0
	filter := items.ListFilter{Statuses: []string{string(itemOverQuota)}, SortOrder: types.SortOldest, Limit: requeueBatch}

	for {
		page, err := s.items.List(ctx, filter)
		if err != nil {
			return fmt.Errorf("list over quota: %w", err)
		}

		err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) error {
			ids, err := s.items.UpdateMany(ctx, lo.Map(page.Items, func(c items.Card, _ int) string { return c.ID }), items.Changes{
				Only: types.Only{Statuses: []string{string(itemOverQuota)}}, Status: new(string(itemQueued)),
			})
			if err != nil {
				return err
			}

			total += len(ids)

			_, err = s.queue.InsertMany(ctx, lo.Map(ids, func(id string, _ int) river.InsertManyParams {
				return river.InsertManyParams{Args: jobs.ProcessItem{UserID: userID, ItemID: id, Depth: "text"}}
			}))

			return err
		})
		if err != nil {
			return fmt.Errorf("requeue batch: %w", err)
		}

		if !page.HasMore {
			break
		}

		filter.Cursor = page.NextCursor
	}

	s.logger.Info("quota_requeued", zap.String("user_id", userID.String()), zap.Int("count", total))

	return nil
}
