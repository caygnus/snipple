package items

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/items"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
)

func Cards(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.Card, error) {
	found, err := repo.CardsByIDs(ctx, tx, ids)
	if err != nil {
		return nil, err //nolint:wrapcheck // repository errors are already classified
	}

	byID := lo.KeyBy(found, func(c domain.Card) string { return c.ID })

	return lo.FilterMap(ids, func(id string, _ int) (domain.Card, bool) {
		c, ok := byID[id]

		return c, ok
	}), nil
}
