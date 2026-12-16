package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"go.uber.org/dig"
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
	"github.com/omkar273/snipple/server/internal/app"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	domaincollections "github.com/omkar273/snipple/server/internal/domain/collections"
	domainimports "github.com/omkar273/snipple/server/internal/domain/imports"
	domainitems "github.com/omkar273/snipple/server/internal/domain/items"
	domainpipeline "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domainpublic "github.com/omkar273/snipple/server/internal/domain/public"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/account"
	"github.com/omkar273/snipple/server/internal/service/admin"
	"github.com/omkar273/snipple/server/internal/service/ai"
	"github.com/omkar273/snipple/server/internal/service/ask"
	"github.com/omkar273/snipple/server/internal/service/billing"
	"github.com/omkar273/snipple/server/internal/service/collections"
	"github.com/omkar273/snipple/server/internal/service/export"
	"github.com/omkar273/snipple/server/internal/service/fetcher"
	"github.com/omkar273/snipple/server/internal/service/imports"
	"github.com/omkar273/snipple/server/internal/service/items"
	mcptools "github.com/omkar273/snipple/server/internal/service/mcp"
	"github.com/omkar273/snipple/server/internal/service/ops"
	"github.com/omkar273/snipple/server/internal/service/pipeline"
	"github.com/omkar273/snipple/server/internal/service/public"
	"github.com/omkar273/snipple/server/internal/service/quota"
	"github.com/omkar273/snipple/server/internal/service/resurface"
	"github.com/omkar273/snipple/server/internal/service/search"
	"github.com/omkar273/snipple/server/internal/service/telegram"
	"github.com/omkar273/snipple/server/internal/service/waitlist"
	aigateway "github.com/omkar273/snipple/server/pkg/ai"
	"github.com/omkar273/snipple/server/pkg/authjwt"
	fetchclient "github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/mcpgw"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/payments"
	"github.com/omkar273/snipple/server/pkg/resend"
	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

var errStopped = errors.New("stopped after a failure")

func main() {
	modes := []string{config.ModeAPI, config.ModeWorker, config.ModeFetcher, config.ModeMigrate, config.ModeOpenAPI}
	if len(os.Args) != 2 || !slices.Contains(modes, os.Args[1]) {
		fmt.Fprintln(os.Stderr, "usage: snipple <api|worker|fetcher|migrate|openapi>")
		os.Exit(2)
	}

	if os.Args[1] == config.ModeOpenAPI {
		if err := runOpenAPI(); err != nil {
			fmt.Fprintln(os.Stderr, "openapi_failed", err)
			os.Exit(1)
		}

		return
	}

	logConfig := zap.NewProductionConfig()
	logConfig.OutputPaths = []string{"stdout"}

	logger, err := logConfig.Build()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logger_failed", err)
		os.Exit(1)
	}

	if os.Args[1] == config.ModeMigrate {
		err = runMigrate(logger)
	} else {
		err = run(os.Args[1], logger)
	}

	if err != nil {
		logger.Error("process_crashed", zap.String("mode", os.Args[1]), zap.Error(err))
	}

	_ = logger.Sync()

	if err != nil {
		os.Exit(1)
	}
}

