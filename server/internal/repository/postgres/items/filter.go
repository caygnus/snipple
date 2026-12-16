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

func listConds(f domain.ListFilter) listquery.Conds {
	conds := Conds(f.Filter)
	conds.Add(len(f.Statuses) > 0, "d.status = any(?)", f.Statuses)
	conds.Add(f.OpenState == domain.Opened, "d.opened_at is not null")
	conds.Add(f.OpenState == domain.Unopened, "d.opened_at is null")

	return conds
}

func IDs(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (*types.Page[string], error) {
	return listquery.IDs(ctx, tx, table, f.BaseFilter, listConds(f))
}

func List(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (*types.Page[domain.Card], error) {
	ids, err := IDs(ctx, tx, f)
	if err != nil {
		return nil, err
	}

	cards, err := Cards(ctx, tx, ids.Items)
	if err != nil {
		return nil, err
	}

	return types.PageWith(ids, cards), nil
}

func Count(ctx context.Context, tx pgx.Tx, f domain.ListFilter) (int, error) {
	return listquery.Count(ctx, tx, table, f.BaseFilter, listConds(f))
}
