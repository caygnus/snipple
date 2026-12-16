package items

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/collections"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const relatedN = 3

type ItemService interface {
	ports.ItemService
	Create(ctx context.Context, req dto.CreateItemRequest) (*domain.Card, *ports.SaveResult, error)
	Upload(ctx context.Context, form *dto.UploadItemForm) (*domain.Card, *ports.SaveResult, error)
	List(ctx context.Context, f domain.ListFilter) (*types.Page[domain.Card], error)
	Get(ctx context.Context, id string) (*domain.Detail, error)
	Update(ctx context.Context, req dto.UpdateItemRequest) (*domain.Card, error)
	Delete(ctx context.Context, id string) error
	Open(ctx context.Context, id string) (card *domain.Card, deepening bool, err error)
	Transcribe(ctx context.Context, req dto.TranscribeItemsRequest) (queued, skipped int, err error)
	Bulk(ctx context.Context, req dto.BulkItemsRequest) (*BulkResult, error)
}

type itemService struct {
	pool      *pgxpool.Pool
	repo      domain.Repository
	folders   collections.Repository
	reminders resurface.ReminderRepository
	queue     ports.JobQueue
	registry  *sources.Registry
	store     *media.Store
	search    ports.SearchService
	analytics *analytics.Client
	logger    *zap.Logger
	limiter   *limiter
}

func NewItemService(
	p service.Params, repo domain.Repository, folders collections.Repository, reminders resurface.ReminderRepository, queue ports.JobQueue,
	registry *sources.Registry, store *media.Store, search ports.SearchService,
) ItemService {
	return &itemService{
		pool: p.Pool, repo: repo, folders: folders, reminders: reminders, queue: queue, registry: registry, store: store, search: search,
		analytics: p.Analytics, logger: p.Logger,
		limiter: newLimiter(p.Config.Server.RateLimitItemsPerMinute),
	}
}

func (s *itemService) List(ctx context.Context, f domain.ListFilter) (*types.Page[domain.Card], error) {
	return s.repo.List(ctx, f)
}

func (s *itemService) Get(ctx context.Context, id string) (*domain.Detail, error) {
	d, err := s.repo.Detail(ctx, id)
	if err != nil {
		return nil, err
	}

	d.Related, err = s.search.Related(ctx, id, relatedN)
	if err != nil {
		return nil, err
	}

	return d, nil
}

func (s *itemService) Update(ctx context.Context, req dto.UpdateItemRequest) (*domain.Card, error) {
	id := string(req.ID)

	var card *domain.Card

	err := db.WithGroupTx(ctx, s.pool, func(ctx context.Context) (err error) {
		card, err = s.repo.Update(ctx, id, domain.Changes{Note: &req.Note})
		if err != nil {
			return err
		}

		searchable, err := s.repo.HasEmbedding(ctx, id)
		if err != nil || !searchable {
			return err
		}

		return s.queue.Insert(ctx, jobs.Reembed{UserID: types.UserID(ctx), ItemIDs: []string{id}}, nil)
	})
	if err != nil {
		return nil, err
	}

	return card, nil
}

func (s *itemService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	if err := s.store.Delete("items/" + id + "/"); err != nil {
		s.logger.Warn("delete_media_failed", zap.String("item_id", id), zap.Error(err))
	}

	return nil
}

func (s *itemService) Open(ctx context.Context, id string) (card *domain.Card, deepening bool, err error) {
	err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) (err error) {
		card, err = s.repo.Update(ctx, id, domain.Changes{OpenedAt: new(time.Now())})
		if err != nil {
			return err
		}

		deepening = deepenable(s.registry, domain.DeepenTarget{ID: card.ID, Platform: card.Platform, Depth: card.Depth, Status: card.Status})
		if !deepening {
			return nil
		}

		return s.queue.Insert(ctx, jobs.DeepenItem{UserID: types.UserID(ctx), ItemID: id}, nil)
	})
	if err != nil {
		return nil, false, err
	}

	return card, deepening, nil
}

