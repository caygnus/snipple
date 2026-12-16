package repository

import (
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/domain/ask"
	"github.com/omkar273/snipple/server/internal/domain/auth"
	"github.com/omkar273/snipple/server/internal/domain/billing"
	"github.com/omkar273/snipple/server/internal/domain/collections"
	"github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/fetcher"
	"github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/domain/public"
	"github.com/omkar273/snipple/server/internal/domain/quota"
	"github.com/omkar273/snipple/server/internal/domain/resurface"
	"github.com/omkar273/snipple/server/internal/domain/search"
	"github.com/omkar273/snipple/server/internal/domain/telegram"
	accountpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/account"
	aipostgres "github.com/omkar273/snipple/server/internal/repository/postgres/ai"
	askpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/ask"
	authpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/auth"
	billingpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/billing"
	collectionspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/collections"
	exportpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/export"
	fetcherpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/fetcher"
	importspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/imports"
	itemspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/jobqueue"
	pipelinepostgres "github.com/omkar273/snipple/server/internal/repository/postgres/pipeline"
	publicpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/public"
	quotapostgres "github.com/omkar273/snipple/server/internal/repository/postgres/quota"
	resurfacepostgres "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	searchpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/search"
	telegrampostgres "github.com/omkar273/snipple/server/internal/repository/postgres/telegram"
	aigw "github.com/omkar273/snipple/server/pkg/ai"
)

type Params struct {
	Pool *pgxpool.Pool
}

func NewParams(pool *pgxpool.Pool) Params { return Params{Pool: pool} }

func NewAccountRepository(p Params) account.Repository { return accountpostgres.New(p.Pool) }

func NewAskRepository(p Params) ask.Repository { return askpostgres.New(p.Pool) }

func NewAuthRepository(p Params) auth.Repository { return authpostgres.New(p.Pool) }

func NewCollectionRepository(p Params) collections.Repository { return collectionspostgres.New(p.Pool) }

func NewExportRepository(p Params) export.Repository { return exportpostgres.New(p.Pool) }

func NewFetchRepository(p Params) fetcher.Repository { return fetcherpostgres.New(p.Pool) }

func NewImportRepository(p Params) imports.Repository { return importspostgres.New(p.Pool) }

func NewBillingRepository(p Params) billing.Repository { return billingpostgres.New(p.Pool) }

func NewQuotaRepository(p Params) quota.Repository { return quotapostgres.New(p.Pool) }

func NewSpendStore(p Params) aigw.SpendStore { return aipostgres.NewSpend(p.Pool) }

func NewPipelineRepository(p Params) pipeline.Repository { return pipelinepostgres.New(p.Pool) }

func NewItemRepository(p Params) items.Repository { return itemspostgres.New(p.Pool) }

func NewPublicRepository(p Params) public.Repository { return publicpostgres.New(p.Pool) }

func NewReminderRepository(p Params) resurface.ReminderRepository {
	return resurfacepostgres.NewReminders(p.Pool)
}

func NewDeviceRepository(p Params) resurface.DeviceRepository {
	return resurfacepostgres.NewDevices(p.Pool)
}

func NewDigestRepository(p Params) resurface.DigestRepository {
	return resurfacepostgres.NewDigests(p.Pool)
}

func NewTelegramRepository(p Params) telegram.Repository { return telegrampostgres.New(p.Pool) }

func NewSearchRepository(p Params) search.Repository { return searchpostgres.New(p.Pool) }

func NewJobQueue(p Params, riverClient *river.Client[pgx.Tx]) ports.JobQueue {
	return jobqueue.New(p.Pool, riverClient)
}
