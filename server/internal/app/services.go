package app

import (
	"context"
	"errors"
	"log/slog" //nolint:depguard // riverui takes a *slog.Logger; it is bridged to the zap logger below
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
	"riverqueue.com/riverui"

	"github.com/omkar273/snipple/server/internal/api"
	accountapi "github.com/omkar273/snipple/server/internal/api/v1/account"
	askapi "github.com/omkar273/snipple/server/internal/api/v1/ask"
	billingapi "github.com/omkar273/snipple/server/internal/api/v1/billing"
	collectionsapi "github.com/omkar273/snipple/server/internal/api/v1/collections"
	exportapi "github.com/omkar273/snipple/server/internal/api/v1/export"
	importsapi "github.com/omkar273/snipple/server/internal/api/v1/imports"
	itemsapi "github.com/omkar273/snipple/server/internal/api/v1/items"
	resurfaceapi "github.com/omkar273/snipple/server/internal/api/v1/resurface"
	searchapi "github.com/omkar273/snipple/server/internal/api/v1/search"
	telegramapi "github.com/omkar273/snipple/server/internal/api/v1/telegram"
	waitlistapi "github.com/omkar273/snipple/server/internal/api/v1/waitlist"
	"github.com/omkar273/snipple/server/internal/config"
	domainaccount "github.com/omkar273/snipple/server/internal/domain/account"
	domaincollections "github.com/omkar273/snipple/server/internal/domain/collections"
	domainexport "github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	postgresaccount "github.com/omkar273/snipple/server/internal/repository/postgres/account"
	postgrescollections "github.com/omkar273/snipple/server/internal/repository/postgres/collections"
	postgresexport "github.com/omkar273/snipple/server/internal/repository/postgres/export"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/account"
	"github.com/omkar273/snipple/server/internal/service/admin"
	"github.com/omkar273/snipple/server/internal/service/ai"
	asksvc "github.com/omkar273/snipple/server/internal/service/ask"
	"github.com/omkar273/snipple/server/internal/service/billing"
	collectionssvc "github.com/omkar273/snipple/server/internal/service/collections"
	exportsvc "github.com/omkar273/snipple/server/internal/service/export"
	"github.com/omkar273/snipple/server/internal/service/fetcher"
	importssvc "github.com/omkar273/snipple/server/internal/service/imports"
	"github.com/omkar273/snipple/server/internal/service/items"
	mcptools "github.com/omkar273/snipple/server/internal/service/mcp"
	"github.com/omkar273/snipple/server/internal/service/ops"
	"github.com/omkar273/snipple/server/internal/service/pipeline"
	"github.com/omkar273/snipple/server/internal/service/public"
	"github.com/omkar273/snipple/server/internal/service/quota"
	resurfacesvc "github.com/omkar273/snipple/server/internal/service/resurface"
	"github.com/omkar273/snipple/server/internal/service/search"
	"github.com/omkar273/snipple/server/internal/service/telegram"
	"github.com/omkar273/snipple/server/internal/service/waitlist"
	"github.com/omkar273/snipple/server/pkg/authjwt"
	"github.com/omkar273/snipple/server/pkg/mcpgw"
	"github.com/omkar273/snipple/server/pkg/media"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/resend"
	"github.com/omkar273/snipple/server/pkg/sources"
)

func ServiceModule() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("services", ai.Module(), resend.Module(), resurfacesvc.Providers(), fx.Provide(
		service.NewParams,

		func(cfg *config.Configuration) tgnotify.Config { return tgnotify.Config{Token: cfg.Telegram.BotToken} },
		func(cfg *config.Configuration) resend.Config { return resend.Config{APIKey: cfg.Waitlist.ResendAPIKey} },
		waitlist.New,

		quota.New,
		func(q *quota.Service) ports.Quota { return q },
		fx.Annotate(search.NewSearcher, fx.As(new(ports.Searcher))),
		items.NewSaver,
		items.NewService,
		asksvc.New,
		func(s *items.Saver) ports.ItemSaver { return s },
		fx.Annotate(telegram.NewSender, fx.As(fx.Self()), fx.As(new(ports.TelegramSender))),
		MCPConfig,
		mcptools.NewTools,
		billing.NewAccount,
		func(s *billing.Service) ports.BillingAccount { return s },
		billing.PaymentsConfig,

		fx.Annotate(postgresaccount.New, fx.As(new(domainaccount.Repository))),
		account.New,

		fx.Annotate(postgrescollections.New, fx.As(new(domaincollections.Repository))),
		collectionssvc.New,
		fx.Annotate(postgresexport.New, fx.As(new(domainexport.Repository))),
		exportsvc.New,
		resurfacesvc.New,
		importssvc.New,
		telegram.NewLinker,
		telegram.NewHandler,
		telegram.NewPoller,

		provideHandlers,
		newAdminRoute,
		provideRoutes,
		provideWorkers,
		providePeriodic,
		provideBackground,
	))
}

