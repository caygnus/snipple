package fetcher

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/fetcher"
	items "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/fetcher"
	itemsrepo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	wantPrepare = "prepare"

	depthText = "text"
	depthFull = "full"

	statusQueued  = "queued"
	statusReady   = "ready"
	statusFailed  = "failed"
	statusBlocked = "blocked"

	outcomeOK       = "ok"
	outcomeBlocked  = "blocked"
	outcomeGone     = "gone"
	outcomeTooLarge = "too_large"
	outcomeError    = "error"

	codeFetcherUnavailable = "fetcher_unavailable"

	captionOK     = "ok"
	captionFailed = "failed"
	captionNone   = "none"

	sourceTelegram = "telegram"
	maxAttempts    = 3
	audioCapSecond = 600
	minSnooze      = time.Second
	workTimeout    = 6 * time.Minute
)

type FetchWorker struct {
	river.WorkerDefaults[jobs.FetchItem]

	GapFor func(slug string) fetch.Gap

	pool       *pgxpool.Pool
	client     *fetch.Client
	store      *media.Store
	registry   *sources.Registry
	pacing     *Pacing
	httpClient *http.Client
	analytics  *analytics.Client
	logger     *zap.Logger
}

type FetchWorkerParams struct {
	fx.In
	service.Params

	Client         *fetch.Client
	MediaStore     *media.Store
	SourceRegistry *sources.Registry
	Pacing         *Pacing
	HTTPClient     *http.Client
}

func NewFetchWorker(p FetchWorkerParams) *FetchWorker {
	return &FetchWorker{
		pool: p.Pool, client: p.Client, store: p.MediaStore, registry: p.SourceRegistry, pacing: p.Pacing, httpClient: p.HTTPClient,
		analytics: p.Analytics, logger: p.Logger,
	}
}

func (*FetchWorker) Timeout(*river.Job[jobs.FetchItem]) time.Duration { return workTimeout }

func (w *FetchWorker) policyGap(slug string) fetch.Gap {
	a, _ := w.registry.Lookup(slug)

	p, ok := a.(sources.FetchPolicy)
	if !ok {
		return fetch.Gap{}
	}

	minDelay, maxDelay := p.Pace()

	return fetch.Gap{Min: minDelay, Max: maxDelay, Serial: true}
}

func (w *FetchWorker) hasMedia(slug string) bool {
	a, ok := w.registry.Lookup(slug)

	return ok && a.Info().HasMedia
}

//nolint:ireturn // the adapter capability is an interface
func (w *FetchWorker) mapper(slug string) (sources.FetchMapper, bool) {
	a, _ := w.registry.Lookup(slug)
	m, ok := a.(sources.FetchMapper)

	return m, ok
}

func writePost(ctx context.Context, tx pgx.Tx, userID uuid.UUID, itemID string, p sources.SavedPost, thumbnail string) error {
	c := items.ColumnsOf(p)
	c.ThumbnailURL = thumbnail

	_, err := itemsrepo.FillItem(ctx, tx, userID, itemID, c, false, false)

	return err
}

func (w *FetchWorker) Work(ctx context.Context, job *river.Job[jobs.FetchItem]) error {
	var loaded []domain.Item

	err := db.WithUser(ctx, w.pool, job.Args.UserID, func(tx pgx.Tx) (err error) {
		loaded, err = repo.LoadItems(ctx, tx, job.Args.UserID, job.Args.ItemIDs)

		return err
	})
	if err != nil {
		return err
	}

	pending := lo.Filter(loaded, func(i domain.Item, _ int) bool { return i.Status == statusQueued || i.Status == "fetching" })

	meta, rest := lo.FilterReject(pending, func(i domain.Item, _ int) bool {
		_, ok := w.metaSource(i.Platform)

		return ok && fetch.Want(job.Args.Want) == fetch.WantMetadata
	})

	for i := range rest {
		if err := w.fetchOne(ctx, job, rest[i]); err != nil {
			return err
		}
	}

	for slug, group := range lo.GroupBy(meta, func(i domain.Item) string { return i.Platform }) {
		src, _ := w.metaSource(slug)

		if err := w.fetchMeta(ctx, job, slug, src, group); err != nil {
			return err
		}
	}

	return nil
}

var errFetch = errors.New("fetch")

var errMerged = errors.New("fetch: merged into the existing item")

type result struct {
	code    string
	status  string
	depth   string
	reason  string
	gone    bool
	capture bool
	caption string
	snooze  time.Duration
	save    func(ctx context.Context, tx pgx.Tx) error
}

type run struct {
	w        *FetchWorker
	job      *river.Job[jobs.FetchItem]
	item     domain.Item
	url      string
	attempts int
	start    time.Time
	ok       bool
}

func (r *run) tx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	return db.WithUser(ctx, r.w.pool, r.job.Args.UserID, fn)
}

