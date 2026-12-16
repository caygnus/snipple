package search

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	domain "github.com/omkar273/snipple/server/internal/domain/search"
	"github.com/omkar273/snipple/server/internal/repository/postgres/search/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
)

func Rank(ctx context.Context, tx pgx.Tx, sql string, args []any) ([]domain.Hit, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hits := []domain.Hit{}

	for rows.Next() {
		var h domain.Hit
		if err := rows.Scan(&h.ID, &h.Score); err != nil {
			return nil, err
		}

		hits = append(hits, h)
	}

	return hits, rows.Err()
}

func RelatedTarget(ctx context.Context, tx pgx.Tx, itemID string) (*domain.Target, bool, error) {
	userID := types.UserID(ctx)

	row, err := dbgen.New(tx).RelatedTarget(ctx, dbgen.RelatedTargetParams{ItemID: itemID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return &domain.Target{Vector: row.Embedding.Slice(), SavedAt: row.SavedAt.Time}, true, nil
}
