package listquery

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/types"
)

type Filter interface{ Base() types.BaseFilter }

type Reader[T any, F Filter] struct {
	Pool  *pgxpool.Pool
	Table Table
	Conds func(f F) Conds
	Load  func(ctx context.Context, tx pgx.Tx, ids []string, expand []types.Expand) ([]T, error)
	ID    func(record T) string
}

func (r Reader[T, F]) conds(f F) Conds {
	if r.Conds == nil {
		return nil
	}

	return r.Conds(f)
}

func (r Reader[T, F]) page(ctx context.Context, f types.BaseFilter, own Conds) (*types.Page[T], error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (*types.Page[T], error) {
		ids, err := IDs(ctx, tx, r.Table, f, own)
		if err != nil {
			return nil, err
		}

		records, err := r.Load(ctx, tx, ids.Items, f.Expand)
		if err != nil {
			return nil, err
		}

		byID := lo.KeyBy(records, r.ID)

		return types.PageWith(ids, lo.FilterMap(ids.Items, func(id string, _ int) (T, bool) {
			record, ok := byID[id]

			return record, ok
		})), nil
	})
}

func (r Reader[T, F]) List(ctx context.Context, f F) (*types.Page[T], error) {
	return r.page(ctx, f.Base(), r.conds(f))
}

func (r Reader[T, F]) Count(ctx context.Context, f F) (int, error) {
	return db.WithTxReturning(ctx, r.Pool, func(tx pgx.Tx) (int, error) { return Count(ctx, tx, r.Table, f.Base(), r.conds(f)) })
}

func (r Reader[T, F]) Get(ctx context.Context, id string, expand ...types.Expand) (*T, error) {
	var none F

	page, err := r.page(ctx, types.BaseFilter{IDs: []string{id}, Expand: expand}, r.conds(none))
	if err != nil {
		return nil, err
	}

	if len(page.Items) == 0 {
		return nil, r.Table.Missing(pgx.ErrNoRows)
	}

	return &page.Items[0], nil
}

func Text[S ~string](s *S) pgtype.Text {
	return pgtype.Text{String: string(lo.FromPtr(s)), Valid: s != nil}
}

func Time(t *time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: lo.FromPtr(t), Valid: t != nil}
}