func (w *FetchWorker) fetchOne(ctx context.Context, job *river.Job[jobs.FetchItem], item domain.Item) error {
	r := &run{w: w, job: job, item: item, url: item.URL, start: time.Now()}

	if job.Args.Want != wantPrepare {
		gap := lo.Ternary(w.GapFor != nil, w.GapFor, w.policyGap)(item.Platform)

		release, wait, err := w.pacing.Acquire(ctx, item.Platform, gap, job.Args.Live)
		if err != nil {
			return err
		}

		if wait > 0 {
			return river.JobSnooze(wait)
		}

		defer func() { release(r.ok) }()
	}

	started := false

	err := r.tx(ctx, func(tx pgx.Tx) (err error) {
		r.attempts, started, err = repo.StartAttempt(ctx, tx, job.Args.UserID, item.ID)

		return err
	})
	if err != nil || !started {
		return err
	}

	res, err := r.resolve(ctx)
	if errors.Is(err, errMerged) {
		return nil
	}

	if err == nil && res.code == "" {
		res, err = lo.Ternary(job.Args.Want == wantPrepare, r.prepare, r.fetch)(ctx)
	}

	if err != nil {
		return r.unavailable(ctx, err)
	}

	return r.conclude(ctx, res)
}

func (r *run) unavailable(ctx context.Context, err error) error {
	if r.job.Attempt < r.job.MaxAttempts {
		return err
	}

	if concludeErr := r.conclude(ctx, result{code: codeFetcherUnavailable, status: statusFailed, capture: true}); concludeErr != nil {
		return errors.Join(err, concludeErr)
	}

	return err
}

func failed(code fetch.ErrorCode) result { return result{code: string(code), status: statusFailed} }

func (r *run) retry(code fetch.ErrorCode) result {
	if r.attempts < maxAttempts {
		return result{code: string(code), snooze: time.Duration(1<<r.attempts) * time.Minute}
	}

	return result{code: string(code), status: statusFailed, capture: true}
}

func (r *run) coded(code fetch.ErrorCode) result {
	switch code {
	case fetch.ErrGone:
		return r.gone()
	case fetch.ErrTooLarge:
		return result{code: outcomeTooLarge, status: statusQueued, depth: depthText}
	case fetch.ErrPrivate, fetch.ErrUnsupported, fetch.ErrNoText, fetch.ErrUnsupportedMedia:
		return failed(code)
	case fetch.ErrInvalidURL:
		return failed(fetch.ErrUnsupported)
	case fetch.ErrTimeout:
		return r.retry(code)
	default:
		return r.retry(fetch.ErrFetchFailed)
	}
}

func (r *run) gone() result {
	if !r.item.HasText() {
		return failed(fetch.ErrGone)
	}

	if r.item.Processed {
		return result{code: outcomeGone, status: statusReady, gone: true}
	}

	return result{code: outcomeGone, status: statusQueued, depth: depthText, gone: true}
}

func (r *run) resolve(ctx context.Context) (result, error) {
	ref, err := r.w.registry.Parse(r.item.URL)
	if err != nil || !ref.NeedsResolve {
		return result{}, nil //nolint:nilerr // an unparseable url needs no resolving; the fetcher classifies it
	}

	resp, err := r.w.client.Resolve(ctx, fetch.ResolveRequest{URL: r.item.URL})
	if err != nil || resp.Error != "" {
		return r.coded(resp.Error), err
	}

	final, err := r.w.registry.Parse(resp.FinalURL)
	if err != nil || final.NeedsResolve {
		return failed(fetch.ErrUnsupported), nil //nolint:nilerr // a link that stays unresolved is an unsupported outcome
	}

	err = r.tx(ctx, func(tx pgx.Tx) error {
		return repo.SetResolved(ctx, tx, r.job.Args.UserID, r.item.ID, final.Canonical, final.ExternalID)
	})
	if repo.IsCanonicalTaken(err) {
		return result{}, r.merge(ctx, final.Canonical)
	}

	r.url, r.item.ExternalID = final.Canonical, final.ExternalID

	return result{}, err
}

func (r *run) merge(ctx context.Context, canonical string) error {
	args := r.job.Args

	err := r.tx(ctx, func(tx pgx.Tx) error {
		intoID, requeued, err := repo.MergeDuplicate(ctx, tx, args.UserID, r.item.ID, canonical)
		if err != nil || !requeued {
			return err
		}

		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, jobs.FetchItem{
			UserID: args.UserID, ItemIDs: []string{intoID}, Want: args.Want, Live: args.Live,
		}, nil)

		return err
	})
	if err != nil {
		return err
	}

	r.w.logger.Info("fetch_resolved_duplicate", zap.String("item_id", r.item.ID), zap.String("platform", r.item.Platform))

	return errMerged
}

