package listquery

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/hybridsearch"
)

type Table struct {
	Name      string
	Record    string
	NotFound  ierr.Code
	SortBy    []types.SortField
	NoArchive bool
}

type Conds []hybridsearch.Cond

func (c *Conds) Add(apply bool, sql string, args ...any) {
	if apply {
		*c = append(*c, hybridsearch.Cond{SQL: sql, Args: args})
	}
}

func (t Table) sortBy(f types.BaseFilter) (string, error) {
	field := lo.CoalesceOrEmpty(f.SortBy, t.SortBy[0])
	if !slices.Contains(t.SortBy, field) {
		return "", ierr.New(ierr.CodeBadRequest, "this list cannot be sorted by "+string(field))
	}

	return "d." + string(field), nil
}

func (t Table) Missing(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ierr.New(lo.CoalesceOrEmpty(t.NotFound, ierr.CodeNotFound), t.Record+" not found")
	}

	return err
}

func IDs(ctx context.Context, tx pgx.Tx, t Table, f types.BaseFilter, own Conds) (*types.Page[string], error) {
	conds, err := owned(ctx, t, f, own)
	if err != nil {
		return nil, err
	}

	if err := conds.addPage(t, f); err != nil {
		return nil, err
	}

	sortBy, err := t.sortBy(f)
	if err != nil {
		return nil, err
	}

	where, args, err := hybridsearch.Where(conds)
	if err != nil {
		return nil, err
	}

	direction := lo.Ternary(f.SortOrder == types.SortOldest, "asc", "desc")
	sql := "select " + sortBy + ", d.id::text from " + t.Name + " d where " + where +
		" order by " + sortBy + " " + direction + ", d.id " + direction + " offset " + strconv.Itoa(f.Offset)

	limit := lo.Clamp(lo.Ternary(f.Limit > 0, f.Limit, types.DefaultPageSize), 1, types.MaxPageSize)
	whole := f.Limit == types.NoLimit || f.IDs != nil

	if !whole {
		sql += " limit " + strconv.Itoa(limit+1)
	}

	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}

	keys, err := pgx.CollectRows(rows, pgx.RowToStructByPos[types.Cursor])
	if err != nil {
		return nil, err
	}

	page := &types.Page[string]{HasMore: !whole && len(keys) > limit}
	if page.HasMore {
		keys = keys[:limit]
		page.NextCursor = keys[limit-1].String()
	}

	page.Items = lo.Map(keys, func(k types.Cursor, _ int) string { return k.ID })

	if f.IDs != nil {
		found := lo.Keyify(page.Items)
		page.Items = lo.Filter(f.IDs, func(id string, _ int) bool { return lo.HasKey(found, id) })
	}

	return page, nil
}

func Count(ctx context.Context, tx pgx.Tx, t Table, f types.BaseFilter, own Conds) (int, error) {
	conds, err := owned(ctx, t, f, own)
	if err != nil {
		return 0, err
	}

	where, args, err := hybridsearch.Where(conds)
	if err != nil {
		return 0, err
	}

	var n int

	err = tx.QueryRow(ctx, "select count(*) from "+t.Name+" d where "+where, args...).Scan(&n)

	return n, err
}

var errNoUser = errors.New("listquery: no user in the context, call types.WithUserID first")

func owned(ctx context.Context, t Table, f types.BaseFilter, own Conds) (Conds, error) {
	userID := types.UserID(ctx)
	if userID == uuid.Nil {
		return nil, errNoUser
	}

	conds, err := Matching(t, f, own)

	return append(Conds{{SQL: "d.user_id = ?", Args: []any{userID}}}, conds...), err
}

func Matching(t Table, f types.BaseFilter, own Conds) (Conds, error) {
	sortBy, err := t.sortBy(f)
	if err != nil {
		return nil, err
	}

	var conds Conds

	conds.Add(len(f.RecordStatuses) == 0 && !t.NoArchive, "d.record_status = 'active'")
	conds.Add(len(f.RecordStatuses) > 0, "d.record_status = any(?)", f.RecordStatuses)
	conds.Add(f.IDs != nil, "d.id::text = any(?)", f.IDs)
	conds.Add(len(f.Statuses) > 0, "d.status = any(?)", f.Statuses)
	conds.Add(f.From != nil, sortBy+" >= ?", f.From)
	conds.Add(f.To != nil, sortBy+" < ?", f.To)

	return append(conds, own...), nil
}

func (c *Conds) addPage(t Table, f types.BaseFilter) error {
	if f.Offset < 0 || (f.Offset > 0 && f.Cursor != "") {
		return ierr.New(ierr.CodeBadRequest, "use either a cursor or an offset of 0 or more")
	}

	if f.Cursor == "" {
		return nil
	}

	after, err := types.ParseCursor(f.Cursor)
	if err != nil {
		return err
	}

	sortBy, err := t.sortBy(f)
	if err != nil {
		return err
	}

	c.Add(true, "("+sortBy+", d.id) "+lo.Ternary(f.SortOrder == types.SortOldest, ">", "<")+" (?, ?)", after.At, after.ID)

	return nil
}
