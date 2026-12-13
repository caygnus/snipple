package main

import (
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/app"
	"github.com/caygnus/snipple/server/internal/config"
	"github.com/caygnus/snipple/server/internal/service/fetcher"
	aiblock "github.com/caygnus/snipple/server/pkg/ai"
	"github.com/caygnus/snipple/server/pkg/authjwt"
	fetchblock "github.com/caygnus/snipple/server/pkg/fetch"
	"github.com/caygnus/snipple/server/pkg/hybridsearch"
	"github.com/caygnus/snipple/server/pkg/mcpgw"
	"github.com/caygnus/snipple/server/pkg/media"
	"github.com/caygnus/snipple/server/pkg/notifications/fcm"
	telegramblock "github.com/caygnus/snipple/server/pkg/notifications/telegram"
	"github.com/caygnus/snipple/server/pkg/payments"
	"github.com/caygnus/snipple/server/pkg/sources/builtin"
)

// blockModules are the generic blocks the api and worker modes build on.
func blockModules() []fx.Option {
	return []fx.Option{
		authjwt.Module(), builtin.Module(), media.Module(), aiblock.Module(), hybridsearch.Module(), fetchblock.Module(),
		mcpgw.Module(), fcm.Module(), telegramblock.Module(), payments.Module(),
	}
}

func apiOptions() []fx.Option {
	return append([]fx.Option{app.ConfigModule(config.ModeAPI), app.CoreModule(), app.HTTPModule(), app.ServiceModule()}, blockModules()...)
}

func workerOptions() []fx.Option {
	return append([]fx.Option{app.ConfigModule(config.ModeWorker), app.CoreModule(), app.WorkerModule(), app.ServiceModule()}, blockModules()...)
}

// fetcherOptions has no database and no secrets.
func fetcherOptions() []fx.Option {
	return []fx.Option{app.ConfigModule(config.ModeFetcher), media.Module(), builtin.Module(), fetcher.ServerModule()}
}

// modeOptions is the fx graph of a mode that builds one.
func modeOptions(mode string) []fx.Option {
	switch mode {
	case config.ModeAPI:
		return apiOptions()
	case config.ModeWorker:
		return workerOptions()
	case config.ModeFetcher:
		return fetcherOptions()
	default:
		return nil
	}
}
