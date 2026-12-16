package items

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	defaultPage = 30
	maxPage     = 100
	relatedN    = 3
)

type ItemService interface {
	ports.ItemService
	Create(ctx context.Context, userID uuid.UUID, req CreateInput) (*domain.Card, *ports.SaveResult, error)
	Upload(ctx context.Context, userID uuid.UUID, in UploadInput) (*domain.Card, *ports.SaveResult, error)
	List(ctx context.Context, userID uuid.UUID, f domain.ListFilter, cursor string) (*Page, error)
	Get(ctx context.Context, userID uuid.UUID, id string) (*domain.Detail, error)
	UpdateNote(ctx context.Context, userID uuid.UUID, id, note string) (*domain.Card, error)
	Delete(ctx context.Context, userID uuid.UUID, id string) error
	Open(ctx context.Context, userID uuid.UUID, id string) (card *domain.Card, deepening bool, err error)
	Transcribe(ctx context.Context, userID uuid.UUID, ids []string) (queued, skipped int, err error)
	Bulk(ctx context.Context, userID uuid.UUID, in BulkInput) (*BulkResult, error)
}

type itemService struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	registry    *sources.Registry
	store       *media.Store
	search      ports.SearchService
	analytics   *analytics.Client
	logger      *zap.Logger
	limiter     *limiter
}

func NewItemService(p service.Params, riverClient *river.Client[pgx.Tx], registry *sources.Registry, store *media.Store, search ports.SearchService) ItemService {
	return &itemService{
		pool: p.Pool, riverClient: riverClient, registry: registry, store: store, search: search, analytics: p.Analytics, logger: p.Logger,
		limiter: newLimiter(p.Config.Server.RateLimitItemsPerMinute),
	}
}

type Page struct {
	Items      []domain.Card
	NextCursor string
}

func (s *itemService) List(ctx context.Context, userID uuid.UUID, f domain.ListFilter, cursor string) (*Page, error) {
	if cursor != "" {
		after, err := decodeCursor(cursor)
		if err != nil {
			return nil, ierr.Wrap(err, ierr.CodeBadCursor, "cursor is not a next_cursor from this list")
		}

		f.After = &after
	}

	limit := lo.Clamp(lo.Ternary(f.Limit > 0, f.Limit, defaultPage), 1, maxPage)
	f.Limit = limit + 1
	page := Page{Items: []domain.Card{}}

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		keys, err := repo.ListItemIDs(ctx, tx, userID, f)
		if err != nil {
			return err
		}

		if len(keys) > limit {
			keys = keys[:limit]
			page.NextCursor = encodeCursor(keys[limit-1])
		}

		page.Items, err = repo.Cards(ctx, tx, lo.Map(keys, func(k domain.Cursor, _ int) string { return k.ID }))

		return err
	})
	if err != nil {
		return nil, err
	}

	return &page, nil
}

func encodeCursor(c domain.Cursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.SavedAt.Format(time.RFC3339Nano) + "|" + c.ID))
}

var errBadCursor = errors.New("malformed cursor")

func decodeCursor(s string) (domain.Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return domain.Cursor{}, err
	}

	at, id, ok := strings.Cut(string(raw), "|")
	if !ok || id == "" {
		return domain.Cursor{}, errBadCursor
	}

	savedAt, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return domain.Cursor{}, err
	}

	return domain.Cursor{SavedAt: savedAt, ID: id}, nil
}

func (s *itemService) Get(ctx context.Context, userID uuid.UUID, id string) (*domain.Detail, error) {
	var d *domain.Detail

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		card, err := oneCard(ctx, tx, id)
		if err != nil {
			return err
		}

		d, err = repo.Detail(ctx, tx, *card)

		return err
	})
	if err != nil {
		return nil, err
	}

	d.Related, err = s.search.Related(ctx, userID, id, relatedN)
	if err != nil {
		return nil, err
	}

	return d, nil
}

func (s *itemService) UpdateNote(ctx context.Context, userID uuid.UUID, id, note string) (*domain.Card, error) {
	var card *domain.Card

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		hasEmbedding, err := repo.UpdateNote(ctx, tx, id, note)
		if err != nil {
			return notFound(err)
		}

		if hasEmbedding {
			if _, err := s.riverClient.InsertTx(ctx, tx, jobs.Reembed{UserID: userID, ItemIDs: []string{id}}, nil); err != nil {
				return err
			}
		}

		card, err = oneCard(ctx, tx, id)

		return err
	})

	return card, err
}

func (s *itemService) Delete(ctx context.Context, userID uuid.UUID, id string) error {
	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		archived, err := repo.ArchiveItem(ctx, tx, id)
		if err == nil && !archived {
			err = errNotFound()
		}

		return err
	})
	if err != nil {
		return err
	}

	if err := s.store.Delete("items/" + id + "/"); err != nil {
		s.logger.Warn("delete_media_failed", zap.String("item_id", id), zap.Error(err))
	}

	return nil
}

func (s *itemService) Open(ctx context.Context, userID uuid.UUID, id string) (card *domain.Card, deepening bool, err error) {
	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		target, err := repo.OpenItem(ctx, tx, id)
		if err != nil {
			return notFound(err)
		}

		if deepening = deepenable(s.registry, *target); deepening {
			if _, err := s.riverClient.InsertTx(ctx, tx, jobs.DeepenItem{UserID: userID, ItemID: id}, nil); err != nil {
				return err
			}
		}

		card, err = oneCard(ctx, tx, id)

		return err
	})

	return card, deepening, err
}

