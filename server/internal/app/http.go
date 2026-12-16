package app

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/rest/middleware"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 60 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 60 * time.Second
)

func HTTPModule() fx.Option {
	return fx.Module("http",
		fx.Provide(newMux),
		fx.Provide(newHumaAPI),
		fx.Invoke(registerRoutes),
		fx.Invoke(serve),
	)
}

func newMux() *http.ServeMux { return http.NewServeMux() }

func newHumaAPI(mux *http.ServeMux, an *analytics.Client, logger *zap.Logger, verifier *auth.Verifier, handlers []api.Handlers) (huma.API, error) { //nolint:ireturn // huma.API is the type the API is passed around as
	a := api.NewAPI(mux, an, logger)
	a.UseMiddleware(auth.HumaMiddleware(a, verifier))

	merged, err := api.Merge(handlers)
	if err != nil {
		return nil, err
	}

	api.Register(a, merged)
	v1.Health(a)

	return a, nil
}

func registerRoutes(mux *http.ServeMux, _ huma.API, routes []Route) {
	for _, r := range routes {
		mux.Handle(r.Pattern, r.Handler)
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(ierr.Respond(ierr.New(ierr.CodeNotFound, "not found"))) //nolint:errchkjson // the response has plain fields
	})
}

func webOrigin(cfg *config.Configuration) string {
	u, err := url.Parse(cfg.WebAppURL())
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}

	return u.Scheme + "://" + u.Host
}

func serve(lc fx.Lifecycle, cfg *config.Configuration, mux *http.ServeMux, an *analytics.Client, logger *zap.Logger) {
	handler := middleware.RequestLog(logger)(middleware.Recover(an, logger)(middleware.CORS(webOrigin(cfg), mux)))
	server := &http.Server{
		Addr: ":" + strconv.Itoa(cfg.Server.Port), Handler: handler,
		ReadHeaderTimeout: readHeaderTimeout, ReadTimeout: readTimeout, WriteTimeout: writeTimeout, IdleTimeout: idleTimeout,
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
		OnStop: server.Shutdown,
	})
}
