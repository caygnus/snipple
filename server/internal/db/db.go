package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

// Open returns a pool whose connections know the pgvector types.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	// The vector extension lives in schema extensions; RegisterTypes must find its type.
	cfg.ConnConfig.RuntimeParams["search_path"] = "public, extensions"
	cfg.AfterConnect = pgxvec.RegisterTypes

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}

	return pool, nil
}

// WithUser runs fn in a transaction scoped to userID: row-level security sees that user
// and no other. It rolls back on an error or a panic, and panics again.
func WithUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, fn func(tx pgx.Tx) error) error {
	return inTx(ctx, pool, func(tx pgx.Tx) error {
		// is_local = true: the setting dies with the transaction.
		if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID.String()); err != nil {
			return fmt.Errorf("set app.user_id: %w", err)
		}

		return fn(tx)
	})
}

// WithSystem runs fn in a transaction with no user. Only global tables (ai_spend,
// payment_events), River inserts outside a user and SECURITY DEFINER functions belong here.
func WithSystem(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	return inTx(ctx, pool, fn)
}

func inTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) (err error) { //nolint:nonamedreturns // the deferred rollback reads err
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)

			panic(p) //nolint:forbidigo // re-panic after the rollback, as WithUser promises
		}
	}()

	if err = fn(tx); err != nil {
		_ = tx.Rollback(ctx)

		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}
