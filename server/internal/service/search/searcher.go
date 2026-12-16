package search

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domain "github.com/omkar273/snipple/server/internal/domain/search"
	itemsrepo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/search"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/hybridsearch"
)

const (
	defaultLimit = 10
	maxLimit     = 50
	modeRerank   = "rerank"
)

var itemsSchema = hybridsearch.Schema{ //nolint:gochecknoglobals // a constant description of the items tables
	Docs: "app.items", ID: "id", Owner: "user_id", TSV: "search_tsv", Sort: "saved_at",
	Vecs: "app.item_embeddings", VecDoc: "item_id", VecOwner: "user_id", Vec: "embedding",
	TSConfig: "simple", DocScope: "d.record_status = 'active'",
}

var modes = []string{"keyword", "embedding", "hybrid", modeRerank} //nolint:gochecknoglobals // the closed set of request modes

type Searcher struct {
	pool      *pgxpool.Pool
	ai        ports.AI
	cfg       *config.Configuration
	analytics *analytics.Client
	logger    *zap.Logger
}

func NewSearcher(p service.Params, ai ports.AI) *Searcher {
	return &Searcher{pool: p.Pool, ai: ai, cfg: p.Config, analytics: p.Analytics, logger: p.Logger}
}

func (s *Searcher) Search(ctx context.Context, userID uuid.UUID, p ports.SearchParams) (ports.SearchResult, error) {
	start := time.Now()
	text := types.CleanText(p.Query)
	requested := s.mode(ctx, userID, p.Mode)
	mode := resolve(requested)
	limit := lo.Clamp(lo.Ternary(p.Limit > 0, p.Limit, defaultLimit), 1, maxLimit)

	res := ports.SearchResult{ModeUsed: mode, Items: []items.Card{}, Scores: []float64{}} //nolint:forbidigo // relevance ranks, not exact values
	if strings.TrimSpace(text) == "" {
		return res, nil
	}

	var vector []float32 //nolint:forbidigo // embedding components are not money or exact values
	if mode != string(hybridsearch.ModeKeyword) {
		var err error

		if vector, err = s.embed(ctx, text); err != nil {
			s.logger.Warn("search_fell_back", zap.String("error_class", errorClass(err)))

			res.ModeUsed, res.FellBackToKeyword = string(hybridsearch.ModeKeyword), true
		}
	}

	sql, args, err := itemsSchema.Build(hybridsearch.Query{
		Mode: hybridsearch.Mode(res.ModeUsed), Text: text, Vector: vector, Owner: userID, Where: conds(p),
		Limit: lo.Ternary(requested == modeRerank, max(limit, rerankN), limit),
	})
	if err != nil {
		return ports.SearchResult{}, err //nolint:wrapcheck // the builder errors are programmer errors, a generic 500
	}

	cards, scores, err := s.run(ctx, userID, sql, args)
	if err != nil {
		return ports.SearchResult{}, err
	}

	res.Items, res.Scores = cards, scores

	if requested == modeRerank && res.ModeUsed == string(hybridsearch.ModeHybrid) && len(cards) > 0 {
		res = s.rerank(ctx, userID, text, limit, res)
	} else {
		res = head(res, limit)
	}

	elapsed := time.Since(start)

	s.logger.Info("search_done", zap.String("mode_used", res.ModeUsed), zap.Bool("fell_back", res.FellBackToKeyword),
		zap.Int("results", len(res.Items)), zap.Int64("duration_ms", elapsed.Milliseconds()))
	s.analytics.Track(ctx, userID, "search", map[string]any{
		"mode": res.ModeUsed, "result_count": len(res.Items), "latency_ms": elapsed.Milliseconds(),
	})

	return res, nil
}

func (s *Searcher) Related(ctx context.Context, userID uuid.UUID, itemID string, n int) ([]items.Card, error) {
	cards := []items.Card{}
	if n <= 0 {
		return cards, nil
	}

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		target, found, err := repo.RelatedTarget(ctx, tx, userID, itemID)
		if err != nil || !found {
			return err
		}

		sql, args, err := itemsSchema.Build(hybridsearch.Query{
			Mode: hybridsearch.ModeEmbedding, Vector: target.Vector, Owner: userID, Limit: n,
			Where: []hybridsearch.Cond{
				{SQL: "d.saved_at < ?", Args: []any{target.SavedAt}},
				{SQL: "d.id <> ?", Args: []any{itemID}},
			},
		})
		if err != nil {
			return err //nolint:wrapcheck // see Search
		}

		hits, err := repo.Rank(ctx, tx, sql, args)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		cards, err = itemsrepo.Cards(ctx, tx, lo.Map(hits, func(h domain.Hit, _ int) string { return h.ID }))

		return err //nolint:wrapcheck // see above
	})

	return cards, err
}

