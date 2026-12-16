package ask

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/ask"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/ask"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	quotaAsks      ports.QuotaKind = "asks"
	searchLimit                    = 8
	maxTokens                      = 800
	aiTimeout                      = 45 * time.Second
	outcomeAnswer                  = "answered"
	outcomeFell                    = "fell_back"
	outcomeQuota                   = "over_quota"
	outcomeNothing                 = "no_results"
)

type Service struct {
	pool      *pgxpool.Pool
	search    ports.Searcher
	ai        ports.AI
	quota     ports.Quota
	model     string
	analytics *analytics.Client
	logger    *zap.Logger
}

type result struct {
	answer  domain.Answer
	outcome string
	results int
}

type Params struct {
	fx.In
	service.Params

	Searcher ports.Searcher
	AI       ports.AI
	Quota    ports.Quota
}

func New(p Params) *Service {
	return &Service{
		pool: p.Pool, search: p.Searcher, ai: p.AI, quota: p.Quota, model: p.Config.AI.Models.Ask, analytics: p.Analytics, logger: p.Logger,
	}
}

func (s *Service) Ask(ctx context.Context, userID uuid.UUID, question string, filters ports.SearchParams) (domain.Answer, error) {
	start := time.Now()

	r, err := s.run(ctx, userID, question, filters)
	if err != nil {
		return domain.Answer{}, err
	}

	s.logger.Info("ask_done", zap.String("user_id", userID.String()), zap.Int("results", r.results),
		zap.Int("citations", len(r.answer.Citations)), zap.String("outcome", r.outcome),
		zap.Int64("duration_ms", time.Since(start).Milliseconds()))
	s.analytics.Track(ctx, userID, "ask", map[string]any{"result_count": r.results, "fell_back": r.answer.FellBack || r.answer.OverQuota})

	return r.answer, nil
}

func (s *Service) run(ctx context.Context, userID uuid.UUID, question string, filters ports.SearchParams) (result, error) {
	question = strings.TrimSpace(types.CleanText(question))
	if question == "" {
		return nothing(), nil
	}

	filters.Query, filters.Mode, filters.Limit = question, "hybrid", searchLimit

	found, err := s.search.Search(ctx, userID, filters)
	if err != nil {
		return result{}, err //nolint:wrapcheck // service errors are already classified
	}

	if len(found.Items) == 0 {
		return nothing(), nil
	}

	ok, err := s.quota.Reserve(ctx, userID, quotaAsks, 1)
	if err != nil {
		return result{}, err //nolint:wrapcheck // see above
	}

	if !ok {
		return result{answer: fallback(found.Items, true), outcome: outcomeQuota, results: len(found.Items)}, nil
	}

	cards, rows, err := s.load(ctx, userID, found.Items)
	if err != nil {
		return result{}, err
	}

	if len(cards) == 0 {
		return nothing(), nil
	}

	return s.complete(ctx, userID, question, cards, rows), nil
}

func (s *Service) complete(ctx context.Context, userID uuid.UUID, question string, cards []items.Card, rows []askItem) result {
	system, prompt := buildPrompt(question, rows)

	aiCtx, cancel := context.WithTimeout(ctx, aiTimeout)
	defer cancel()

	resp, err := s.ai.Complete(aiCtx, ports.CompleteRequest{
		Model: s.model, System: system, Prompt: prompt, MaxTokens: maxTokens, UserID: userID, Purpose: "ask",
	})

	text, cited := parseAnswer(resp.Text, len(cards))
	if err != nil || resp.Refused || text == "" {
		return result{answer: fallback(cards, false), outcome: outcomeFell, results: len(cards)}
	}

	return result{
		answer: domain.Answer{
			Text: text, Citations: lo.Map(cited, func(n int, _ int) domain.Citation { return domain.Citation{N: n, Card: cards[n-1]} }),
		},
		outcome: outcomeAnswer, results: len(cards),
	}
}

func (s *Service) load(ctx context.Context, userID uuid.UUID, cards []items.Card) ([]items.Card, []askItem, error) {
	var rows []askItem

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		rows, err = repo.Items(ctx, tx, lo.Map(cards, func(c items.Card, _ int) string { return c.ID }))

		return err //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // see above
	}

	byID := lo.KeyBy(rows, func(r askItem) string { return r.ID })
	kept := lo.Filter(cards, func(c items.Card, _ int) bool {
		_, ok := byID[c.ID]

		return ok
	})

	return kept, lo.Map(kept, func(c items.Card, _ int) askItem { return byID[c.ID] }), nil
}

func nothing() result { return result{outcome: outcomeNothing} }

func fallback(cards []items.Card, overQuota bool) domain.Answer {
	return domain.Answer{Fallback: cards, FellBack: !overQuota, OverQuota: overQuota}
}
