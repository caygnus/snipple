package items

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"

	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/pkg/hybridsearch"
)

type conds []hybridsearch.Cond

func (c *conds) add(apply bool, sql string, args ...any) {
	if apply {
		*c = append(*c, hybridsearch.Cond{SQL: sql, Args: args})
	}
}

func Conds(f domain.Filter) []hybridsearch.Cond {
	var out conds

	out.add(len(f.Platforms) > 0, "d.platform = any(?)", f.Platforms)
	out.add(f.Author != "", "lower(d.author_name) = lower(?) or lower(d.author_handle) = lower(ltrim(?, '@'))", f.Author, f.Author)
	out.add(f.Tag != "", "? = any(d.tags)", f.Tag)
	out.add(f.CollectionID != "", "exists (select 1 from app.collection_items ci where ci.item_id = d.id and ci.collection_id = ? and ci.record_status = 'active')", f.CollectionID)
	out.add(f.From != nil, "d.saved_at >= ?", f.From)
	out.add(f.To != nil, "d.saved_at < ?", f.To)

	return out
}

func ListItemIDs(ctx context.Context, tx pgx.Tx, f domain.ListFilter) ([]domain.Cursor, error) {
	after, order := "(d.saved_at, d.id) < (?, ?)", "d.saved_at desc, d.id desc"
	if f.Oldest {
		after, order = "(d.saved_at, d.id) > (?, ?)", "d.saved_at, d.id"
	}

	where := conds(Conds(f.Filter))
	where.add(true, "d.record_status = 'active'")
	where.add(len(f.Statuses) > 0, "d.status = any(?)", f.Statuses)
	where.add(f.Opened != nil, "(d.opened_at is not null) = ?", f.Opened)

	if f.After != nil {
		where.add(true, after, f.After.SavedAt, f.After.ID)
	}

	sql, args, err := hybridsearch.Where(where)
	if err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, "select d.saved_at, d.id from app.items d where "+sql+" order by "+order+" limit "+strconv.Itoa(f.Limit), args...)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Cursor])
}