func run(mode string, logger *zap.Logger) error {
	application := fx.New(
		fx.NopLogger,
		fx.Supply(logger),
		fx.Options(modeOptions(mode)...),
		fx.StopTimeout(stopTimeout(mode)),
	)

	startCtx, cancelStart := context.WithTimeout(context.Background(), application.StartTimeout())
	defer cancelStart()

	if err := application.Start(startCtx); err != nil {
		return dig.RootCause(err)
	}

	signal := <-application.Wait()

	stopCtx, cancelStop := context.WithTimeout(context.Background(), application.StopTimeout())
	defer cancelStop()

	if err := application.Stop(stopCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	if signal.ExitCode != 0 {
		return fmt.Errorf("%w: exit code %d", errStopped, signal.ExitCode)
	}

	return nil
}

func modeOptions(mode string) []fx.Option {
	switch mode {
	case config.ModeAPI:
		return []fx.Option{app.ConfigModule(mode), app.CoreModule(), packageModules(), serviceProviders(), app.HTTPModule()}
	case config.ModeWorker:
		return []fx.Option{app.ConfigModule(mode), app.CoreModule(), packageModules(), serviceProviders(), app.WorkerModule()}
	case config.ModeFetcher:
		return []fx.Option{app.ConfigModule(mode), media.Module(), builtin.Module(), fetcher.ServerModule()}
	default:
		return nil
	}
}

func packageModules() fx.Option {
	return fx.Options(
		authjwt.Module(), builtin.Module(), media.Module(), aigateway.Module(), fetchclient.Module(), mcpgw.Module(),
		fcm.Module(), tgnotify.Module(), payments.Module(), resend.Module(),

		fx.Provide(
			ai.GatewayConfig, billing.PaymentsConfig, fetcher.FetchConfig, fetcher.NewHTTPClient, resurface.FCMConfig, mcptools.GatewayConfig,
			func(cfg *config.Configuration) tgnotify.Config { return tgnotify.Config{Token: cfg.Telegram.BotToken} },
			func(cfg *config.Configuration) resend.Config { return resend.Config{APIKey: cfg.Waitlist.ResendAPIKey} },
		),
	)
}

func serviceProviders() fx.Option {
	return fx.Provide(
		repository.NewAccountRepository,
		repository.NewAskRepository,
		repository.NewCollectionRepository,
		repository.NewExportRepository,
		repository.NewItemRepository,
		repository.NewImportRepository,
		repository.NewPipelineRepository,
		repository.NewBillingRepository,
		repository.NewQuotaRepository,
		repository.NewSpendStore,
		repository.NewFetchRepository,
		repository.NewPublicRepository,
		repository.NewReminderRepository,
		repository.NewDeviceRepository,
		repository.NewDigestRepository,
		repository.NewSearchRepository,
		repository.NewTelegramRepository,
		repository.NewJobQueue,

		service.NewParams,
		fx.Annotate(quota.NewQuotaService, fx.As(fx.Self()), fx.As(new(ports.QuotaService))),
		ai.NewAIService,
		search.NewSearchService,
		fx.Annotate(items.NewItemService, fx.As(fx.Self()), fx.As(new(ports.ItemService))),
		fx.Annotate(billing.NewBillingService, fx.As(fx.Self()), fx.As(new(ports.BillingService))),
		fx.Annotate(telegram.NewTelegramService, fx.As(fx.Self()), fx.As(new(ports.TelegramService))),
		account.NewAccountService,
		ask.NewAskService,
		collections.NewCollectionService,
		export.NewExportService,
		imports.NewImportService,
		resurface.NewResurfaceService,
		waitlist.NewWaitlistService,
		mcptools.NewTools,

		resurface.NewReminderWorker,
		resurface.NewDigestTickWorker,
		resurface.NewWeeklyDigestWorker,
		fetcher.NewFetchWorker,
		fetcher.NewSweepWorker,

		provideHandlers,
		provideAdminRoute,
		provideRoutes,
		provideWorkers,
		providePeriodic,
		provideBackground,
	)
}

func provideHandlers(
	cfg *config.Configuration, searchService ports.SearchService, itemService items.ItemService,
	accountService account.AccountService, askService ask.AskService, exportService export.ExportService, collectionService collections.CollectionService,
	billingService billing.BillingService, resurfaceService resurface.ResurfaceService, telegramService telegram.TelegramService,
	waitlistService waitlist.WaitlistService, importService imports.ImportService,
) []api.Handlers {
	return []api.Handlers{
		searchapi.Handlers(searchService), itemsapi.Handlers(itemService), accountapi.Handlers(accountService, cfg), askapi.Handlers(askService),
		exportapi.Handlers(exportService), collectionsapi.Handlers(collectionService), billingapi.Handlers(billingService),
		resurfaceapi.Handlers(resurfaceService), telegramapi.Handlers(telegramService), waitlistapi.Handlers(waitlistService),
		importsapi.Handlers(importService),
	}
}

const adminRiverPrefix = "/admin/river"

func provideAdminRoute(lc fx.Lifecycle, cfg *config.Configuration, riverClient *river.Client[pgx.Tx], zapLogger *zap.Logger) (app.Route, error) {
	route := app.Route{Pattern: adminRiverPrefix + "/"}
	if cfg.Admin.Password == "" {
		route.Handler = admin.BasicAuth(nil, "")

		return route, nil
	}

	logger := slog.New(zapslog.NewHandler(zapLogger.Core()))

	ui, err := riverui.NewHandler(&riverui.HandlerOpts{Endpoints: riverui.NewEndpoints(riverClient, nil), Logger: logger, Prefix: adminRiverPrefix})
	if err != nil {
		return app.Route{}, err
	}

	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error { return ui.Start(ctx) }})

	route.Handler = admin.BasicAuth(ui, cfg.Admin.Password)

	return route, nil
}

