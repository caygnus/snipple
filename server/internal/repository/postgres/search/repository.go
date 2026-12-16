package search

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	domain "github.com/omkar273/snipple/server/internal/domain/search"
	itemspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/search/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/hybridsearch"
)

var schema = hybridsearch.Schema{
	Docs: "app.items", ID: "id", Owner: "user_id", TSV: "search_tsv", Sort: "saved_at",
	Vecs: "app.item_embeddings", VecDoc: "item_id", VecOwner: "user_id", Vec: "embedding",
	TSConfig: "simple", DocScope: "d.record_status = 'active'",
}

type hit struct {
	ID    string
	Score float64
}

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Search(ctx context.Context, q domain.Query) (*domain.Result, error) {
	var out *domain.Result

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) (err error) {
		out, err = rank(ctx, tx, hybridsearch.Query{
			Mode: q.Mode, Text: q.Text, Vector: q.Vector, Where: itemspostgres.Conds(q.Filter), Limit: q.Limit,
		})

		return err
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (r *Repository) Related(ctx context.Context, itemID string, limit int) ([]items.Card, error) {
	out := []items.Card{}

	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		target, err := dbgen.New(tx).RelatedTarget(ctx, itemID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		if err != nil {
			return err
		}

		found, err := rank(ctx, tx, hybridsearch.Query{
			Mode: hybridsearch.ModeEmbedding, Vector: target.Embedding.Slice(), Limit: limit,
			Where: []hybridsearch.Cond{
				{SQL: "d.saved_at < ?", Args: []any{target.SavedAt}},
				{SQL: "d.id <> ?", Args: []any{itemID}},
			},
		})
		if err != nil {
			return err
		}

		out = found.Items

		return nil
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func rank(ctx context.Context, tx pgx.Tx, q hybridsearch.Query) (*domain.Result, error) {
	q.Owner = types.UserID(ctx)

	sql, args, err := schema.Build(q)
	if err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}

	hits, err := pgx.CollectRows(rows, pgx.RowToStructByPos[hit])
	if err != nil {
		return nil, err
	}

	cards, err := itemspostgres.Cards(ctx, tx, lo.Map(hits, func(h hit, _ int) string { return h.ID }))
	if err != nil {
		return nil, err
	}

	scores := lo.SliceToMap(hits, func(h hit) (string, float64) { return h.ID, h.Score })

	return &domain.Result{Items: cards, Scores: lo.Map(cards, func(c items.Card, _ int) float64 { return scores[c.ID] })}, nil
}
