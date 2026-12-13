// Package db owns the database schema: migrations and, later, the per-user transaction helper.
package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"go.uber.org/zap"
)

//go:embed migrations/*.sql
var migrations embed.FS

// PhaseATables are the app tables Phase A creates, plus goose's; lanes add more in their own blocks.
//
//nolint:gochecknoglobals // a read-only list tests and A-09 compare against
var PhaseATables = []string{
	"users", "imports", "items", "item_embeddings", "collections", "collection_items", "usage", "usage_daily",
	"ai_spend", "reminders", "digest_events", "devices", "telegram_link_codes", "payment_events", "goose_db_version",
}

var errNoPassword = errors.New("app_rw password is empty")

// Migrate brings the database to the latest schema (goose, then River, then the app_rw password). Safe to run twice.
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

	// goose keeps its version table in app, so the schema must exist before its first Up.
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

	// format('%L') quotes the password as a literal; it is never logged.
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
