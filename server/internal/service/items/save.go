package items

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"golang.org/x/time/rate"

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

type Saver struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	registry    *sources.Registry
	store       *media.Store
	analytics   *analytics.Client
	logger      *zap.Logger
	limiter     *limiter
}

type SaverParams struct {
	fx.In
	service.Params

	RiverClient    *river.Client[pgx.Tx]
	SourceRegistry *sources.Registry
	MediaStore     *media.Store
}

func NewSaver(p SaverParams) *Saver {
	return &Saver{
		pool: p.Pool, riverClient: p.RiverClient, registry: p.SourceRegistry, store: p.MediaStore, analytics: p.Analytics, logger: p.Logger,
		limiter: newLimiter(p.Config.Server.RateLimitItemsPerMinute),
	}
}

const (
	maxFolderNames = 20
	statusQueued   = "queued"
	sourceApp      = "app"
)

//nolint:gochecknoglobals // closed sets of statuses and save sources
var (
	retryable = []string{"failed", "needs_retry", "blocked"}
	savers    = []string{sourceApp, "extension", "telegram"}
)

type CreateInput struct {
	sources.SavedPost

	Source       string
	ThumbnailURL string
	CollectionID string
}

type saveInput struct {
	CreateInput

	HasAudio   bool
	Frames     int
	writeMedia func(itemID string) error
}

type pending struct {
	userID  uuid.UUID
	in      saveInput
	item    domain.NewItem
	names   []string
	info    sources.Info
	hasText bool
	wrote   bool
}

func (s *Saver) SaveURL(ctx context.Context, userID uuid.UUID, r ports.SaveRequest) (ports.SaveResult, error) {
	req := CreateInput{SavedPost: r.Post, Source: r.Source, ThumbnailURL: r.ThumbnailURL, CollectionID: lo.FromPtr(r.CollectionID)}
	req.Note = cmp.Or(r.Note, r.Post.Note)

	return s.save(ctx, userID, saveInput{CreateInput: req})
}

func (s *Saver) Create(ctx context.Context, userID uuid.UUID, req CreateInput) (domain.Card, ports.SaveResult, error) {
	return s.create(ctx, userID, saveInput{CreateInput: req})
}

func (s *Saver) create(ctx context.Context, userID uuid.UUID, in saveInput) (domain.Card, ports.SaveResult, error) {
	if !s.limiter.allow(userID) {
		return domain.Card{}, ports.SaveResult{}, ierr.New(ierr.CodeRateLimited, "too many saves, try again in a minute")
	}

	res, err := s.save(ctx, userID, in)
	if err != nil {
		return domain.Card{}, ports.SaveResult{}, err
	}

	var cards []domain.Card

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer cards
		cards, err = repo.Cards(ctx, tx, []string{res.ItemID})

		return err
	})
	if err != nil {
		return domain.Card{}, ports.SaveResult{}, err
	}

	card, ok := lo.First(cards)
	if !ok {
		return domain.Card{}, ports.SaveResult{}, ierr.New(ierr.CodeInternal, "saved item not found")
	}

	return card, res, nil
}

func (s *Saver) save(ctx context.Context, userID uuid.UUID, in saveInput) (ports.SaveResult, error) {
	p, err := s.prepare(userID, in)
	if err != nil {
		return ports.SaveResult{}, err
	}

	var res ports.SaveResult

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer res
		res, err = s.saveIn(ctx, tx, p)

		return err
	})
	if err != nil {
		if p.wrote {
			if delErr := s.store.Delete("items/" + p.item.ID + "/"); delErr != nil {
				s.logger.Warn("save_media_cleanup_failed", zap.String("item_id", p.item.ID))
			}
		}

		return ports.SaveResult{}, err //nolint:wrapcheck // service errors are already classified
	}

	s.logger.Info("item_saved", zap.String("item_id", res.ItemID), zap.String("platform", p.item.Platform),
		zap.String("source", p.item.Source), zap.Bool("duplicate", res.Duplicate),
		zap.Bool("requeued", res.Requeued), zap.Bool("restored", res.Restored))

	if !res.Duplicate || res.Restored {
		s.analytics.Track(ctx, userID, "item_saved", map[string]any{"platform": p.item.Platform, "source": p.item.Source})
	}

	return res, nil
}

func (s *Saver) prepare(userID uuid.UUID, in saveInput) (*pending, error) {
	source := cmp.Or(in.Source, sourceApp)
	if !lo.Contains(savers, source) {
		return nil, ierr.New(ierr.CodeBadRequest, "source must be app, extension or telegram")
	}

	post, ref, err := sources.Normalize(in.SavedPost, s.registry)
	switch {
	case errors.Is(err, sources.ErrInvalidPlatform):
		return nil, ierr.Wrap(err, ierr.CodeBadPlatform, "platform must be a lowercase slug")
	case err != nil:
		return nil, ierr.Wrap(err, ierr.CodeBadURL, "url is not a public http(s) address")
	}

	cols := domain.ColumnsOf(post)
	cols.ThumbnailURL = in.ThumbnailURL

	var info sources.Info
	if a, known := s.registry.Lookup(post.Platform); known {
		info = a.Info()
	}

	return &pending{
		userID: userID,
		in:     in,
		item: domain.NewItem{
			ID: types.GenerateUIDWithPrefix(types.PrefixItem), URL: ref.Original, CanonicalURL: ref.Canonical,
			Platform: post.Platform, Source: source, UserID: userID, Columns: cols,
		},
		names:   folderNames(post.Collections),
		info:    info,
		hasText: post.Text != "" || post.Summary != "" || post.Transcript != "",
	}, nil
}

