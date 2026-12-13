package items

import (
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type Saver struct {
	pool    *pgxpool.Pool
	rc      *river.Client[pgx.Tx]
	reg     *sources.Registry
	store   *media.Store
	an      *analytics.Client
	logger  *zap.Logger
	limiter *limiter
}

func NewSaver(
	pool *pgxpool.Pool, rc *river.Client[pgx.Tx], reg *sources.Registry, store *media.Store,
	cfg *config.Configuration, an *analytics.Client, logger *zap.Logger,
) *Saver {
	return &Saver{
		pool: pool, rc: rc, reg: reg, store: store, an: an, logger: logger,
		limiter: newLimiter(cfg.Server.RateLimitItemsPerMinute),
	}
}
