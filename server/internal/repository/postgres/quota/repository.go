package quota

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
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

func (r *Repository) Reserve(ctx context.Context, u domain.Use, limit int64) (bool, error) {
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := dbgen.New(tx).ReserveUsage(ctx, dbgen.ReserveUsageParams{Month: month(u.At), Kind: string(u.Kind), N: u.N, Lim: limit})

		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	return err == nil, err
}

func (r *Repository) Record(ctx context.Context, u domain.Use) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := dbgen.New(tx).RecordUsage(ctx, dbgen.RecordUsageParams{Month: month(u.At), Kind: string(u.Kind), N: u.N}); err != nil {
			return fmt.Errorf("record usage: %w", err)
		}

		return nil
	})
}

func (r *Repository) OverQuotaAllUsers(ctx context.Context) ([]uuid.UUID, error) {
	return db.WithTxReturning(ctx, r.pool, func(tx pgx.Tx) ([]uuid.UUID, error) { return dbgen.New(tx).UsersOverQuota(ctx) })
}
