package app

import (
	"github.com/riverqueue/river"
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/api"
	"github.com/caygnus/snipple/server/internal/domain/ports"
	"github.com/caygnus/snipple/server/internal/service"
	"github.com/caygnus/snipple/server/internal/service/ai"
	"github.com/caygnus/snipple/server/internal/service/billing"
	"github.com/caygnus/snipple/server/internal/service/items"
	"github.com/caygnus/snipple/server/internal/service/quota"
	"github.com/caygnus/snipple/server/internal/service/search"
	"github.com/caygnus/snipple/server/internal/service/telegram"
)

// ServiceModule is the one list of every service and of what the HTTP and worker modes mount. A lane adds
// its service constructor here, and its handlers, routes, workers and jobs to the provide functions below.
func ServiceModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("services", fx.Provide(
		service.NewParams,

		fx.Annotate(ai.NewClient, fx.As(new(ports.AI))),
		fx.Annotate(quota.New, fx.As(new(ports.Quota))),
		fx.Annotate(search.NewSearcher, fx.As(new(ports.Searcher))),
		fx.Annotate(items.NewSaver, fx.As(new(ports.ItemSaver))),
		fx.Annotate(telegram.NewSender, fx.As(new(ports.TelegramSender))),
		fx.Annotate(billing.NewAccount, fx.As(new(ports.BillingAccount))),

		provideHandlers,
		provideRoutes,
		provideWorkers,
		providePeriodic,
		provideBackground,
	))
}

// provideHandlers is every lane's operations; api.Merge fails if two lanes set one.
func provideHandlers() []api.Handlers { return nil }

// provideRoutes is the plain http.Handlers mounted on the shared mux.
func provideRoutes() []Route { return nil }

// provideWorkers is every lane's River workers.
func provideWorkers() []WorkerReg { return nil }

// providePeriodic is every lane's periodic jobs.
func providePeriodic() []*river.PeriodicJob { return nil }

// provideBackground is the services that start and stop with the app.
func provideBackground() []Background { return nil }
