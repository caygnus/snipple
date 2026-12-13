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
	aigw "github.com/omkar273/snipple/server/pkg/ai"
)

type spendStore struct{ pool *pgxpool.Pool }

func newSpendStore(pool *pgxpool.Pool) aigw.SpendStore { //nolint:ireturn // pkg/ai takes the store as an interface
	return &spendStore{pool: pool}
}

func (s *spendStore) SpentOn(ctx context.Context, day time.Time) (int64, error) {
	var micros int64

	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		var err error

		micros, err = dbgen.New(tx).SpentOn(ctx, pgtype.Date{Time: day, Valid: true})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return 0, fmt.Errorf("read ai spend: %w", err)
	}

	return micros, nil
}

func (s *spendStore) Add(ctx context.Context, day time.Time, usdMicros int64) error {
	err := db.WithSystem(ctx, s.pool, func(tx pgx.Tx) error {
		return dbgen.New(tx).AddSpend(ctx, dbgen.AddSpendParams{Day: pgtype.Date{Time: day, Valid: true}, Micros: usdMicros}) //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return fmt.Errorf("add ai spend: %w", err)
	}

	return nil
}
