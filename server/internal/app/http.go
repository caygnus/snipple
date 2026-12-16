package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 60 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 60 * time.Second
	drainTimeout      = 7 * time.Second
)

func StartHTTPServer(
	lc fx.Lifecycle,
	cfg *config.Configuration,
	logger *zap.Logger,
	analyticsClient *analytics.Client,
	verifier *auth.Verifier,
	handlers api.Handlers,
) {
	server := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Server.Port),
		Handler:           api.NewRouter(cfg, logger, analyticsClient, verifier, handlers),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
			if err != nil {
				return err
			}

			go func() {
				if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("http_serve_failed", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			drainCtx, cancel := context.WithTimeout(ctx, drainTimeout)
			defer cancel()

			if err := server.Shutdown(drainCtx); err != nil {
				logger.Warn("http_drain_timed_out", zap.Error(err))

				return server.Close()
			}

			return nil
		},
	})
}
