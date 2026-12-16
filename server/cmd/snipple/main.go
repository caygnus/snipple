package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	"github.com/omkar273/snipple/server/internal/auth"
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

var serverModes = map[string]fx.Option{
	config.ModeAPI:     fx.Options(fx.Invoke(app.StartHTTPServer), fx.StopTimeout(10*time.Second)),
	config.ModeWorker:  fx.Options(fx.Invoke(app.StartWorker), fx.StopTimeout(115*time.Second)),
	config.ModeFetcher: fx.Options(fx.Invoke(fetcher.StartServer), fx.StopTimeout(10*time.Second)),
}

func main() {
	modes := append(slices.Sorted(maps.Keys(serverModes)), config.ModeMigrate, config.ModeOpenAPI)
	if len(os.Args) != 2 || !slices.Contains(modes, os.Args[1]) {
		fmt.Fprintf(os.Stderr, "usage: snipple <%s>\n", strings.Join(modes, "|"))
		os.Exit(2)
	}

	mode := os.Args[1]

	logConfig := zap.NewProductionConfig()
	logConfig.OutputPaths = []string{"stdout"}

	logger, err := logConfig.Build()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logger_failed", err)
		os.Exit(1)
	}

	switch mode {
	case config.ModeOpenAPI:
		err = writeOpenAPI()
	case config.ModeMigrate:
		err = migrate(logger)
	default:
		err = serve(mode, logger)
	}

	if err != nil {
		logger.Error("process_crashed", zap.String("mode", mode), zap.Error(err))
	}

	_ = logger.Sync()

	if err != nil {
		os.Exit(1)
	}
}

func serve(mode string, logger *zap.Logger) error {
	cfg, err := config.New()
	if err != nil {
		return err
	}

	if err := cfg.Check(mode); err != nil {
		return err
	}

	application := fx.New(fx.NopLogger, fx.Supply(cfg, logger), providers(), serverModes[mode])

	startCtx, cancelStart := context.WithTimeout(context.Background(), application.StartTimeout())
	defer cancelStart()

	if err := application.Start(startCtx); err != nil {
		return dig.RootCause(err)
	}

	<-application.Done()

	stopCtx, cancelStop := context.WithTimeout(context.Background(), application.StopTimeout())
	defer cancelStop()

	if err := application.Stop(stopCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	return nil
}

func providers() fx.Option { //nolint:funlen // the one list of everything the server builds
	return fx.Options(
		fx.Module("infrastructure", fx.Provide(
			app.NewPool,
			app.NewInsertClient,
			app.NewUsageOptOut,
			app.NewAnalytics,
			auth.NewVerifier,
		)),

		fx.Module("block configs", fx.Provide(
			auth.JWTConfig,
			ai.GatewayConfig,
			billing.PaymentsConfig,
			fetcher.FetchConfig,
			fetcher.NewHTTPClient,
			mcptools.GatewayConfig,
			resurface.FCMConfig,
			func(cfg *config.Configuration) media.Config { return media.Config{Dir: cfg.Media.Dir} },
			func(cfg *config.Configuration) resend.Config { return resend.Config{APIKey: cfg.Waitlist.ResendAPIKey} },
			func(cfg *config.Configuration) sources.Config {
				return sources.Config{YouTubeAPIKey: cfg.YouTube.APIKey}
			},
			func(cfg *config.Configuration) tgnotify.Config { return tgnotify.Config{Token: cfg.Telegram.BotToken} },
		)),

		aigateway.Module(),
		authjwt.Module(),
		builtin.Module(),
		fcm.Module(),
		fetchclient.Module(),
		mcpgw.Module(),
		media.Module(),
		payments.Module(),
		resend.Module(),
		tgnotify.Module(),

		fx.Module("repositories", fx.Provide(
			repository.NewParams,
			repository.NewAccountRepository,
			repository.NewAskRepository,
			repository.NewAuthRepository,
			repository.NewBillingRepository,
			repository.NewCollectionRepository,
			repository.NewDeviceRepository,
			repository.NewDigestRepository,
			repository.NewExportRepository,
			repository.NewFetchRepository,
			repository.NewImportRepository,
			repository.NewItemRepository,
			repository.NewJobQueue,
			repository.NewPipelineRepository,
			repository.NewPublicRepository,
			repository.NewQuotaRepository,
			repository.NewReminderRepository,
			repository.NewSearchRepository,
			repository.NewSpendStore,
			repository.NewTelegramRepository,
		)),

		fx.Module("services", fx.Provide(
			service.NewParams,
			account.NewAccountService,
			ai.NewAIService,
			ask.NewAskService,
			fx.Annotate(billing.NewBillingService, fx.As(fx.Self()), fx.As(new(ports.BillingService))),
			collections.NewCollectionService,
			export.NewExportService,
			imports.NewImportService,
			fx.Annotate(items.NewItemService, fx.As(fx.Self()), fx.As(new(ports.ItemService))),
			mcptools.NewTools,
			fx.Annotate(quota.NewQuotaService, fx.As(fx.Self()), fx.As(new(ports.QuotaService))),
			resurface.NewResurfaceService,
			search.NewSearchService,
			fx.Annotate(telegram.NewTelegramService, fx.As(fx.Self()), fx.As(new(ports.TelegramService))),
			waitlist.NewWaitlistService,
		)),

		fx.Module("workers", fx.Provide(
			fetcher.NewFetchWorker,
			fetcher.NewSweepWorker,
			resurface.NewDigestTickWorker,
			resurface.NewReminderWorker,
			resurface.NewWeeklyDigestWorker,
			provideWorkers,
			providePeriodic,
			provideBackground,
		)),

		fx.Module("http", fx.Provide(
			provideHandlers,
			provideRoutes,
			provideRiverDashboard,
		)),
	)
}

func provideHandlers(
	cfg *config.Configuration,
	accountService account.AccountService,
	askService ask.AskService,
	billingService billing.BillingService,
	collectionService collections.CollectionService,
	exportService export.ExportService,
	importService imports.ImportService,
	itemService items.ItemService,
	resurfaceService resurface.ResurfaceService,
	searchService ports.SearchService,
	telegramService telegram.TelegramService,
	waitlistService waitlist.WaitlistService,
) []api.Handlers {
	return []api.Handlers{
		accountapi.Handlers(accountService, cfg),
		askapi.Handlers(askService),
		billingapi.Handlers(billingService),
		collectionsapi.Handlers(collectionService),
		exportapi.Handlers(exportService),
		importsapi.Handlers(importService),
		itemsapi.Handlers(itemService),
		resurfaceapi.Handlers(resurfaceService),
		searchapi.Handlers(searchService),
		telegramapi.Handlers(telegramService),
		waitlistapi.Handlers(waitlistService),
	}
}

const riverDashboardPrefix = "/admin/river"

func provideRoutes(
	cfg *config.Configuration,
	logger *zap.Logger,
	mcpGateway *mcpgw.Gateway,
	publicRepository domainpublic.Repository,
	importService imports.ImportService,
	riverDashboard http.Handler,
) []app.Route {
	return []app.Route{
		{Pattern: "GET /.well-known/assetlinks.json", Handler: account.AssetLinks(cfg)},
		{Pattern: "GET /.well-known/oauth-protected-resource", Handler: mcpGateway.MetadataHandler()},
		{Pattern: "GET /.well-known/oauth-protected-resource/mcp", Handler: mcpGateway.MetadataHandler()},
		{Pattern: "/mcp", Handler: mcpGateway.Handler()},
		{Pattern: "GET /c/{slug}", Handler: public.NewHandler(publicRepository, logger)},
		{Pattern: "GET /platform-icons/{slug}", Handler: importService.IconHandler()},
		{Pattern: riverDashboardPrefix + "/", Handler: riverDashboard},
	}
}

func provideRiverDashboard(lc fx.Lifecycle, cfg *config.Configuration, riverClient *river.Client[pgx.Tx], logger *zap.Logger) (http.Handler, error) {
	if cfg.Admin.Password == "" {
		return http.NotFoundHandler(), nil
	}

	dashboard, err := riverui.NewHandler(&riverui.HandlerOpts{
		Endpoints: riverui.NewEndpoints(riverClient, nil),
		Logger:    slog.New(zapslog.NewHandler(logger.Core())),
		Prefix:    riverDashboardPrefix,
	})
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{OnStart: dashboard.Start})

	return admin.BasicAuth(dashboard, cfg.Admin.Password), nil
}