func provideRoutes(cfg *config.Configuration, gateway *mcpgw.Gateway, publicRepository domainpublic.Repository, logger *zap.Logger, importService imports.ImportService, adminRoute app.Route) []app.Route {
	return []app.Route{
		{Pattern: "GET /.well-known/assetlinks.json", Handler: account.AssetLinks(cfg)},
		{Pattern: "/mcp", Handler: gateway.Handler()},
		{Pattern: "GET /.well-known/oauth-protected-resource", Handler: gateway.MetadataHandler()},
		{Pattern: "GET /.well-known/oauth-protected-resource/mcp", Handler: gateway.MetadataHandler()},
		{Pattern: "GET /c/{slug}", Handler: public.NewHandler(publicRepository, logger)},
		{Pattern: "GET /platform-icons/{slug}", Handler: importService.IconHandler()},
		adminRoute,
	}
}

func provideWorkers(
	params service.Params, itemRepository domainitems.Repository, importRepository domainimports.Repository, pipelineRepository domainpipeline.Repository,
	collectionRepository domaincollections.Repository, queue ports.JobQueue, spend aigateway.SpendStore, alerts *tgnotify.Sender, registry *sources.Registry, store *media.Store,
	aiService ports.AIService, quotaService quota.QuotaService, searchService ports.SearchService,
	billingService billing.BillingService, telegramService telegram.TelegramService,
	reminder *resurface.SendReminderWorker, digestTick *resurface.DigestTickWorker, weeklyDigest *resurface.WeeklyDigestWorker,
	fetch *fetcher.FetchWorker, sweep *fetcher.MediaSweepWorker,
) []app.WorkerReg {
	return []app.WorkerReg{
		ops.Register(params, queue, spend, alerts),
		items.RegisterDeepen(params.Pool, itemRepository, queue, registry),
		pipeline.Register(params, pipelineRepository, itemRepository, collectionRepository, queue, aiService, quotaService, store, registry),
		pipeline.RegisterReembed(pipelineRepository, itemRepository, aiService, params.Config.AI.Models.Embed),
		billing.RegisterRequeue(billingService), billing.RegisterMonthlyReset(billingService),
		resurface.RegisterReminder(reminder), resurface.RegisterDigestTick(digestTick), resurface.RegisterWeeklyDigest(weeklyDigest),
		imports.Register(params, importRepository, collectionRepository, queue, registry, store),
		fetcher.RegisterFetch(fetch), fetcher.RegisterSweep(sweep),
		telegram.RegisterReady(params, itemRepository, telegramService, searchService),
	}
}

func providePeriodic() []*river.PeriodicJob {
	return slices.Concat([]*river.PeriodicJob{ops.PeriodicJob(), resurface.DigestPeriodicJob()}, billing.PeriodicJobs(), imports.PeriodicJobs(), fetcher.PeriodicJobs())
}

func provideBackground(telegramService telegram.TelegramService) []app.Background {
	return []app.Background{telegramService}
}

func stopTimeout(mode string) time.Duration {
	if mode == config.ModeWorker {
		return 115 * time.Second
	}

	return 10 * time.Second
}

const migrateTimeout = 5 * time.Minute

func runMigrate(logger *zap.Logger) error {
	cfg, err := config.New()
	if err != nil {
		return err
	}

	if err := cfg.Check(config.ModeMigrate); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), migrateTimeout)
	defer cancel()

	return db.Migrate(ctx, cfg.Database.MigrateURL, cfg.Database.AppRWPassword, logger)
}

func runOpenAPI() error {
	files, err := api.Spec()
	if err != nil {
		return err
	}

	out := map[string][]byte{
		filepath.Join("..", "api", "openapi.yaml"):                  files.OpenAPI,
		filepath.Join("..", "api", "schemas", "saved-post.v1.json"): files.SavedPost,
	}

	for path, data := range out {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
		}

		if err := os.WriteFile(path, data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}
