package main

import (
	"time"

	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/logger"
	"github.com/omkar273/snipple/server/internal/service/fetcher"
	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

func main() {
	time.Local = time.UTC

	fx.New(options()...).Run()
}

func options() []fx.Option {
	return []fx.Option{
		fx.WithLogger(logger.NewStartupLogger),
		fx.Provide(
			config.New,
			logger.NewLogger,
			fetcher.FetchConfig,
			func() sources.Config { return sources.Config{} },
		),
		builtin.Module(),
		fx.Invoke(fetcher.StartFetcherServer),
	}
}
