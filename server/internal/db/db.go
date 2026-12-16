package db

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/types"
)

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	cfg.ConnConfig.RuntimeParams["search_path"] = "public, extensions"
	cfg.AfterConnect = pgxvec.RegisterTypes

	return pgxpool.NewWithConfig(ctx, cfg)
}

var ErrRoleSkipsRLS = errors.New("db: the role in SNIPPLE_DATABASE_URL skips row-level security, connect as app_rw")

const roleSkipsRLS = `select r.rolsuper or r.rolbypassrls or exists (
  select 1 from pg_class c join pg_namespace n on n.oid = c.relnamespace
  where n.nspname = 'app' and c.relkind = 'r' and pg_has_role(r.oid, c.relowner, 'usage'))
from pg_roles r where r.rolname = current_user`

func CheckRole(ctx context.Context, pool *pgxpool.Pool) error {
	var skips bool
	if err := pool.QueryRow(ctx, roleSkipsRLS).Scan(&skips); err != nil {
		return fmt.Errorf("check database role: %w", err)
	}

	if skips {
		return ErrRoleSkipsRLS
	}

	return nil
}

var ErrOtherUser = errors.New("db: the open transaction belongs to another user")

type openTxKey struct{}

type openTx struct {
	tx     pgx.Tx
	userID uuid.UUID
}

func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	userID := types.UserID(ctx)

	if open, ok := ctx.Value(openTxKey{}).(openTx); ok {
		if open.userID != userID {
			return ErrOtherUser
		}

		return fn(open.tx)
	}

	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if userID != uuid.Nil {
			if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID.String()); err != nil {
				return fmt.Errorf("set app.user_id: %w", err)
			}
		}

		return fn(tx)
	})
}

func WithGroupTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context) error) error {
	return WithTx(ctx, pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, openTxKey{}, openTx{tx: tx, userID: types.UserID(ctx)}))
	})
}

type Transactor struct{ pool *pgxpool.Pool }

func NewTransactor(pool *pgxpool.Pool) *Transactor { return &Transactor{pool: pool} }

func (t *Transactor) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return WithGroupTx(ctx, t.pool, fn)
}

//go:embed migrations/*.sql
var migrations embed.FS

func Migrate(ctx context.Context, ownerURL, appRWPassword string, logger *zap.Logger) error {
	pool, err := pgxpool.New(ctx, ownerURL)
	if err != nil {
		return fmt.Errorf("open owner pool: %w", err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, "create schema if not exists app"); err != nil {
		return fmt.Errorf("create schema app: %w", err)
	}

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("embedded migrations: %w", err)
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()

	gooseMigrator, err := goose.NewProvider(goose.DialectPostgres, sqlDB, files,
		goose.WithTableName("app.goose_db_version"), goose.WithAllowOutofOrder(true))
	if err != nil {
		return fmt.Errorf("goose provider: %w", err)
	}

	applied, err := gooseMigrator.Up(ctx)
	if err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	riverMigrator, err := rivermigrate.New(riverpgxv5.New(pool), &rivermigrate.Config{Schema: "river"})
	if err != nil {
		return fmt.Errorf("river migrator: %w", err)
	}

	if _, err := riverMigrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("river migrate: %w", err)
	}

	var setPassword string
	if err := pool.QueryRow(ctx, "select format('alter role app_rw password %L', $1::text)", appRWPassword).Scan(&setPassword); err != nil {
		return fmt.Errorf("build alter role: %w", err)
	}

	if _, err := pool.Exec(ctx, setPassword); err != nil {
		return fmt.Errorf("set app_rw password: %w", err)
	}

	logger.Info("migrate_done", zap.Int("applied", len(applied)))

	return nil
}