func provideWorkers(
	params service.Params,
	queue ports.JobQueue,
	registry *sources.Registry,
	store *media.Store,
	spend aigateway.SpendStore,
	alerts *tgnotify.Sender,
	collectionRepository domaincollections.Repository,
	importRepository domainimports.Repository,
	itemRepository domainitems.Repository,
	pipelineRepository domainpipeline.Repository,
	aiService ports.AIService,
	billingService billing.BillingService,
	quotaService quota.QuotaService,
	searchService ports.SearchService,
	telegramService telegram.TelegramService,
	fetch *fetcher.FetchWorker,
	sweep *fetcher.MediaSweepWorker,
	digestTick *resurface.DigestTickWorker,
	reminder *resurface.SendReminderWorker,
	weeklyDigest *resurface.WeeklyDigestWorker,
) []app.WorkerReg {
	return []app.WorkerReg{
		billing.RegisterMonthlyReset(billingService),
		billing.RegisterRequeue(billingService),
		fetcher.RegisterFetch(fetch),
		fetcher.RegisterSweep(sweep),
		imports.Register(params, importRepository, collectionRepository, queue, registry, store),
		items.RegisterDeepen(params.Pool, itemRepository, queue, registry),
		ops.Register(params, queue, spend, alerts),
		pipeline.Register(params, pipelineRepository, itemRepository, collectionRepository, queue, aiService, quotaService, store, registry),
		pipeline.RegisterReembed(pipelineRepository, itemRepository, aiService, params.Config.AI.Models.Embed),
		resurface.RegisterDigestTick(digestTick),
		resurface.RegisterReminder(reminder),
		resurface.RegisterWeeklyDigest(weeklyDigest),
		telegram.RegisterReady(params, itemRepository, telegramService, searchService),
	}
}

func providePeriodic() []*river.PeriodicJob {
	return slices.Concat(
		billing.PeriodicJobs(),
		fetcher.PeriodicJobs(),
		imports.PeriodicJobs(),
		[]*river.PeriodicJob{ops.PeriodicJob(), resurface.DigestPeriodicJob()},
	)
}

func provideBackground(telegramService telegram.TelegramService) []app.Background {
	return []app.Background{telegramService}
}

func migrate(logger *zap.Logger) error {
	cfg, err := config.New()
	if err != nil {
		return err
	}

	if err := cfg.Check(config.ModeMigrate); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	return db.Migrate(ctx, cfg.Database.MigrateURL, cfg.Database.AppRWPassword, logger)
}

func writeOpenAPI() error {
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
