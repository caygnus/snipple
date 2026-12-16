package db

import (
	"context"
	"database/sql"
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

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}

	return pool, nil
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

var (
	ErrNoUser    = errors.New("db: no user in the context")
	ErrOtherUser = errors.New("db: the open transaction belongs to another user")
	ErrInUserTx  = errors.New("db: system work inside a user's transaction")
)

type openTxKey struct{}

type openTx struct {
	tx     pgx.Tx
	userID uuid.UUID
}

func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context) error) error {
	return WithUser(ctx, pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, openTxKey{}, openTx{tx: tx, userID: types.UserID(ctx)}))
	})
}

func WithUser(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	userID := types.UserID(ctx)
	if userID == uuid.Nil {
		return ErrNoUser
	}

	if open, ok := ctx.Value(openTxKey{}).(openTx); ok {
		if open.userID != userID {
			return ErrOtherUser
		}

		return fn(open.tx)
	}

	return inTx(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID.String()); err != nil {
			return fmt.Errorf("set app.user_id: %w", err)
		}

		return fn(tx)
	})
}

func WithSystem(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	if _, ok := ctx.Value(openTxKey{}).(openTx); ok {
		return ErrInUserTx
	}

	return inTx(ctx, pool, fn)
}

func inTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) (err error) {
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

//go:embed migrations/*.sql
var migrations embed.FS

var PhaseATables = []string{
	"users", "imports", "items", "item_embeddings", "collections", "collection_items", "usage", "usage_daily",
	"ai_spend", "reminders", "digest_events", "devices", "telegram_link_codes", "payment_events", "goose_db_version",
}

var errNoPassword = errors.New("app_rw password is empty")

func Migrate(ctx context.Context, ownerURL, appRWPassword string, logger *zap.Logger) error {
	if appRWPassword == "" {
		return errNoPassword
	}

	cfg, err := pgx.ParseConfig(ownerURL)
	if err != nil {
		return fmt.Errorf("parse owner url: %w", err)
	}

	sqlDB := stdlib.OpenDB(*cfg)
	defer func() { _ = sqlDB.Close() }()

	if _, err := sqlDB.ExecContext(ctx, "create schema if not exists app"); err != nil {
		return fmt.Errorf("create schema app: %w", err)
	}

	version, err := gooseUp(ctx, sqlDB)
	if err != nil {
		return err
	}

	if err := riverUp(ctx, ownerURL); err != nil {
		return err
	}

	var stmt string
	if err := sqlDB.QueryRowContext(ctx, "select format('alter role app_rw password %L', $1::text)", appRWPassword).Scan(&stmt); err != nil {
		return fmt.Errorf("build alter role: %w", err)
	}

	if _, err := sqlDB.ExecContext(ctx, stmt); err != nil {
		return fmt.Errorf("set app_rw password: %w", err)
	}

	logger.Info("migrate_done", zap.Int64("goose_version", version))

	return nil
}

func gooseUp(ctx context.Context, sqlDB *sql.DB) (int64, error) {
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return 0, fmt.Errorf("embedded migrations: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, sub,
		goose.WithTableName("app.goose_db_version"), goose.WithAllowOutofOrder(true))
	if err != nil {
		return 0, fmt.Errorf("goose provider: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return 0, fmt.Errorf("goose up: %w", err)
	}

	version, err := provider.GetDBVersion(ctx)
	if err != nil {
		return 0, fmt.Errorf("goose version: %w", err)
	}

	return version, nil
}

func riverUp(ctx context.Context, ownerURL string) error {
	pool, err := pgxpool.New(ctx, ownerURL)
	if err != nil {
		return fmt.Errorf("river pool: %w", err)
	}
	defer pool.Close()

	migrator, err := rivermigrate.New(riverpgxv5.New(pool), &rivermigrate.Config{Schema: "river"})
	if err != nil {
		return fmt.Errorf("river migrator: %w", err)
	}

	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("river migrate: %w", err)
	}

	return nil
}
