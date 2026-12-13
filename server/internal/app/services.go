package app

import (
	"github.com/riverqueue/river"
	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/internal/api"
	accountapi "github.com/omkar273/snipple/server/internal/api/v1/account"
	askapi "github.com/omkar273/snipple/server/internal/api/v1/ask"
	itemsapi "github.com/omkar273/snipple/server/internal/api/v1/items"
	searchapi "github.com/omkar273/snipple/server/internal/api/v1/search"
	"github.com/omkar273/snipple/server/internal/config"
	domainaccount "github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	postgresaccount "github.com/omkar273/snipple/server/internal/repository/postgres/account"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/account"
	"github.com/omkar273/snipple/server/internal/service/ai"
	asksvc "github.com/omkar273/snipple/server/internal/service/ask"
	"github.com/omkar273/snipple/server/internal/service/billing"
	"github.com/omkar273/snipple/server/internal/service/items"
	"github.com/omkar273/snipple/server/internal/service/ops"
	"github.com/omkar273/snipple/server/internal/service/quota"
	"github.com/omkar273/snipple/server/internal/service/search"
	"github.com/omkar273/snipple/server/internal/service/telegram"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/sources"
)

func ServiceModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("services", fx.Provide(
		service.NewParams,

		func(cfg *config.Configuration) tgnotify.Config { return tgnotify.Config{Token: cfg.Telegram.BotToken} },

		fx.Annotate(ai.NewClient, fx.As(new(ports.AI))),
		fx.Annotate(quota.New, fx.As(new(ports.Quota))),
		fx.Annotate(search.NewSearcher, fx.As(new(ports.Searcher))),
		items.NewSaver,
		items.NewService,
		asksvc.New,
		func(s *items.Saver) ports.ItemSaver { return s },
		fx.Annotate(telegram.NewSender, fx.As(new(ports.TelegramSender))),
		fx.Annotate(billing.NewAccount, fx.As(new(ports.BillingAccount))),

		fx.Annotate(postgresaccount.New, fx.As(new(domainaccount.Repository))),
		account.New,

		provideHandlers,
		provideRoutes,
		provideWorkers,
		providePeriodic,
		provideBackground,
	))
}

func provideHandlers(
	searcher ports.Searcher, saver *items.Saver, svc *items.Service, accounts *account.Service, cfg *config.Configuration,
	asker *asksvc.Service,
) []api.Handlers {
	return []api.Handlers{
		searchapi.Handlers(searcher), itemsapi.Handlers(saver, svc), accountapi.Handlers(accounts, cfg), askapi.Handlers(asker),
	}
}

func provideRoutes(cfg *config.Configuration) []Route {
	return []Route{{Pattern: "GET /.well-known/assetlinks.json", Handler: account.AssetLinks(cfg)}}
}

func provideWorkers(p service.Params, n *tgnotify.Sender, reg *sources.Registry) []WorkerReg {
	return []WorkerReg{ops.Register(p, n), items.RegisterDeepen(p.Pool, reg)}
}

func providePeriodic() []*river.PeriodicJob { return []*river.PeriodicJob{ops.PeriodicJob()} }

func provideBackground() []Background { return nil }