func (s *Saver) saveIn(ctx context.Context, tx pgx.Tx, p *pending) (ports.SaveResult, error) {
	folderIDs := lo.Compact([]string{p.in.CollectionID})

	if err := requireOwned(ctx, tx, p.userID, folderIDs); err != nil {
		return ports.SaveResult{}, err
	}

	inserted, err := repo.InsertItem(ctx, tx, p.item)
	if err != nil {
		return ports.SaveResult{}, err //nolint:wrapcheck // repository errors are already classified
	}

	res := ports.SaveResult{ItemID: p.item.ID, Status: statusQueued, Title: p.in.Title}
	enqueue, hasText := inserted, p.hasText

	if !inserted {
		if res, hasText, err = refill(ctx, tx, p); err != nil {
			return ports.SaveResult{}, err
		}

		p.item.ID, enqueue = res.ItemID, res.Requeued
	}

	err = repo.LinkFolders(ctx, tx, p.userID, p.item.ID, folderIDs, p.names,
		func() string { return types.GenerateUIDWithPrefix(types.PrefixFolder) })
	if err != nil {
		return ports.SaveResult{}, err //nolint:wrapcheck // repository errors are already classified
	}

	if enqueue {
		err = s.enqueue(ctx, tx, p, hasText)
	}

	return res, err
}

func requireOwned(ctx context.Context, tx pgx.Tx, userID uuid.UUID, folderIDs []string) error {
	for _, id := range folderIDs {
		owned, err := repo.OwnedFolderExists(ctx, tx, userID, id)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		if !owned {
			return ierr.New(ierr.CodeCollectionNotFound, "collection not found")
		}
	}

	return nil
}

func refill(ctx context.Context, tx pgx.Tx, p *pending) (res ports.SaveResult, hasText bool, err error) { //nolint:nonamedreturns // names tell the results apart
	ex, err := repo.LockItemByCanonicalURL(ctx, tx, p.userID, p.item.CanonicalURL)
	if err != nil {
		return res, false, err //nolint:wrapcheck // repository errors are already classified
	}

	requeue, restore := lo.Contains(retryable, ex.Status), ex.RecordStatus == domain.RecordArchived

	hasText, err = repo.FillItem(ctx, tx, p.userID, ex.ID, p.item.Columns, restore, requeue)
	if err != nil {
		return res, false, err //nolint:wrapcheck // repository errors are already classified
	}

	return ports.SaveResult{
		ItemID: ex.ID, Duplicate: true, Requeued: requeue, Restored: restore,
		Status: lo.Ternary(requeue, statusQueued, ex.Status), Title: cmp.Or(ex.Title, p.in.Title),
	}, hasText, nil
}

func (s *Saver) enqueue(ctx context.Context, tx pgx.Tx, p *pending, hasText bool) error {
	if p.in.writeMedia != nil {
		p.wrote = true

		if err := p.in.writeMedia(p.item.ID); err != nil {
			return err
		}
	}

	job := firstJob(p.info, p.userID, p.item.ID, hasText, p.in.HasAudio, p.in.Frames)
	if _, err := s.riverClient.InsertTx(ctx, tx, job, nil); err != nil {
		return err //nolint:wrapcheck // an unclassified queue error is a generic 500
	}

	return nil
}

func folderNames(names []string) []string {
	names = lo.Compact(lo.Map(names, func(n string, _ int) string { return strings.TrimSpace(n) }))

	return lo.Slice(lo.UniqBy(names, strings.ToLower), 0, maxFolderNames)
}

func firstJob(info sources.Info, userID uuid.UUID, itemID string, hasText, hasAudio bool, frames int) river.JobArgs { //nolint:ireturn // River takes any job args
	switch {
	case hasAudio:
		return jobs.FetchItem{UserID: userID, ItemIDs: []string{itemID}, Want: "prepare", Live: true}
	case frames > 0 || (hasText && !info.HasMedia):
		return jobs.ProcessItem{UserID: userID, ItemID: itemID, Depth: "full", Live: true}
	default:
		return jobs.FetchItem{UserID: userID, ItemIDs: []string{itemID}, Want: "media", Live: true}
	}
}

const (
	pruneAbove = 10_000
	idleAfter  = 10 * time.Minute
)

type limiter struct {
	mu        sync.Mutex
	perMinute int
	users     map[uuid.UUID]*userLimit
}

type userLimit struct {
	r    *rate.Limiter
	seen time.Time
}

func newLimiter(perMinute int) *limiter {
	return &limiter{perMinute: perMinute, users: map[uuid.UUID]*userLimit{}}
}

func (l *limiter) allow(userID uuid.UUID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	if len(l.users) > pruneAbove {
		for id, u := range l.users {
			if now.Sub(u.seen) > idleAfter {
				delete(l.users, id)
			}
		}
	}

	u, ok := l.users[userID]
	if !ok {
		u = &userLimit{r: rate.NewLimiter(rate.Limit(l.perMinute)/60, l.perMinute)}
		l.users[userID] = u
	}

	u.seen = now

	return u.r.AllowN(now, 1)
}
