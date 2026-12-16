package items

import (
	"context"

	"github.com/jackc/pgx/v5"

	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/listquery"
	"github.com/omkar273/snipple/server/internal/types"
)

var table = listquery.Table{Name: "app.items", SortBy: "saved_at"}

func Conds(f domain.Filter) listquery.Conds {
	var out listquery.Conds

	out.Add(len(f.Platforms) > 0, "d.platform = any(?)", f.Platforms)
	out.Add(f.Author != "", "lower(d.author_name) = lower(?) or lower(d.author_handle) = lower(ltrim(?, '@'))", f.Author, f.Author)
	out.Add(f.Tag != "", "? = any(d.tags)", f.Tag)
	out.Add(f.CollectionID != "", "exists (select 1 from app.collection_items ci where ci.item_id = d.id and ci.collection_id = ? and ci.record_status = 'active')", f.CollectionID)
	out.Add(f.From != nil, "d.saved_at >= ?", f.From)
	out.Add(f.To != nil, "d.saved_at < ?", f.To)

	return out
}

func ListItemIDs(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (*types.Page[string], error) {
	conds := Conds(f.Filter)
	conds.Add(len(f.Statuses) > 0, "d.status = any(?)", f.Statuses)
	conds.Add(f.Opened != nil, "(d.opened_at is not null) = ?", f.Opened)

	return listquery.IDs(ctx, tx, table, f.BaseFilter, conds)
}
