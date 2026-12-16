package ai

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/repository/postgres/ai/dbgen"
)

type Spend struct{ pool *pgxpool.Pool }

func NewSpend(pool *pgxpool.Pool) *Spend { return &Spend{pool: pool} }

func (r *Spend) SpentOn(ctx context.Context, day time.Time) (int64, error) {
	micros, err := db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) (int64, error) {
		return dbgen.New(tx).SpentOn(ctx, pgtype.Date{Time: day, Valid: true})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}

	if err != nil {
		return 0, fmt.Errorf("read ai spend: %w", err)
	}

	return micros, nil
}

func (r *Spend) Add(ctx context.Context, day time.Time, usdMicros int64) error {
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AddSpend(ctx, dbgen.AddSpendParams{Day: pgtype.Date{Time: day, Valid: true}, Micros: usdMicros})
	})
	if err != nil {
		return fmt.Errorf("add ai spend: %w", err)
	}

	return nil
}
