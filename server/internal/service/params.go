// Package service holds what every feature service is built from.
package service

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/config"
)

// Params are the shared dependencies a feature service takes in its constructor and uses to build
// whatever it needs, so a service can create another service without the wiring list changing.
type Params struct {
	Config    *config.Configuration
	Logger    *zap.Logger
	Pool      *pgxpool.Pool
	Analytics *analytics.Client
}

// NewParams bundles the shared dependencies.
func NewParams(cfg *config.Configuration, logger *zap.Logger, pool *pgxpool.Pool, an *analytics.Client) Params {
	return Params{Config: cfg, Logger: logger, Pool: pool, Analytics: an}
}
