package search

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	domain "github.com/omkar273/snipple/server/internal/domain/search"
	"github.com/omkar273/snipple/server/internal/repository/postgres/search/dbgen"
)

func Rank(ctx context.Context, tx pgx.Tx, sql string, args []any) ([]domain.Hit, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}
	defer rows.Close()

	hits := []domain.Hit{}

	for rows.Next() {
		var h domain.Hit
		if err := rows.Scan(&h.ID, &h.Score); err != nil {
			return nil, err //nolint:wrapcheck // see above
		}

		hits = append(hits, h)
	}

	return hits, rows.Err() //nolint:wrapcheck // see above
}

func RelatedTarget(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string) (domain.Target, bool, error) {
	row, err := dbgen.New(tx).RelatedTarget(ctx, dbgen.RelatedTargetParams{ItemID: itemID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Target{}, false, nil
	}

	if err != nil {
		return domain.Target{}, false, err //nolint:wrapcheck // see Rank
	}

	return domain.Target{Vector: row.Embedding.Slice(), SavedAt: row.SavedAt.Time}, true, nil
}
