// Package app assembles each mode's fx graph from the modules every lane fills.
package app

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/auth"
	"github.com/caygnus/snipple/server/internal/config"
	"github.com/caygnus/snipple/server/internal/db"
	domainauth "github.com/caygnus/snipple/server/internal/domain/auth"
	postgresauth "github.com/caygnus/snipple/server/internal/repository/postgres/auth"
	"github.com/caygnus/snipple/server/pkg/media"
	"github.com/caygnus/snipple/server/pkg/sources"
)

// Route is a plain http.Handler a lane mounts on the shared mux; group "routes".
type Route struct {
	Pattern string
	Handler http.Handler
}

// WorkerReg registers a lane's River workers; group "workers".
type WorkerReg func(*river.Workers)

// Background is a service that starts and stops with the app; group "background".
type Background interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// ConfigModule provides the configuration for mode and the block configs several modes share.
func ConfigModule(mode string) fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("config",
		fx.Provide(func() (*config.Configuration, error) {
			cfg, err := config.New()
			if err != nil {
				return nil, err //nolint:wrapcheck // the config error names the variable
			}

			if err := cfg.Check(mode); err != nil {
				return nil, err //nolint:wrapcheck // the check names the variable
			}

			return cfg, nil
		}),
		fx.Provide(func(cfg *config.Configuration) sources.Config {
			return sources.Config{YouTubeAPIKey: cfg.YouTube.APIKey}
		}),
		fx.Provide(func(cfg *config.Configuration) media.Config { return media.Config{Dir: cfg.Media.Dir} }),
	)
}

// CoreModule provides what api and worker share: the pool, the verifier, and analytics.
func CoreModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("core",
		fx.Provide(newPool),
		fx.Provide(NewUsageOptOut),
		fx.Provide(newAnalytics),
		fx.Provide(auth.JWTConfig),
		fx.Provide(fx.Annotate(postgresauth.New, fx.As(new(domainauth.Repository)))),
		fx.Provide(auth.NewVerifier),
	)
}

func newPool(lc fx.Lifecycle, cfg *config.Configuration) (*pgxpool.Pool, error) {
	pool, err := db.Open(context.Background(), cfg.Database.URL) //nolint:forbidigo // the pool is opened before the app's start context exists
	if err != nil {
		return nil, err //nolint:wrapcheck // db.Open names the step
	}

	lc.Append(fx.Hook{OnStop: func(context.Context) error {
		pool.Close()

		return nil
	}})

	return pool, nil
}

func newAnalytics(lc fx.Lifecycle, cfg *config.Configuration, optOut analytics.UsageOptOut, logger *zap.Logger) *analytics.Client {
	client := analytics.New(cfg, optOut, logger)
	lc.Append(fx.Hook{OnStop: func(context.Context) error { return client.Close() }})

	return client
}

// insertOnly is a River client that only enqueues: the api mode never runs jobs.
func insertOnly(pool *pgxpool.Pool) (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: "river"}) //nolint:wrapcheck // River names the failure
}