func (r *run) prepare(ctx context.Context) (result, error) {
	resp, err := r.w.client.Prepare(ctx, fetch.PrepareRequest{ItemID: r.item.ID})
	if err != nil || resp.Error != "" {
		return r.coded(resp.Error), err
	}

	seconds := min(resp.DurationSeconds, audioCapSecond)

	return done(depthFull, func(ctx context.Context, tx pgx.Tx) error {
		return repo.SaveFetched(ctx, tx, r.job.Args.UserID, r.item.ID, domain.Fetched{AudioSeconds: &seconds})
	}), nil
}

func done(depth string, save func(ctx context.Context, tx pgx.Tx) error) result {
	return result{code: outcomeOK, status: statusQueued, depth: depth, save: save}
}

func (r *run) wantFor() fetch.Want {
	if fetch.Want(r.job.Args.Want) == fetch.WantMedia && !r.w.hasMedia(r.item.Platform) {
		return fetch.WantMetadata
	}

	return fetch.Want(r.job.Args.Want)
}

func (r *run) fetch(ctx context.Context) (result, error) {
	resp, err := r.w.client.Fetch(ctx, fetch.FetchRequest{URL: r.url, Want: r.wantFor(), ItemID: r.item.ID})
	if err != nil {
		return result{}, err
	}

	switch {
	case resp.Blocked:
		return r.blocked(ctx, resp.BlockReason)
	case resp.Error != "" && resp.Error != fetch.ErrTooLarge:
		return r.coded(resp.Error), nil
	}

	post, err := r.post(resp)
	if err != nil {
		return r.retry(fetch.ErrFetchFailed), nil //nolint:nilerr // a mapper error is a failed fetch
	}

	f := fetched(resp, post)

	res := done(lo.Ternary(fetch.Want(r.job.Args.Want) == fetch.WantMetadata, depthText, depthFull), nil)
	if resp.Error != "" {
		res = r.coded(resp.Error)
	}

	res.caption = r.caption(ctx, res.code, post, &f)

	res.save = func(ctx context.Context, tx pgx.Tx) error {
		if err := writePost(ctx, tx, r.job.Args.UserID, r.item.ID, post, f.ThumbnailURL); err != nil {
			return err
		}

		return repo.SaveFetched(ctx, tx, r.job.Args.UserID, r.item.ID, f)
	}

	return res, nil
}

func (r *run) caption(ctx context.Context, code string, post sources.SavedPost, f *domain.Fetched) string {
	if code != outcomeOK || r.wantFor() != fetch.WantMedia {
		return captionNone
	}

	tracks := lo.Ternary(len(post.Captions) > 0, post.Captions, r.item.CaptionHints)

	track, ok := lo.First(tracks)
	if !ok || r.item.Transcript != "" {
		return captionNone
	}

	resp, err := r.w.client.Caption(ctx, fetch.CaptionRequest{URL: track.URL, ItemID: r.item.ID})
	if err != nil || resp.Error != "" || resp.Text == "" {
		return captionFailed
	}

	f.Transcript, f.Language = resp.Text, track.Language

	return captionOK
}

func fetched(resp fetch.FetchResponse, post sources.SavedPost) domain.Fetched {
	f := domain.Fetched{PageText: resp.PageText, TextPartial: resp.Page != nil && resp.Page.TextPartial, ThumbnailURL: thumbnail(post, resp.Page)}
	if resp.AudioFile != "" {
		f.AudioSeconds = new(min(resp.DurationSeconds, audioCapSecond))
	}

	return f
}

func (r *run) post(resp fetch.FetchResponse) (sources.SavedPost, error) {
	base := sources.SavedPost{URL: r.url, Platform: r.item.Platform, ExternalID: r.item.ExternalID}

	if p := resp.Page; p != nil {
		base.Title, base.Summary, base.SiteName, base.Language = p.Title, p.Excerpt, p.SiteName, p.Language
		base.PublishedAt, base.EditedAt, base.TextPartial = p.PublishedAt, p.ModifiedAt, p.TextPartial

		if p.Byline != "" {
			base.Author = &sources.Author{Name: p.Byline}
		}
	}

	if m, ok := r.w.mapper(r.item.Platform); ok {
		return m.MapFetch(base, resp.Entries)
	}

	return base, nil
}

func thumbnail(p sources.SavedPost, page *fetch.Page) string {
	if m, ok := lo.First(p.Media); ok && m.ThumbnailURL != "" {
		return m.ThumbnailURL
	}

	if m, ok := lo.Find(p.Media, func(m sources.MediaHint) bool { return m.Kind == "image" && m.URL != "" }); ok {
		return m.URL
	}

	if page != nil {
		return page.ImageURL
	}

	return ""
}

