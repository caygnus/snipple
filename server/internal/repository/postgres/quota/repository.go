package quota

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/quota"
	"github.com/omkar273/snipple/server/internal/repository/postgres/quota/dbgen"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func month(t time.Time) pgtype.Date {
	t = t.UTC()

	return pgtype.Date{Time: time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), Valid: true}
}

func day(t time.Time) pgtype.Date { return pgtype.Date{Time: t.UTC(), Valid: true} }

func (r *Repository) Reserve(ctx context.Context, u domain.Use, l domain.Limits) (bool, error) {
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		return pgx.BeginFunc(ctx, tx, func(savepoint pgx.Tx) error {
			q := dbgen.New(savepoint)

			_, err := q.ReserveMonthly(ctx, dbgen.ReserveMonthlyParams{Month: month(u.At), Kind: string(u.Kind), N: u.N, Lim: l.Month})
			if err != nil || l.Day < 0 {
				return err
			}

			_, err = q.ReserveDaily(ctx, dbgen.ReserveDailyParams{Day: day(u.At), Kind: string(u.Kind), N: u.N, Lim: l.Day})

			return err
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return err == nil, err
}

func (r *Repository) Record(ctx context.Context, u domain.Use) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		if err := q.RecordMonthly(ctx, dbgen.RecordMonthlyParams{Month: month(u.At), Kind: string(u.Kind), N: u.N}); err != nil {
			return fmt.Errorf("record monthly: %w", err)
		}

		if err := q.RecordDaily(ctx, dbgen.RecordDailyParams{Day: day(u.At), Kind: string(u.Kind), N: u.N}); err != nil {
			return fmt.Errorf("record daily: %w", err)
		}

		return nil
	})
}
