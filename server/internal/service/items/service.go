package items

import (
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"go.uber.org/zap"

	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type Saver struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	registry    *sources.Registry
	store       *media.Store
	analytics   *analytics.Client
	logger      *zap.Logger
	limiter     *limiter
}

type SaverParams struct {
	fx.In
	service.Params

	RiverClient    *river.Client[pgx.Tx]
	SourceRegistry *sources.Registry
	MediaStore     *media.Store
}

func NewSaver(p SaverParams) *Saver {
	return &Saver{
		pool: p.Pool, riverClient: p.RiverClient, registry: p.SourceRegistry, store: p.MediaStore, analytics: p.Analytics, logger: p.Logger,
		limiter: newLimiter(p.Config.Server.RateLimitItemsPerMinute),
	}
}
