package listquery

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/hybridsearch"
)

type Table struct {
	Name   string
	SortBy string
}

type Conds []hybridsearch.Cond

func (c *Conds) Add(apply bool, sql string, args ...any) {
	if apply {
		*c = append(*c, hybridsearch.Cond{SQL: sql, Args: args})
	}
}

func IDs(ctx context.Context, tx pgx.Tx, t Table, f types.BaseFilter, own Conds) (*types.Page[string], error) {
	limit := lo.Clamp(lo.Ternary(f.Limit > 0, f.Limit, types.DefaultPageSize), 1, types.MaxPageSize)

	conds, err := paged(t, f, own)
	if err != nil {
		return nil, err
	}

	where, args, err := hybridsearch.Where(conds)
	if err != nil {
		return nil, err
	}

	direction := lo.Ternary(f.Oldest, "asc", "desc")

	rows, err := tx.Query(ctx, "select d."+t.SortBy+", d.id from "+t.Name+" d where "+where+
		" order by d."+t.SortBy+" "+direction+", d.id "+direction+
		" limit "+strconv.Itoa(limit+1)+" offset "+strconv.Itoa(f.Offset), args...)
	if err != nil {
		return nil, err
	}

	keys, err := pgx.CollectRows(rows, pgx.RowToStructByPos[types.Cursor])
	if err != nil {
		return nil, err
	}

	page := &types.Page[string]{HasMore: len(keys) > limit}
	if page.HasMore {
		keys = keys[:limit]
		page.NextCursor = keys[limit-1].String()
	}

	page.Items = lo.Map(keys, func(k types.Cursor, _ int) string { return k.ID })

	return page, nil
}

func paged(t Table, f types.BaseFilter, own Conds) (Conds, error) {
	if f.Offset < 0 || (f.Offset > 0 && f.Cursor != "") {
		return nil, ierr.New(ierr.CodeBadRequest, "use either a cursor or an offset of 0 or more")
	}

	conds := Conds{{SQL: "d.record_status = 'active'"}}
	conds = append(conds, own...)

	if f.Cursor == "" {
		return conds, nil
	}

	after, err := types.ParseCursor(f.Cursor)
	if err != nil {
		return nil, err
	}

	conds.Add(true, "(d."+t.SortBy+", d.id) "+lo.Ternary(f.Oldest, ">", "<")+" (?, ?)", after.At, after.ID)

	return conds, nil
}