func (s *Searcher) mode(ctx context.Context, userID uuid.UUID, requested string) string {
	if lo.Contains(modes, requested) {
		return requested
	}

	flagged := s.analytics.FlagString(ctx, "search_default_mode", userID, s.cfg.Search.DefaultMode)

	return lo.Ternary(lo.Contains(modes, flagged), flagged, s.cfg.Search.DefaultMode)
}

func resolve(mode string) string {
	return lo.Ternary(mode == modeRerank, string(hybridsearch.ModeHybrid), mode)
}

func (s *Searcher) embed(ctx context.Context, text string) ([]float32, error) { //nolint:forbidigo // embedding components are not money or exact values
	vecs, err := s.ai.Embed(ctx, []string{text}, "query")
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller only classifies it
	}

	if len(vecs) != 1 || len(vecs[0]) == 0 {
		return nil, errEmptyEmbedding
	}

	return vecs[0], nil
}

var errEmptyEmbedding = errors.New("embedding response had no vector")

func errorClass(err error) string {
	var unavailable *ports.AIUnavailableError

	switch {
	case errors.Is(err, ports.ErrAIDisabled):
		return "ai_disabled"
	case errors.As(err, &unavailable):
		return "ai_unavailable"
	case errors.Is(err, ports.ErrAIPermanent):
		return "ai_permanent"
	case errors.Is(err, errEmptyEmbedding):
		return "empty_embedding"
	default:
		return "embed_error"
	}
}

func (s *Searcher) run(ctx context.Context, userID uuid.UUID, sql string, args []any) ([]items.Card, []float64, error) { //nolint:forbidigo // relevance ranks, not exact values
	var (
		cards  []items.Card
		scores []float64 //nolint:forbidigo // see above
	)

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		hits, err := repo.Rank(ctx, tx, sql, args)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		cards, err = itemsrepo.Cards(ctx, tx, lo.Map(hits, func(h domain.Hit, _ int) string { return h.ID }))
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		byID := lo.SliceToMap(hits, func(h domain.Hit) (string, float64) { return h.ID, h.Score }) //nolint:forbidigo // see above
		scores = lo.Map(cards, func(c items.Card, _ int) float64 { return byID[c.ID] })            //nolint:forbidigo // see above

		return nil
	})

	return lo.Ternary(cards == nil, []items.Card{}, cards), lo.Ternary(scores == nil, []float64{}, scores), err //nolint:forbidigo // see above
}

func conds(p ports.SearchParams) []hybridsearch.Cond {
	out := []hybridsearch.Cond{}

	if len(p.Platforms) > 0 {
		out = append(out, hybridsearch.Cond{SQL: "d.platform = any(?)", Args: []any{p.Platforms}})
	}

	if p.Author != "" {
		out = append(out, hybridsearch.Cond{
			SQL:  "(lower(d.author_name) = lower(?) or lower(d.author_handle) = lower(ltrim(?, '@')))",
			Args: []any{p.Author, p.Author},
		})
	}

	if p.Tag != "" {
		out = append(out, hybridsearch.Cond{SQL: "? = any(d.tags)", Args: []any{p.Tag}})
	}

	if p.CollectionID != nil && *p.CollectionID != "" {
		out = append(out, hybridsearch.Cond{
			SQL:  "exists (select 1 from app.collection_items ci where ci.item_id = d.id and ci.collection_id = ? and ci.record_status = 'active')",
			Args: []any{*p.CollectionID},
		})
	}

	if p.From != nil {
		out = append(out, hybridsearch.Cond{SQL: "d.saved_at >= ?", Args: []any{*p.From}})
	}

	if p.To != nil {
		out = append(out, hybridsearch.Cond{SQL: "d.saved_at < ?", Args: []any{*p.To}})
	}

	return out
}