func (s *itemService) Transcribe(ctx context.Context, userID uuid.UUID, ids []string) (queued, skipped int, err error) {
	ids = lo.Uniq(ids)

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		targets, err := repo.LockDeepenTargets(ctx, tx, userID, ids)
		if err != nil {
			return err
		}

		params := lo.FilterMap(targets, func(t domain.DeepenTarget, _ int) (river.InsertManyParams, bool) {
			return river.InsertManyParams{Args: jobs.DeepenItem{UserID: userID, ItemID: t.ID}}, deepenable(s.registry, t)
		})
		if len(params) == 0 {
			return nil
		}

		res, err := s.riverClient.InsertManyTx(ctx, tx, params)
		queued = lo.CountBy(res, func(r *rivertype.JobInsertResult) bool { return !r.UniqueSkippedAsDuplicate })

		return err
	})

	return queued, len(ids) - queued, err
}

func oneCard(ctx context.Context, tx pgx.Tx, id string) (*domain.Card, error) {
	cards, err := repo.Cards(ctx, tx, []string{id})
	if err != nil {
		return nil, err
	}

	card, ok := lo.First(cards)
	if !ok {
		return nil, errNotFound()
	}

	return &card, nil
}

func errNotFound() error { return ierr.New(ierr.CodeNotFound, "item not found") }

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotFound()
	}

	return err
}

var deepenStatuses = []string{"ready", "failed", "needs_retry"} //nolint:gochecknoglobals // the closed set of statuses an open may deepen

func deepenable(reg *sources.Registry, t domain.DeepenTarget) bool {
	a, known := reg.Lookup(t.Platform)

	return t.Depth == "text" && known && a.Info().HasMedia && lo.Contains(deepenStatuses, t.Status)
}

var errItemGone = errors.New("item missing or archived")

type deepenWorker struct {
	river.WorkerDefaults[jobs.DeepenItem]

	pool     *pgxpool.Pool
	registry *sources.Registry
}

func RegisterDeepen(pool *pgxpool.Pool, reg *sources.Registry) func(*river.Workers) {
	w := &deepenWorker{pool: pool, registry: reg}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *deepenWorker) Work(ctx context.Context, job *river.Job[jobs.DeepenItem]) error {
	a := job.Args

	return db.WithUser(ctx, w.pool, a.UserID, func(tx pgx.Tx) error {
		targets, err := repo.LockDeepenTargets(ctx, tx, a.UserID, []string{a.ItemID})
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

		if err := repo.MarkDeepenQueued(ctx, tx, t.ID); err != nil {
			return err
		}

		fetch := jobs.FetchItem{UserID: a.UserID, ItemIDs: []string{t.ID}, Want: "media", Live: true}
		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, fetch, nil)

		return err
	})
}

const day = 24 * time.Hour

type BulkInput struct {
	Action       domain.BulkAction
	IDs          []string
	Days         int
	CollectionID string
}

type BulkResult struct {
	Done        int
	ReminderIDs []string
}

func (s *itemService) Bulk(ctx context.Context, userID uuid.UUID, in BulkInput) (*BulkResult, error) {
	if (in.Action == domain.BulkRemind && in.Days < 1) || (in.Action == domain.BulkMove && in.CollectionID == "") {
		return nil, ierr.New(ierr.CodeUnprocessable, "remind needs days and move needs collection_id")
	}

	res := BulkResult{ReminderIDs: []string{}}

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error { return s.applyBulk(ctx, tx, userID, in, &res) })
	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (s *itemService) applyBulk(ctx context.Context, tx pgx.Tx, userID uuid.UUID, in BulkInput, res *BulkResult) error {
	ids := lo.Uniq(in.IDs)

	var err error

	switch in.Action {
	case domain.BulkArchive:
		res.Done, err = repo.SetRecordStatus(ctx, tx, userID, ids, domain.RecordActive, domain.RecordArchived)
	case domain.BulkRestore:
		res.Done, err = repo.SetRecordStatus(ctx, tx, userID, ids, domain.RecordArchived, domain.RecordActive)
	case domain.BulkRemind:
		res.ReminderIDs, err = s.remind(ctx, tx, userID, ids, time.Now().Add(time.Duration(in.Days)*day))
		res.Done = len(res.ReminderIDs)
	case domain.BulkMove:
		res.Done, err = moveToFolder(ctx, tx, userID, in.CollectionID, ids)
	default:
		err = ierr.New(ierr.CodeUnprocessable, "unknown action")
	}

	return err
}

func (s *itemService) remind(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string, due time.Time) ([]string, error) {
	fresh := lo.Map(ids, func(_ string, _ int) string { return types.GenerateUIDWithPrefix(types.PrefixReminder) })

	byItem, err := repo.InsertReminders(ctx, tx, userID, ids, fresh, due)
	if err != nil {
		return nil, err
	}

	reminderIDs := lo.FilterMap(ids, func(id string, _ int) (string, bool) {
		rid, ok := byItem[id]

		return rid, ok
	})
	if len(reminderIDs) == 0 {
		return []string{}, nil
	}

	_, err = s.riverClient.InsertManyTx(ctx, tx, lo.Map(reminderIDs, func(rid string, _ int) river.InsertManyParams {
		return river.InsertManyParams{
			Args:       jobs.SendReminder{UserID: userID, ReminderID: rid},
			InsertOpts: &river.InsertOpts{ScheduledAt: due},
		}
	}))

	return reminderIDs, err
}

func moveToFolder(ctx context.Context, tx pgx.Tx, userID uuid.UUID, folderID string, ids []string) (int, error) {
	if err := requireOwned(ctx, tx, userID, []string{folderID}); err != nil {
		return 0, err
	}

	return repo.MoveToFolder(ctx, tx, userID, folderID, ids)
}
