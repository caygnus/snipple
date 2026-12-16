package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/types"
)

type WorkerReg func(*river.Workers)

type Background interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

func NewLogger(cfg *config.Configuration) (*zap.Logger, error) {
	if !cfg.Logging.Enabled {
		return zap.NewNop(), nil
	}

	level, err := zap.ParseAtomicLevel(cfg.Logging.Level)
	if err != nil {
		return nil, err
	}

	logConfig := zap.NewProductionConfig()
	logConfig.Level = level
	logConfig.OutputPaths = []string{"stdout"}

	return logConfig.Build()
}

func NewPool(lc fx.Lifecycle, cfg *config.Configuration) (*pgxpool.Pool, error) {
	pool, err := db.Open(context.Background(), cfg.Database.URL)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error { return db.CheckRole(ctx, pool) },
		OnStop: func(context.Context) error {
			pool.Close()

			return nil
		},
	})

	return pool, nil
}

func NewAnalytics(lc fx.Lifecycle, cfg *config.Configuration, optOut analytics.UsageOptOut, logger *zap.Logger) *analytics.Client {
	client := analytics.New(cfg, optOut, logger)
	lc.Append(fx.Hook{OnStop: func(context.Context) error { return client.Close() }})

	return client
}

func NewInsertClient(pool *pgxpool.Pool) (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: "river"})
}

func NewUsageOptOut(pool *pgxpool.Pool) analytics.UsageOptOut {
	return func(ctx context.Context) (bool, error) {
		var optedOut bool

		err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, "select not share_usage_data from app.users where id = $1", types.UserID(ctx)).Scan(&optedOut)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}

			return err
		})

		return optedOut, err
	}
}
