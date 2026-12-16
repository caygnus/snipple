package collections

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/collections/dbgen"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
)

var table = listquery.Table{
	Name: "app.collections", Record: "collection", NotFound: ierr.CodeCollectionNotFound, SortBy: []types.SortField{types.SortCreatedAt},
}

func conds(f domain.ListFilter) listquery.Conds {
	var out listquery.Conds

	out.Add(len(f.Names) > 0, "lower(d.name) in (select lower(n) from unnest(?::text[]) as n)", f.Names)
	out.Add(len(f.Origins) > 0, "d.origin = any(?)", f.Origins)

	return out
}

func load(ctx context.Context, tx pgx.Tx, ids []string, expand []types.Expand) ([]domain.Collection, error) {
	rows, err := dbgen.New(tx).CollectionsByIDs(ctx, dbgen.CollectionsByIDsParams{Ids: ids, WithItems: slices.Contains(expand, types.ExpandItems)})

	return lo.Map(rows, func(c dbgen.CollectionsByIDsRow, _ int) domain.Collection { return *collection(c) }), err
}