func (r *run) blocked(ctx context.Context, reason fetch.BlockReason) (result, error) {
	until, _, err := r.w.pacing.Block(ctx, r.item.Platform)
	if err != nil {
		return result{}, err
	}

	r.w.logger.Info("fetch_paused", zap.String("platform", r.item.Platform), zap.String("reason", string(reason)), zap.Time("until", until))

	if r.attempts < maxAttempts {
		return result{code: outcomeBlocked, snooze: max(time.Until(until), minSnooze)}, nil
	}

	return result{code: outcomeBlocked, status: statusBlocked, depth: lo.Ternary(r.item.Caption != "" || r.item.PageText != "", depthText, ""), reason: string(reason)}, nil
}

func (r *run) conclude(ctx context.Context, res result) error {
	if res.snooze > 0 {
		return river.JobSnooze(res.snooze)
	}

	out := domain.Outcome{Status: res.status, Gone: res.gone}

	switch res.status {
	case statusFailed:
		out.Error = res.code
	case statusBlocked:
		out.Error = "blocked: " + res.reason
	}

	err := r.tx(ctx, func(tx pgx.Tx) error { return r.persist(ctx, tx, res, out) })
	if err != nil {
		return err
	}

	r.ok = res.code == outcomeOK

	if res.depth == "" {
		if err := r.w.store.Delete("items/" + r.item.ID); err != nil {
			r.w.logger.Warn("media_delete_failed", zap.String("item_id", r.item.ID), zap.Error(err))
		}
	}

	r.finish(ctx, res)

	return nil
}

func (r *run) persist(ctx context.Context, tx pgx.Tx, res result, out domain.Outcome) error {
	args := r.job.Args

	if res.save != nil {
		if err := res.save(ctx, tx); err != nil {
			return err
		}
	}

	if err := repo.SetOutcome(ctx, tx, args.UserID, r.item.ID, out); err != nil {
		return err
	}

	var next river.JobArgs

	switch {
	case res.depth != "":
		next = jobs.ProcessItem{UserID: args.UserID, ItemID: r.item.ID, Depth: res.depth, Live: args.Live}
	case r.item.Source == sourceTelegram:
		next = jobs.TelegramItemReady{UserID: args.UserID, ItemID: r.item.ID}
	default:
		return nil
	}

	_, err := river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, next, nil)

	return err
}

func (r *run) finish(ctx context.Context, res result) {
	if res.capture {
		r.w.analytics.CaptureError(ctx, fmt.Errorf("%w: %s", errFetch, res.code), map[string]string{"kind": "fetch", "platform": r.item.Platform})
	}

	fields := []zap.Field{
		zap.String("item_id", r.item.ID), zap.String("platform", r.item.Platform), zap.String("source", "fetcher"),
		zap.String("want", r.job.Args.Want), zap.String("caption", lo.CoalesceOrEmpty(res.caption, captionNone)), zap.Int64("duration_ms", time.Since(r.start).Milliseconds()),
	}

	if lo.Contains([]string{outcomeOK, outcomeBlocked, outcomeGone, outcomeTooLarge}, res.code) {
		fields = append(fields, zap.String("outcome", res.code))
	} else {
		fields = append(fields, zap.String("outcome", outcomeError), zap.String("error", res.code))
	}

	r.w.logger.Info("fetch_done", fields...)
}

const (
	mediaRetention = 24 * time.Hour
	sweepInterval  = time.Hour
	httpTimeout    = 30 * time.Second
)

type MediaSweepWorker struct {
	river.WorkerDefaults[jobs.MediaSweep]

	store  *media.Store
	logger *zap.Logger
}

func newSweepWorker(store *media.Store, logger *zap.Logger) *MediaSweepWorker {
	return &MediaSweepWorker{store: store, logger: logger}
}

func (w *MediaSweepWorker) Work(context.Context, *river.Job[jobs.MediaSweep]) error {
	var errs []error

	removed := lo.Sum(lo.FilterMap([]string{"items/", "imports/", "tmp/"}, func(prefix string, _ int) (int, bool) {
		n, err := w.store.Sweep(mediaRetention, prefix)
		errs = append(errs, err)

		return n, err == nil
	}))

	w.logger.Info("media_swept", zap.Int("removed", removed))

	return errors.Join(errs...)
}

func RegisterFetch(w *FetchWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func RegisterSweep(w *MediaSweepWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{river.NewPeriodicJob(
		river.PeriodicInterval(sweepInterval),
		func() (river.JobArgs, *river.InsertOpts) { return jobs.MediaSweep{}, nil },
		nil,
	)}
}

func Module() fx.Option {
	return fx.Module("fetcher", fetch.Module(), fx.Provide(
		newFetchConfig, func() *http.Client { return &http.Client{Timeout: httpTimeout} }, NewPacing, NewFetchWorker, newSweepWorker,
	))
}
