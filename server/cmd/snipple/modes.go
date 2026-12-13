package main

import (
	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/internal/app"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/service/fetcher"
	aiblock "github.com/omkar273/snipple/server/pkg/ai"
	"github.com/omkar273/snipple/server/pkg/authjwt"
	fetchblock "github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/hybridsearch"
	"github.com/omkar273/snipple/server/pkg/mcpgw"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
	telegramblock "github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/payments"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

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

func fetcherOptions() []fx.Option {
	return []fx.Option{app.ConfigModule(config.ModeFetcher), media.Module(), builtin.Module(), fetcher.ServerModule()}
}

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
