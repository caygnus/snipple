package app

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	domainauth "github.com/omkar273/snipple/server/internal/domain/auth"
	postgresauth "github.com/omkar273/snipple/server/internal/repository/postgres/auth"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type Route struct {
	Pattern string
	Handler http.Handler
}

type WorkerReg func(*river.Workers)

type Background interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

func ConfigModule(mode string) fx.Option {
	return fx.Module("config",
		fx.Provide(func() (*config.Configuration, error) {
			cfg, err := config.New()
			if err != nil {
				return nil, err
			}

			if err := cfg.Check(mode); err != nil {
				return nil, err
			}

			return cfg, nil
		}),
		fx.Provide(func(cfg *config.Configuration) sources.Config {
			return sources.Config{YouTubeAPIKey: cfg.YouTube.APIKey}
		}),
		fx.Provide(func(cfg *config.Configuration) media.Config { return media.Config{Dir: cfg.Media.Dir} }),
	)
}

func CoreModule() fx.Option {
	return fx.Module("core",
		fx.Provide(newPool),
		fx.Provide(newInsertClient),
		fx.Provide(NewUsageOptOut),
		fx.Provide(newAnalytics),
		fx.Provide(auth.JWTConfig),
		fx.Provide(fx.Annotate(postgresauth.New, fx.As(new(domainauth.Repository)))),
		fx.Provide(auth.NewVerifier),
	)
}

func newPool(lc fx.Lifecycle, cfg *config.Configuration) (*pgxpool.Pool, error) {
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

func newAnalytics(lc fx.Lifecycle, cfg *config.Configuration, optOut analytics.UsageOptOut, logger *zap.Logger) *analytics.Client {
	client := analytics.New(cfg, optOut, logger)
	lc.Append(fx.Hook{OnStop: func(context.Context) error { return client.Close() }})

	return client
}

func newInsertClient(pool *pgxpool.Pool) (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: "river"})
}

func NewUsageOptOut(pool *pgxpool.Pool) analytics.UsageOptOut {
	return func(ctx context.Context) (bool, error) {
		var optedOut bool

		err := db.WithUser(ctx, pool, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, "select not share_usage_data from app.users where id = $1", types.UserID(ctx)).Scan(&optedOut)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}

			return err
		})

		return optedOut, err
	}
}
