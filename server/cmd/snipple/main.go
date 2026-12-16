package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
	"riverqueue.com/riverui"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/app"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	domaincollections "github.com/omkar273/snipple/server/internal/domain/collections"
	domainimports "github.com/omkar273/snipple/server/internal/domain/imports"
	domainitems "github.com/omkar273/snipple/server/internal/domain/items"
	domainpipeline "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domainpublic "github.com/omkar273/snipple/server/internal/domain/public"
	"github.com/omkar273/snipple/server/internal/logger"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/account"
	"github.com/omkar273/snipple/server/internal/service/admin"
	"github.com/omkar273/snipple/server/internal/service/ai"
	"github.com/omkar273/snipple/server/internal/service/ask"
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
	aigateway "github.com/omkar273/snipple/server/pkg/ai"
	"github.com/omkar273/snipple/server/pkg/authjwt"
	fetchclient "github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/mcpgw"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

const stopTimeout = 115 * time.Second

func main() {
	time.Local = time.UTC

	fx.New(options()...).Run()
}

func options() []fx.Option { //nolint:funlen // the one list of everything the server builds
	var opts []fx.Option

	opts = append(opts, fx.WithLogger(logger.NewStartupLogger))

	opts = append(opts, fx.Provide(
		config.NewValidated,
		logger.NewLogger,
		app.NewPool,
		app.NewInsertClient,
		app.NewUsageOptOut,
		app.NewAnalytics,
		auth.NewVerifier,
	))

	opts = append(opts, fx.Provide(
		auth.JWTConfig,
		ai.GatewayConfig,
		fetcher.FetchConfig,
		fetcher.NewHTTPClient,
		mcptools.GatewayConfig,
		resurface.FCMConfig,
		func(cfg *config.Configuration) media.Config { return media.Config{Dir: cfg.Media.Dir} },
		func(cfg *config.Configuration) sources.Config {
			return sources.Config{YouTubeAPIKey: cfg.YouTube.APIKey}
		},
		func(cfg *config.Configuration) tgnotify.Config { return tgnotify.Config{Token: cfg.Telegram.BotToken} },
	))

	opts = append(opts,
		aigateway.Module(),
		authjwt.Module(),
		builtin.Module(),
		fcm.Module(),
		fetchclient.Module(),
		mcpgw.Module(),
		media.Module(),
		tgnotify.Module(),
	)

	opts = append(opts, fx.Provide(
		repository.NewParams,
		repository.NewAccountRepository,
		repository.NewAskRepository,
		repository.NewAuthRepository,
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
	))

	opts = append(opts, fx.Provide(
		service.NewParams,
		account.NewAccountService,
		ai.NewAIService,
		ask.NewAskService,
		collections.NewCollectionService,
		export.NewExportService,
		imports.NewImportService,
		fx.Annotate(items.NewItemService, fx.As(fx.Self()), fx.As(new(ports.ItemService))),
		mcptools.NewTools,
		fx.Annotate(quota.NewQuotaService, fx.As(fx.Self()), fx.As(new(ports.QuotaService))),
		resurface.NewResurfaceService,
		search.NewSearchService,
		fx.Annotate(telegram.NewTelegramService, fx.As(fx.Self()), fx.As(new(ports.TelegramService))),
	))

	opts = append(opts, fx.Provide(
		fetcher.NewFetchWorker,
		fetcher.NewSweepWorker,
		resurface.NewDigestTickWorker,
		resurface.NewReminderWorker,
		resurface.NewWeeklyDigestWorker,
		provideWorkers,
		providePeriodic,
		provideBackground,
	))

	opts = append(opts,
		fx.Provide(
			provideRiverDashboard,
			provideHandlers,
			api.NewRouter,
		),
		fx.Invoke(startServer),
	)

	opts = append(opts, fx.StopTimeout(stopTimeout))

	return opts
}

