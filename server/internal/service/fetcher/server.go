package fetcher

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	readHeaderTimeout = 5 * time.Second
	writeTimeout      = 200 * time.Second
)

func ServerModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("fetcher-server", fx.Provide(newFetchConfig, fx.Annotate(newResolver, fx.As(new(fetch.Resolver))), fetch.NewServer), fx.Invoke(serve))
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func logRequests(h http.Handler, logger *zap.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		h.ServeHTTP(sw, r)

		logger.Info("fetcher_request",
			zap.String("route", route(r)), zap.Int("status", sw.status), zap.Int64("duration_ms", time.Since(start).Milliseconds()))
	})
}

func route(r *http.Request) string {
	method, path, found := strings.Cut(r.Pattern, " ")
	if !found {
		return method
	}

	return path
}

func serve(lc fx.Lifecycle, cfg *config.Configuration, logger *zap.Logger, s *fetch.Server) {
	server := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Fetcher.Port),
		Handler:           logRequests(s.Handler(), logger),
		ReadHeaderTimeout: readHeaderTimeout,
		WriteTimeout:      writeTimeout,
	}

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

const (
	ytDlpPath   = "/usr/local/bin/yt-dlp"
	ffmpegPath  = "/opt/ffmpeg/bin/ffmpeg"
	ffprobePath = "/opt/ffmpeg/bin/ffprobe"
)

type registryResolver struct{ reg *sources.Registry }

func newResolver(reg *sources.Registry) registryResolver { return registryResolver{reg} }

func (r registryResolver) Target(raw string) (fetch.Target, error) {
	ref, err := r.reg.Parse(raw)
	if err != nil {
		return fetch.Target{}, err //nolint:wrapcheck // the registry error names the refusal
	}

	a, _ := r.reg.Lookup(ref.Platform)
	t := fetch.Target{Platform: ref.Platform, HasMedia: a.Info().HasMedia}

	if p, ok := a.(sources.FetchPolicy); ok {
		t.Extractors, t.Blocked = p.Extractors(), p.Blocked
	}

	return t, nil
}

func (r registryResolver) Final(location string) bool {
	ref, err := r.reg.Parse(location)

	return err == nil && !ref.NeedsResolve
}

func newFetchConfig(cfg *config.Configuration) fetch.Config {
	return fetch.Config{
		ServiceURL: cfg.Fetcher.URL,
		ProxyURL:   cfg.Fetcher.EgressProxyURL,
		MediaDir:   cfg.Media.Dir,
		Tools:      fetch.Tools{YtDlp: ytDlpPath, FFmpeg: ffmpegPath, FFprobe: ffprobePath, Run: fetch.ExecRun},
	}
}
