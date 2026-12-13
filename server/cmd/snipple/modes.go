package main

import (
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/app"
	"github.com/caygnus/snipple/server/internal/config"
	"github.com/caygnus/snipple/server/internal/service/account"
	"github.com/caygnus/snipple/server/internal/service/ai"
	"github.com/caygnus/snipple/server/internal/service/ask"
	"github.com/caygnus/snipple/server/internal/service/billing"
	"github.com/caygnus/snipple/server/internal/service/collections"
	"github.com/caygnus/snipple/server/internal/service/export"
	"github.com/caygnus/snipple/server/internal/service/fetcher"
	"github.com/caygnus/snipple/server/internal/service/imports"
	"github.com/caygnus/snipple/server/internal/service/items"
	"github.com/caygnus/snipple/server/internal/service/mcp"
	"github.com/caygnus/snipple/server/internal/service/ops"
	"github.com/caygnus/snipple/server/internal/service/pipeline"
	"github.com/caygnus/snipple/server/internal/service/public"
	"github.com/caygnus/snipple/server/internal/service/quota"
	"github.com/caygnus/snipple/server/internal/service/resurface"
	"github.com/caygnus/snipple/server/internal/service/search"
	"github.com/caygnus/snipple/server/internal/service/telegram"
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

// domainModules are the lanes' modules: a lane adds its parts to its own and never edits this list.
func domainModules() []fx.Option {
	return []fx.Option{
		ai.Module(), quota.Module(), search.Module(), items.Module(), pipeline.Module(), export.Module(), account.Module(),
		fetcher.Module(), imports.Module(), telegram.Module(), ops.Module(), mcp.Module(), ask.Module(), resurface.Module(),
		collections.Module(), public.Module(), billing.Module(),
	}
}

func apiOptions() []fx.Option {
	return append(append([]fx.Option{app.ConfigModule(config.ModeAPI), app.CoreModule(), app.HTTPModule()}, blockModules()...), domainModules()...)
}

func workerOptions() []fx.Option {
	return append(append([]fx.Option{app.ConfigModule(config.ModeWorker), app.CoreModule(), app.WorkerModule()}, blockModules()...), domainModules()...)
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