func startServer(
	lc fx.Lifecycle,
	cfg *config.Configuration,
	router *api.Router,
	verifier *authjwt.Verifier,
	pool *pgxpool.Pool,
	registrations []app.WorkerReg,
	periodic []*river.PeriodicJob,
	background []app.Background,
	analyticsClient *analytics.Client,
	logger *zap.Logger,
) error {
	switch cfg.Deployment.Mode {
	case config.ModeLocal:
		if err := app.StartWorker(lc, pool, analyticsClient, logger, registrations, periodic, background); err != nil {
			return err
		}

		app.StartAPIServer(lc, router, verifier, cfg, logger)
	case config.ModeAPI:
		app.StartAPIServer(lc, router, verifier, cfg, logger)
	case config.ModeWorker:
		if err := app.StartWorker(lc, pool, analyticsClient, logger, registrations, periodic, background); err != nil {
			return err
		}
	default:
		return fmt.Errorf("%w: %q", config.ErrUnknownMode, cfg.Deployment.Mode)
	}

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			logger.Info("process_started",
				zap.String("mode", string(cfg.Deployment.Mode)),
				zap.Bool("ai", cfg.AI.Enabled),
				zap.Bool("posthog", cfg.PostHog.Enabled),
				zap.Bool("push", cfg.PushEnabled()),
				zap.Bool("telegram", cfg.Telegram.BotToken != ""),
			)

			return nil
		},
		OnStop: func(context.Context) error {
			logger.Info("process_stopping", zap.String("mode", string(cfg.Deployment.Mode)))

			return nil
		},
	})

	return nil
}

func provideHandlers(
	cfg *config.Configuration,
	logger *zap.Logger,
	accountService account.AccountService,
	askService ask.AskService,
	collectionService collections.CollectionService,
	exportService export.ExportService,
	importService imports.ImportService,
	itemService items.ItemService,
	resurfaceService resurface.ResurfaceService,
	searchService ports.SearchService,
	telegramService telegram.TelegramService,
	mcpGateway *mcpgw.Gateway,
	publicRepository domainpublic.Repository,
	riverDashboard http.Handler,
) api.Handlers {
	return api.Handlers{
		Account:        v1.NewAccountHandler(accountService, cfg),
		Ask:            v1.NewAskHandler(askService),
		Collections:    v1.NewCollectionHandler(collectionService),
		Export:         v1.NewExportHandler(exportService),
		Imports:        v1.NewImportHandler(importService),
		Items:          v1.NewItemHandler(itemService),
		Resurface:      v1.NewResurfaceHandler(resurfaceService),
		Search:         v1.NewSearchHandler(searchService),
		Telegram:       v1.NewTelegramHandler(telegramService),
		MCP:            mcpGateway,
		AssetLinks:     account.AssetLinks(cfg),
		PlatformIcons:  importService.IconHandler(),
		PublicPage:     public.NewHandler(publicRepository, logger),
		RiverDashboard: riverDashboard,
	}
}

func provideRiverDashboard(lc fx.Lifecycle, cfg *config.Configuration, riverClient *river.Client[pgx.Tx], logger *zap.Logger) (http.Handler, error) {
	if cfg.Admin.Password == "" {
		return http.NotFoundHandler(), nil
	}

	dashboard, err := riverui.NewHandler(&riverui.HandlerOpts{
		Endpoints: riverui.NewEndpoints(riverClient, nil),
		Logger:    slog.New(zapslog.NewHandler(logger.Core())),
		Prefix:    api.RiverDashboardPath,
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
		fetcher.RegisterFetch(fetch),
		fetcher.RegisterSweep(sweep),
		imports.Register(params, importRepository, collectionRepository, queue, registry, store),
		items.RegisterDeepen(params.Pool, itemRepository, queue, registry),
		ops.Register(params, queue, spend, alerts),
		pipeline.Register(params, pipelineRepository, itemRepository, collectionRepository, queue, aiService, quotaService, store, registry),
		pipeline.RegisterReembed(pipelineRepository, itemRepository, aiService, params.Config.AI.Models.Embed),
		quota.RegisterMonthlyReset(quotaService),
		resurface.RegisterDigestTick(digestTick),
		resurface.RegisterReminder(reminder),
		resurface.RegisterWeeklyDigest(weeklyDigest),
		telegram.RegisterReady(params, itemRepository, telegramService, searchService),
	}
}

func providePeriodic() []*river.PeriodicJob {
	return slices.Concat(
		fetcher.PeriodicJobs(),
		imports.PeriodicJobs(),
		[]*river.PeriodicJob{ops.PeriodicJob(), quota.PeriodicJob(), resurface.DigestPeriodicJob()},
	)
}

func provideBackground(telegramService telegram.TelegramService) []app.Background {
	return []app.Background{telegramService}
}