func provideHandlers(
	searcher ports.Searcher, saver *items.Saver, svc *items.Service, accounts *account.Service, cfg *config.Configuration,
	asker *asksvc.Service, exporter *exportsvc.Service, folders *collectionssvc.Service, bill *billing.Service, rc *river.Client[pgx.Tx],
	resurface *resurfacesvc.Service, linker *telegram.Linker, joins *waitlist.Service, imports *importssvc.Service,
) []api.Handlers {
	return []api.Handlers{
		searchapi.Handlers(searcher), itemsapi.Handlers(saver, svc), accountapi.Handlers(accounts, cfg), askapi.Handlers(asker), exportapi.Handlers(exporter),
		collectionsapi.Handlers(folders), billingapi.Handlers(bill, rc), resurfaceapi.Handlers(resurface),
		telegramapi.Handlers(linker), waitlistapi.Handlers(joins), importsapi.Handlers(imports),
	}
}

var errNotUserToken = errors.New("not a user token")

func MCPConfig(cfg *config.Configuration) mcpgw.Config {
	return mcpgw.Config{
		ResourceURL:          cfg.Server.PublicURL + "/mcp",
		AuthorizationServers: []string{cfg.Supabase.URL + "/auth/v1"},
		ResourceName:         "snipple",
		ServerName:           "snipple",
		ServerVersion:        "1.0.0",
		Accept: func(c authjwt.Claims) error {
			if _, err := uuid.Parse(c.Subject); err != nil || c.Role != "authenticated" {
				return errNotUserToken
			}

			return nil
		},
	}
}

const adminRiverPrefix = "/admin/river"

func newAdminRoute(lc fx.Lifecycle, cfg *config.Configuration, rc *river.Client[pgx.Tx], zl *zap.Logger) (Route, error) {
	route := Route{Pattern: adminRiverPrefix + "/"}
	if cfg.Admin.Password == "" {
		route.Handler = admin.BasicAuth(nil, "")

		return route, nil
	}

	logger := slog.New(zapslog.NewHandler(zl.Core()))

	ui, err := riverui.NewHandler(&riverui.HandlerOpts{Endpoints: riverui.NewEndpoints(rc, nil), Logger: logger, Prefix: adminRiverPrefix})
	if err != nil {
		return Route{}, err //nolint:wrapcheck // riverui names the failure
	}

	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error { return ui.Start(ctx) }}) //nolint:wrapcheck // riverui names the failure

	route.Handler = admin.BasicAuth(ui, cfg.Admin.Password)

	return route, nil
}

func provideRoutes(cfg *config.Configuration, gw *mcpgw.Gateway, pool *pgxpool.Pool, logger *zap.Logger, imports *importssvc.Service, adminRoute Route) []Route {
	return []Route{
		{Pattern: "GET /.well-known/assetlinks.json", Handler: account.AssetLinks(cfg)},
		{Pattern: "/mcp", Handler: gw.Handler()},
		{Pattern: "GET /.well-known/oauth-protected-resource", Handler: gw.MetadataHandler()},
		{Pattern: "GET /.well-known/oauth-protected-resource/mcp", Handler: gw.MetadataHandler()},
		{Pattern: "GET /c/{slug}", Handler: public.NewHandler(pool, logger)},
		{Pattern: "GET /platform-icons/{slug}", Handler: imports.IconHandler()},
		adminRoute,
	}
}

func provideWorkers(p service.Params, n *tgnotify.Sender, reg *sources.Registry, aiClient ports.AI, q *quota.Service, store *media.Store, bill *billing.Service, reminders *resurfacesvc.SendReminderWorker, digestTick *resurfacesvc.DigestTickWorker, digest *resurfacesvc.WeeklyDigestWorker, sender *telegram.Sender, searcher ports.Searcher, fetchWorker *fetcher.FetchWorker, sweep *fetcher.MediaSweepWorker) []WorkerReg {
	return []WorkerReg{
		ops.Register(p, n), items.RegisterDeepen(p.Pool, reg), pipeline.Register(p, aiClient, q, store, reg),
		pipeline.RegisterReembed(p.Pool, aiClient, p.Config.AI.Models.Embed), billing.RegisterRequeue(bill), billing.RegisterMonthlyReset(bill),
		resurfacesvc.RegisterReminder(reminders), resurfacesvc.RegisterDigestTick(digestTick), resurfacesvc.RegisterWeeklyDigest(digest), importssvc.Register(p, reg, store),
		fetcher.RegisterFetch(fetchWorker), fetcher.RegisterSweep(sweep), telegram.RegisterReady(p.Pool, sender, searcher, p.Logger),
	}
}

func providePeriodic() []*river.PeriodicJob {
	return slices.Concat([]*river.PeriodicJob{ops.PeriodicJob(), resurfacesvc.DigestPeriodicJob()}, billing.PeriodicJobs(), importssvc.PeriodicJobs(), fetcher.PeriodicJobs())
}

func provideBackground(p *telegram.Poller) []Background { return []Background{p} }
