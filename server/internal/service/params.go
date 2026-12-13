package service

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
)

type Params struct {
	Config    *config.Configuration
	Logger    *zap.Logger
	Pool      *pgxpool.Pool
	Analytics *analytics.Client
}

func NewParams(cfg *config.Configuration, logger *zap.Logger, pool *pgxpool.Pool, an *analytics.Client) Params {
	return Params{Config: cfg, Logger: logger, Pool: pool, Analytics: an}
}