func (s *itemService) Transcribe(ctx context.Context, req dto.TranscribeItemsRequest) (queued, skipped int, err error) {
	userID, ids := types.UserID(ctx), lo.Uniq(dto.ItemIDStrings(req.ItemIDs))

	err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) error {
		targets, err := s.repo.LockDeepenTargets(ctx, ids)
		if err != nil {
			return err
		}

		queued, err = s.queue.InsertMany(ctx, lo.FilterMap(targets, func(t domain.DeepenTarget, _ int) (river.InsertManyParams, bool) {
			return river.InsertManyParams{Args: jobs.DeepenItem{UserID: userID, ItemID: t.ID}}, deepenable(s.registry, t)
		}))

		return err
	})

	return queued, len(ids) - queued, err
}

var deepenStatuses = []string{"ready", "failed", "needs_retry"}

func deepenable(reg *sources.Registry, t domain.DeepenTarget) bool {
	a, known := reg.Lookup(t.Platform)

	return t.Depth == "text" && known && a.Info().HasMedia && lo.Contains(deepenStatuses, t.Status)
}

var errItemGone = errors.New("item missing or archived")

type deepenWorker struct {
	river.WorkerDefaults[jobs.DeepenItem]

	pool     *pgxpool.Pool
	repo     domain.Repository
	queue    ports.JobQueue
	registry *sources.Registry
}

func RegisterDeepen(pool *pgxpool.Pool, repo domain.Repository, queue ports.JobQueue, registry *sources.Registry) func(*river.Workers) {
	w := &deepenWorker{pool: pool, repo: repo, queue: queue, registry: registry}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *deepenWorker) Work(ctx context.Context, job *river.Job[jobs.DeepenItem]) error {
	a := job.Args

	return db.WithGroupTx(types.WithUserID(ctx, a.UserID), w.pool, func(ctx context.Context) error {
		targets, err := w.repo.LockDeepenTargets(ctx, []string{a.ItemID})
		if err != nil {
			return err
		}

		t, found := lo.First(targets)
		switch {
		case !found:
			return river.JobCancel(errItemGone)
		case !deepenable(w.registry, t):
			return nil
		}

		if _, err := w.repo.Update(ctx, t.ID, domain.Changes{Status: new(statusQueued), Error: new("")}); err != nil {
			return err
		}

		return w.queue.Insert(ctx, jobs.FetchItem{UserID: a.UserID, ItemIDs: []string{t.ID}, Want: "media", Live: true}, nil)
	})
}

const day = 24 * time.Hour

type BulkResult struct {
	Done        int
	ReminderIDs []string
}

func (s *itemService) Bulk(ctx context.Context, req dto.BulkItemsRequest) (*BulkResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	res := BulkResult{ReminderIDs: []string{}}
	ids := lo.Uniq(dto.ItemIDStrings(req.ItemIDs))

	var (
		changed []string
		err     error
	)

	switch req.Action {
	case domain.BulkArchive:
		changed, err = s.repo.UpdateMany(ctx, ids, domain.Changes{RecordStatus: new(types.RecordArchived)})
		res.Done = len(changed)
	case domain.BulkRestore:
		changed, err = s.repo.UpdateMany(ctx, ids, domain.Changes{
			Only: types.Only{RecordStatuses: []types.RecordStatus{types.RecordArchived}}, RecordStatus: new(types.RecordActive),
		})
		res.Done = len(changed)
	case domain.BulkRemind:
		res.ReminderIDs, err = s.remind(ctx, ids, time.Now().Add(time.Duration(*req.Days)*day))
		res.Done = len(res.ReminderIDs)
	case domain.BulkMove:
		res.Done, err = s.folders.AddItems(ctx, string(req.CollectionID), ids)
	default:
		err = ierr.New(ierr.CodeUnprocessable, "unknown action")
	}

	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (s *itemService) remind(ctx context.Context, ids []string, due time.Time) (reminderIDs []string, err error) {
	err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) (err error) {
		reminderIDs, err = s.reminders.CreateMany(ctx, ids, due)
		if err != nil {
			return err
		}

		_, err = s.queue.InsertMany(ctx, lo.Map(reminderIDs, func(id string, _ int) river.InsertManyParams {
			return river.InsertManyParams{
				Args:       jobs.SendReminder{UserID: types.UserID(ctx), ReminderID: id},
				InsertOpts: &river.InsertOpts{ScheduledAt: due},
			}
		}))

		return err
	})

	return reminderIDs, err
}
