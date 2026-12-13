package fetcher

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/config"
)

const readHeaderTimeout = 5 * time.Second

// ServerModule is the fetcher mode's internal HTTP service on FETCHER_PORT; Phase A serves only /healthz.
func ServerModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("fetcher-server", fx.Invoke(serve))
}

func serve(lc fx.Lifecycle, cfg *config.Configuration, logger *zap.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	server := &http.Server{Addr: ":" + strconv.Itoa(cfg.Fetcher.Port), Handler: mux, ReadHeaderTimeout: readHeaderTimeout}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
			if err != nil {
				return err //nolint:wrapcheck // the address is in the error
			}

			go func() {
				if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("fetcher_serve_failed", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: server.Shutdown,
	})
}
