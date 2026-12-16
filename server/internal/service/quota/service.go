package quota

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/domain/billing"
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

var errBadUsage = errors.New("quota: unknown kind or negative amount")

type QuotaService interface{ ports.QuotaService }

type quotaService struct {
	cfg       *config.Configuration
	repo      domain.Repository
	accounts  billing.Repository
	analytics *analytics.Client
	logger    *zap.Logger
	now       func() time.Time
}

func NewQuotaService(p service.Params, repo domain.Repository, accounts billing.Repository) QuotaService {
	return &quotaService{cfg: p.Config, repo: repo, accounts: accounts, analytics: p.Analytics, logger: p.Logger, now: time.Now}
}

func (s *quotaService) Reserve(ctx context.Context, kind ports.QuotaKind, n int64) (bool, error) {
	if n < 0 {
		return false, errBadUsage
	}

	if kind == kindAITokens || !s.cfg.BillingEnabled() {
		return true, s.Record(ctx, kind, n)
	}

	account, err := s.accounts.Get(ctx)
	if err != nil {
		return false, fmt.Errorf("read plan: %w", err)
	}

	limits, err := s.limits(account.Plan, kind)
	if err != nil {
		return false, err
	}

	if over(n, limits.Month) || over(n, limits.Day) {
		s.refused(ctx, kind)

		return false, nil
	}

	ok, err := s.repo.Reserve(ctx, domain.Use{Kind: kind, N: n, At: s.now()}, *limits)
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

func (s *quotaService) limits(plan types.Plan, kind ports.QuotaKind) (*domain.Limits, error) {
	monthly, err := s.monthlyLimit(plan, kind)
	if err != nil {
		return nil, err
	}

	return &domain.Limits{Month: monthly, Day: lo.Ternary(plan == types.PlanPaid, dailyLimit(s.cfg.Limits.PaidDaily, kind), -1)}, nil
}

func (s *quotaService) refused(ctx context.Context, kind ports.QuotaKind) {
	userID := types.UserID(ctx)

	s.logger.Warn("quota_refused", zap.String("user_id", userID.String()), zap.String("kind", string(kind)))
	s.analytics.Track(ctx, "quota_refused", map[string]any{"kind": string(kind)})
}

func (s *quotaService) monthlyLimit(plan types.Plan, kind ports.QuotaKind) (int64, error) {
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
