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

func StartHTTPServer(
	lc fx.Lifecycle,
	cfg *config.Configuration,
	logger *zap.Logger,
	analyticsClient *analytics.Client,
	verifier *auth.Verifier,
	handlers []api.Handlers,
	routes []Route,
) error {
	merged, err := api.Merge(handlers)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	humaAPI := api.NewAPI(mux, analyticsClient, logger)
	humaAPI.UseMiddleware(auth.HumaMiddleware(humaAPI, verifier))
	api.Register(humaAPI, merged)
	v1.Health(humaAPI)

	for _, route := range routes {
		mux.Handle(route.Pattern, route.Handler)
	}

	mux.HandleFunc("/", notFound)

	server := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Server.Port),
		Handler:           middleware.RequestLog(logger)(middleware.Recover(analyticsClient, logger)(middleware.CORS(webOrigin(cfg), mux))),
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
		OnStop: server.Shutdown,
	})

	return nil
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(ierr.Respond(ierr.New(ierr.CodeNotFound, "not found")))
}

func webOrigin(cfg *config.Configuration) string {
	u, err := url.Parse(cfg.WebAppURL())
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}

	return u.Scheme + "://" + u.Host
}
