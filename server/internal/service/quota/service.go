package quota

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/repository/postgres/quota/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	kindSaves        ports.QuotaKind = "saves"
	kindAudioSeconds ports.QuotaKind = "audio_seconds"
	kindAsks         ports.QuotaKind = "asks"
	kindAITokens     ports.QuotaKind = "ai_tokens"
)

var errBadUsage = errors.New("quota: unknown kind or negative amount")

type Service struct {
	cfg       *config.Configuration
	pool      *pgxpool.Pool
	analytics *analytics.Client
	logger    *zap.Logger
	Now       func() time.Time
}

func New(p service.Params) *Service {
	return &Service{cfg: p.Config, pool: p.Pool, analytics: p.Analytics, logger: p.Logger, Now: time.Now}
}

func (s *Service) Reserve(ctx context.Context, userID uuid.UUID, kind ports.QuotaKind, n int64) (bool, error) {
	var ok bool

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		ok, err = s.ReserveTx(ctx, tx, userID, kind, n)

		return err
	})

	return ok, err //nolint:wrapcheck // an unclassified database error is a generic 500
}

func (s *Service) Record(ctx context.Context, userID uuid.UUID, kind ports.QuotaKind, n int64) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error { //nolint:wrapcheck // an unclassified database error is a generic 500
		return s.recordTx(ctx, tx, userID, kind, n)
	})
}

func (s *Service) ReserveTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID, kind ports.QuotaKind, n int64) (bool, error) {
	if n < 0 {
		return false, errBadUsage
	}

	if kind == kindAITokens || !s.cfg.BillingEnabled() {
		return true, s.recordTx(ctx, tx, userID, kind, n)
	}

	q := dbgen.New(tx)

	plan, err := q.GetPlan(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("read plan: %w", err)
	}

	monthLim, dayLim, err := s.limits(types.Plan(plan), kind)
	if err != nil {
		return false, err
	}

	if over(n, monthLim) || over(n, dayLim) {
		s.refused(ctx, userID, kind)

		return false, nil
	}

	ok, err := s.reserve(ctx, tx, userID, kind, n, monthLim, dayLim)
	if err == nil && !ok {
		s.refused(ctx, userID, kind)
	}

	return ok, err
}

func (s *Service) limits(plan types.Plan, kind ports.QuotaKind) (int64, int64, error) { //nolint:revive,gocritic // nonamedreturns bans names, so the order is documented: monthly, daily
	monthLim, err := s.monthlyLimit(plan, kind)
	if err != nil {
		return 0, 0, err
	}

	if plan != types.PlanPaid {
		return monthLim, -1, nil
	}

	return monthLim, dailyLimit(s.cfg.Limits.PaidDaily, kind), nil
}

func (s *Service) reserve(ctx context.Context, tx pgx.Tx, userID uuid.UUID, kind ports.QuotaKind, n, monthLim, dayLim int64) (bool, error) {
	sp, err := tx.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("savepoint: %w", err)
	}

	q := dbgen.New(sp)
	now := s.Now().UTC()

	_, err = q.ReserveMonthly(ctx, dbgen.ReserveMonthlyParams{
		UserID: userID, Month: month(now), Kind: string(kind), N: n, Lim: monthLim,
	})
	if err == nil && dayLim >= 0 {
		_, err = q.ReserveDaily(ctx, dbgen.ReserveDailyParams{
			UserID: userID, Day: day(now), Kind: string(kind), N: n, Lim: dayLim,
		})
	}

	if err != nil {
		_ = sp.Rollback(ctx)

		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}

		return false, fmt.Errorf("reserve: %w", err)
	}

	return true, sp.Commit(ctx) //nolint:wrapcheck // an unclassified database error is a generic 500
}

func (s *Service) recordTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID, kind ports.QuotaKind, n int64) error {
	if n < 0 || !validKind(kind) {
		return errBadUsage
	}

	q := dbgen.New(tx)
	now := s.Now().UTC()

	if err := q.RecordMonthly(ctx, dbgen.RecordMonthlyParams{UserID: userID, Month: month(now), Kind: string(kind), N: n}); err != nil {
		return fmt.Errorf("record monthly: %w", err)
	}

	if err := q.RecordDaily(ctx, dbgen.RecordDailyParams{UserID: userID, Day: day(now), Kind: string(kind), N: n}); err != nil {
		return fmt.Errorf("record daily: %w", err)
	}

	return nil
}

func (s *Service) refused(ctx context.Context, userID uuid.UUID, kind ports.QuotaKind) {
	s.logger.Warn("quota_refused", zap.String("user_id", userID.String()), zap.String("kind", string(kind)))
	s.analytics.Track(ctx, userID, "quota_refused", map[string]any{"kind": string(kind)})
}

func (s *Service) monthlyLimit(plan types.Plan, kind ports.QuotaKind) (int64, error) {
	saves, audio, asks := s.cfg.PlanLimits(plan)

	switch kind {
	case kindSaves:
		return saves, nil
	case kindAudioSeconds:
		return audio, nil
	case kindAsks:
		return asks, nil
	case kindAITokens:
		return -1, nil
	}

	return 0, errBadUsage
}

func dailyLimit(l config.Limit, kind ports.QuotaKind) int64 {
	switch kind {
	case kindSaves:
		return l.Saves
	case kindAudioSeconds:
		return l.AudioSeconds
	default:
		return l.Asks
	}
}

func validKind(kind ports.QuotaKind) bool {
	switch kind {
	case kindSaves, kindAudioSeconds, kindAsks, kindAITokens:
		return true
	}

	return false
}

func over(n, limit int64) bool { return limit >= 0 && n > limit }

func month(t time.Time) pgtype.Date {
	return pgtype.Date{Time: time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), Valid: true}
}

func day(t time.Time) pgtype.Date {
	return pgtype.Date{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
}
