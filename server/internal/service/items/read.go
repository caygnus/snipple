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
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	defaultPage = 30
	maxPage     = 100
	relatedN    = 3
)

type Service struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	registry    *sources.Registry
	store       *media.Store
	searcher    ports.Searcher
	logger      *zap.Logger
}

type Params struct {
	fx.In
	service.Params

	RiverClient    *river.Client[pgx.Tx]
	SourceRegistry *sources.Registry
	MediaStore     *media.Store
	Searcher       ports.Searcher
}

func New(p Params) *Service {
	return &Service{pool: p.Pool, riverClient: p.RiverClient, registry: p.SourceRegistry, store: p.MediaStore, searcher: p.Searcher, logger: p.Logger}
}

type Page struct {
	Items      []domain.Card
	NextCursor string
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, f domain.ListFilter, cursor string) (Page, error) {
	if cursor != "" {
		after, err := decodeCursor(cursor)
		if err != nil {
			return Page{}, ierr.Wrap(err, ierr.CodeBadCursor, "cursor is not a next_cursor from this list")
		}

		f.After = &after
	}

	limit := lo.Clamp(lo.Ternary(f.Limit > 0, f.Limit, defaultPage), 1, maxPage)
	f.Limit = limit + 1
	page := Page{Items: []domain.Card{}}

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		keys, err := repo.ListItemIDs(ctx, tx, userID, f)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		if len(keys) > limit {
			keys = keys[:limit]
			page.NextCursor = encodeCursor(keys[limit-1])
		}

		page.Items, err = repo.Cards(ctx, tx, lo.Map(keys, func(k domain.Cursor, _ int) string { return k.ID }))

		return err
	})

	return page, err //nolint:wrapcheck // see above
}

func encodeCursor(c domain.Cursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.SavedAt.Format(time.RFC3339Nano) + "|" + c.ID))
}

var errBadCursor = errors.New("malformed cursor")

func decodeCursor(s string) (domain.Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return domain.Cursor{}, err //nolint:wrapcheck // the caller classifies it as bad_cursor
	}

	at, id, ok := strings.Cut(string(raw), "|")
	if !ok || id == "" {
		return domain.Cursor{}, errBadCursor
	}

	savedAt, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return domain.Cursor{}, err //nolint:wrapcheck // see above
	}

	return domain.Cursor{SavedAt: savedAt, ID: id}, nil
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID, id string) (domain.Detail, error) {
	var d domain.Detail

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		card, err := oneCard(ctx, tx, id)
		if err != nil {
			return err
		}

		d, err = repo.Detail(ctx, tx, card)

		return err //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return domain.Detail{}, err //nolint:wrapcheck // see above
	}

	d.Related, err = s.searcher.Related(ctx, userID, id, relatedN)

	return d, err //nolint:wrapcheck // searcher errors are already classified
}

func (s *Service) UpdateNote(ctx context.Context, userID uuid.UUID, id, note string) (domain.Card, error) {
	var card domain.Card

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		hasEmbedding, err := repo.UpdateNote(ctx, tx, id, note)
		if err != nil {
			return notFound(err)
		}

		if hasEmbedding {
			if _, err := s.riverClient.InsertTx(ctx, tx, jobs.Reembed{UserID: userID, ItemIDs: []string{id}}, nil); err != nil {
				return err //nolint:wrapcheck // an unclassified queue error is a generic 500
			}
		}

		card, err = oneCard(ctx, tx, id)

		return err
	})

	return card, err //nolint:wrapcheck // see above
}

func (s *Service) Delete(ctx context.Context, userID uuid.UUID, id string) error {
	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		archived, err := repo.ArchiveItem(ctx, tx, id)
		if err == nil && !archived {
			err = errNotFound()
		}

		return err //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return err //nolint:wrapcheck // see above
	}

	if err := s.store.Delete("items/" + id + "/"); err != nil {
		s.logger.Warn("delete_media_failed", zap.String("item_id", id), zap.Error(err))
	}

	return nil
}

func (s *Service) Open(ctx context.Context, userID uuid.UUID, id string) (card domain.Card, deepening bool, err error) { //nolint:nonamedreturns // names tell the results apart
	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		target, err := repo.OpenItem(ctx, tx, id)
		if err != nil {
			return notFound(err)
		}

		if deepening = deepenable(s.registry, target); deepening {
			if _, err := s.riverClient.InsertTx(ctx, tx, jobs.DeepenItem{UserID: userID, ItemID: id}, nil); err != nil {
				return err //nolint:wrapcheck // an unclassified queue error is a generic 500
			}
		}

		card, err = oneCard(ctx, tx, id)

		return err
	})

	return card, deepening, err //nolint:wrapcheck // see above
}

func (s *Service) Transcribe(ctx context.Context, userID uuid.UUID, ids []string) (queued, skipped int, err error) { //nolint:nonamedreturns // names tell the counts apart
	ids = lo.Uniq(ids)

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		targets, err := repo.LockDeepenTargets(ctx, tx, userID, ids)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		params := lo.FilterMap(targets, func(t domain.DeepenTarget, _ int) (river.InsertManyParams, bool) {
			return river.InsertManyParams{Args: jobs.DeepenItem{UserID: userID, ItemID: t.ID}}, deepenable(s.registry, t)
		})
		if len(params) == 0 {
			return nil
		}

		res, err := s.riverClient.InsertManyTx(ctx, tx, params)
		queued = lo.CountBy(res, func(r *rivertype.JobInsertResult) bool { return !r.UniqueSkippedAsDuplicate })

		return err //nolint:wrapcheck // an unclassified queue error is a generic 500
	})

	return queued, len(ids) - queued, err //nolint:wrapcheck // see above
}

func oneCard(ctx context.Context, tx pgx.Tx, id string) (domain.Card, error) {
	cards, err := repo.Cards(ctx, tx, []string{id})
	if err != nil {
		return domain.Card{}, err
	}

	card, ok := lo.First(cards)
	if !ok {
		return domain.Card{}, errNotFound()
	}

	return card, nil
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

	return db.WithUser(ctx, w.pool, a.UserID, func(tx pgx.Tx) error { //nolint:wrapcheck // the job logger records the failure
		targets, err := repo.LockDeepenTargets(ctx, tx, a.UserID, []string{a.ItemID})
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		t, found := lo.First(targets)
		switch {
		case !found:
			return river.JobCancel(errItemGone)
		case !deepenable(w.registry, t):
			return nil
		}

		if err := repo.MarkDeepenQueued(ctx, tx, t.ID); err != nil {
			return err //nolint:wrapcheck // see above
		}

		fetch := jobs.FetchItem{UserID: a.UserID, ItemIDs: []string{t.ID}, Want: "media", Live: true}
		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, fetch, nil)

		return err //nolint:wrapcheck // see above
	})
}
