package collections

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	"github.com/omkar273/snipple/server/internal/repository/postgres/collections/dbgen"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
)

var table = listquery.Table{Name: "app.collections", Record: "folder", SortBy: []types.SortField{types.SortCreatedAt}}

func conds(f domain.ListFilter) listquery.Conds {
	var out listquery.Conds

	out.Add(len(f.Names) > 0, "lower(d.name) in (select lower(n) from unnest(?::text[]) as n)", f.Names)
	out.Add(len(f.Origins) > 0, "d.origin = any(?)", f.Origins)

	return out
}

func IDs(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (*types.Page[string], error) {
	return listquery.IDs(ctx, tx, table, f.BaseFilter, conds(f))
}

func List(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (*types.Page[domain.Collection], error) {
	ids, err := IDs(ctx, tx, f)
	if err != nil {
		return nil, err
	}

	rows, err := dbgen.New(tx).CollectionsByIDs(ctx, dbgen.CollectionsByIDsParams{Ids: ids.Items, WithItems: slices.Contains(f.Expand, types.ExpandItems)})
	if err != nil {
		return nil, err
	}

	byID := lo.KeyBy(rows, func(c dbgen.CollectionsByIDsRow) string { return c.ID })

	return types.PageWith(ids, lo.FilterMap(ids.Items, func(id string, _ int) (domain.Collection, bool) {
		row, ok := byID[id]

		return *collection(row), ok
	})), nil
}

func Count(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (int, error) {
	return listquery.Count(ctx, tx, table, f.BaseFilter, conds(f))
}

func Require(ctx context.Context, tx pgx.Tx, id string) error {
	n, err := Count(ctx, tx, domain.ListFilter{IDs: []string{id}})
	if err == nil && n == 0 {
		err = errNotFound()
	}

	return err
}
