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

func HTTPModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("http",
		fx.Provide(insertOnly),
		fx.Provide(newMux),
		fx.Provide(newHumaAPI),
		fx.Invoke(registerRoutes),
		fx.Invoke(serve),
	)
}

func newMux() *http.ServeMux { return http.NewServeMux() }

type humaParams struct {
	fx.In

	Mux       *http.ServeMux
	Analytics *analytics.Client
	Logger    *zap.Logger
	Verifier  *auth.Verifier
	Handlers  []api.Handlers
}

func newHumaAPI(p humaParams) (huma.API, error) { //nolint:ireturn // huma.API is the type the API is passed around as
	a := api.NewAPI(p.Mux, p.Analytics, p.Logger)
	a.UseMiddleware(auth.HumaMiddleware(a, p.Verifier))

	merged, err := api.Merge(p.Handlers)
	if err != nil {
		return nil, err //nolint:wrapcheck // Merge names the operation set twice
	}

	api.Register(a, merged)
	v1.Health(a)

	return a, nil
}

type routeParams struct {
	fx.In

	Mux    *http.ServeMux
	API    huma.API
	Routes []Route
}

func registerRoutes(p routeParams) {
	for _, r := range p.Routes {
		p.Mux.Handle(r.Pattern, r.Handler)
	}

	p.Mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(ierr.Respond(ierr.New(ierr.CodeNotFound, "not found"))) //nolint:errchkjson // the response has plain fields
	})
}

type serveParams struct {
	fx.In

	Lifecycle fx.Lifecycle
	Config    *config.Configuration
	Mux       *http.ServeMux
	Analytics *analytics.Client
	Logger    *zap.Logger
}

func webOrigin(cfg *config.Configuration) string {
	u, err := url.Parse(cfg.WebAppURL())
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}

	return u.Scheme + "://" + u.Host
}

func serve(p serveParams) {
	handler := middleware.RequestLog(p.Logger)(middleware.Recover(p.Analytics, p.Logger)(middleware.CORS(webOrigin(p.Config), p.Mux)))
	server := &http.Server{
		Addr: ":" + strconv.Itoa(p.Config.Server.Port), Handler: handler,
		ReadHeaderTimeout: readHeaderTimeout, ReadTimeout: readTimeout, WriteTimeout: writeTimeout, IdleTimeout: idleTimeout,
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
			if err != nil {
				return err //nolint:wrapcheck // the address is in the error
			}

			go func() {
				if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
					p.Logger.Error("http_serve_failed", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: server.Shutdown,
	})
}
