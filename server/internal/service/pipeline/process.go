package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/collections"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	domain "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	depthText = "text"
	depthFull = "full"

	statusReady      = "ready"
	statusBlocked    = "blocked"
	statusFailed     = "failed"
	statusOverQuota  = "over_quota"
	statusNeedsRetry = "needs_retry"
	statusQueued     = "queued"
	statusProcessing = "processing"

	reasonNoContent     = "no_content"
	reasonRefusal       = "refusal"
	reasonAIUnavailable = "ai_unavailable"
	reasonAIPermanent   = "ai_permanent"

	quotaSaves        ports.QuotaKind = "saves"
	quotaAudioSeconds ports.QuotaKind = "audio_seconds"
	embedDocument     ports.EmbedKind = "document"

	maxAutoFolders     = 50
	promptFolders      = 200
	maxFrames          = 3
	frameFilePrefix    = "frame-"
	audioFile          = "audio.m4a"
	defaultAudioSecond = 600
	understandTokens   = 8000
	workTimeout        = 5 * time.Minute
	disabledSnooze     = 30 * time.Minute
	minSnooze          = time.Second
	sourceTelegram     = "telegram"
	sourceImport       = "import"
)

type outcome struct{ status, reason string }

type processWorker struct {
	river.WorkerDefaults[jobs.ProcessItem]

	pool      *pgxpool.Pool
	repo      domain.Repository
	items     items.Repository
	folders   collections.Repository
	queue     ports.JobQueue
	ai        ports.AIService
	quota     ports.QuotaService
	store     *media.Store
	registry  *sources.Registry
	cfg       *config.Configuration
	analytics *analytics.Client
	logger    *zap.Logger
}

func newProcessWorker(
	p service.Params, repo domain.Repository, itemRepository items.Repository, folders collections.Repository, queue ports.JobQueue,
	ai ports.AIService, quotas ports.QuotaService, store *media.Store, registry *sources.Registry,
) *processWorker {
	return &processWorker{
		pool: p.Pool, repo: repo, items: itemRepository, folders: folders, queue: queue, ai: ai, quota: quotas, store: store, registry: registry,
		cfg: p.Config, analytics: p.Analytics, logger: p.Logger,
	}
}

func Register(
	p service.Params, repo domain.Repository, itemRepository items.Repository, folders collections.Repository, queue ports.JobQueue,
	ai ports.AIService, quotas ports.QuotaService, store *media.Store, registry *sources.Registry,
) func(*river.Workers) {
	w := newProcessWorker(p, repo, itemRepository, folders, queue, ai, quotas, store, registry)

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (*processWorker) Timeout(*river.Job[jobs.ProcessItem]) time.Duration { return workTimeout }

func (w *processWorker) Work(ctx context.Context, job *river.Job[jobs.ProcessItem]) error {
	ctx = types.WithUserID(ctx, job.Args.UserID)

	r := &run{w: w, userID: job.Args.UserID, itemID: job.Args.ItemID, jobDepth: job.Args.Depth, depth: job.Args.Depth, start: time.Now()}

	out, err := r.execute(ctx)
	if err == nil {
		return r.finish(ctx, out)
	}

	return r.settle(ctx, job, err)
}

type run struct {
	w          *processWorker
	userID     uuid.UUID
	itemID     string
	jobDepth   string
	depth      string
	start      time.Time
	item       domain.Item
	wasBlocked bool
	frames     [][]byte
	audio      string
	saved      domain.Saved
	vec        []float32 //nolint:forbidigo // an embedding vector
}

func (r *run) key(name string) string { return "items/" + r.itemID + "/" + name }

func (r *run) execute(ctx context.Context) (outcome, error) {
	if err := r.load(ctx); err != nil {
		return outcome{}, err
	}

	if err := r.gather(); err != nil {
		return outcome{}, err
	}

	if !r.hasContent() {
		return lo.Ternary(r.jobDepth == depthFull, outcome{statusFailed, reasonNoContent}, r.ready()), nil
	}

	for _, step := range []func(context.Context) (*outcome, error){r.chargeSave, r.transcribe, r.understand} {
		out, err := step(ctx)
		if err != nil {
			return outcome{}, err
		}

		if out != nil {
			return *out, nil
		}
	}

	return r.embed(ctx)
}

func (r *run) ready() outcome {
	return outcome{status: lo.Ternary(r.wasBlocked, statusBlocked, statusReady)}
}

func (r *run) load(ctx context.Context) error {
	return db.WithGroupTx(ctx, r.w.pool, func(ctx context.Context) error {
		found, err := r.w.repo.Items(ctx, []string{r.itemID})
		if err != nil {
			return err
		}

		if len(found) == 0 {
			return river.JobCancel(ierr.New(ierr.CodeNotFound, "item not found"))
		}

		r.item = found[0]
		r.wasBlocked = r.item.Status == statusBlocked

		if r.wasBlocked {
			return nil
		}

		return r.change(ctx, items.Changes{Status: new(statusProcessing)})
	})
}

func (r *run) change(ctx context.Context, c items.Changes) error {
	c.Only.RecordStatuses = types.AnyRecord
	_, err := r.w.items.UpdateMany(ctx, []string{r.itemID}, c)

	return err
}

func (r *run) gather() error {
	if r.jobDepth == depthFull {
		if err := r.readMedia(); err != nil {
			return err
		}
	}

	transcriptEmpty := r.item.Transcript == nil || *r.item.Transcript == ""
	if r.jobDepth == depthFull && r.audio == "" && len(r.frames) == 0 && transcriptEmpty && r.hasMedia() {
		r.depth = depthText
	}

	return nil
}

func (r *run) readMedia() error {
	dir, err := r.w.store.Path(strings.TrimSuffix(r.key(""), "/"))
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("pipeline: list media: %w", err)
	}

	names := lo.FilterMap(entries, func(e os.DirEntry, _ int) (string, bool) {
		return e.Name(), strings.HasPrefix(e.Name(), frameFilePrefix) && !e.IsDir()
	})

	for _, name := range lo.Slice(names, 0, maxFrames) {
		path, err := r.w.store.Path(r.key(name))
		if err != nil {
			return err
		}

		b, err := os.ReadFile(path) //nolint:gosec // the path is built from a validated key
		if err != nil {
			return fmt.Errorf("pipeline: read frame: %w", err)
		}

		r.frames = append(r.frames, b)
	}

	audio, err := r.w.store.Path(r.key(audioFile))
	if err != nil {
		return err
	}

	if _, err := os.Stat(audio); err == nil {
		r.audio = audio
	}

	return nil
}

func (r *run) hasMedia() bool {
	a, known := r.w.registry.Lookup(r.item.Platform)

	return known && a.Info().HasMedia
}

func (r *run) hasContent() bool {
	return r.audio != "" || len(r.frames) > 0 || r.item.Caption != "" || r.item.SourceSummary != "" || r.item.PageText != "" ||
		(r.item.Transcript != nil && *r.item.Transcript != "")
}

func (r *run) reserve(ctx context.Context, kind ports.QuotaKind, n int64, charged items.Changes) (ok bool, err error) {
	err = db.WithGroupTx(ctx, r.w.pool, func(ctx context.Context) (err error) {
		if ok, err = r.w.quota.Reserve(ctx, kind, n); err != nil || !ok {
			return err
		}

		return r.change(ctx, charged)
	})

	return ok, err
}

func (r *run) chargeSave(ctx context.Context) (*outcome, error) {
	if r.item.SavesCharged || (r.item.Source == sourceImport && r.jobDepth == depthText) {
		return nil, nil //nolint:nilnil // no outcome means the next step runs
	}

	ok, err := r.reserve(ctx, quotaSaves, 1, items.Changes{SavesChargedAt: new(time.Now())})
	if err != nil || !ok {
		return lo.Ternary(ok, nil, &outcome{status: statusOverQuota}), err
	}

	r.item.SavesCharged = true

	return nil, nil //nolint:nilnil // see above
}

func (r *run) transcribe(ctx context.Context) (*outcome, error) {
	if r.audio == "" || r.item.Transcript != nil {
		return nil, nil //nolint:nilnil // see above
	}

	if !r.item.AudioCharged {
		seconds := int64(defaultAudioSecond)
		if r.item.AudioSeconds == nil {
			r.w.logger.Warn("audio_seconds_missing", zap.String("item_id", r.itemID))
		} else {
			seconds = int64(*r.item.AudioSeconds)
		}

		ok, err := r.reserve(ctx, quotaAudioSeconds, seconds, items.Changes{AudioChargedAt: new(time.Now())})
		if err != nil || !ok {
			return lo.Ternary(ok, nil, &outcome{status: statusOverQuota}), err
		}

		r.item.AudioCharged = true
	}

	t, err := r.w.ai.Transcribe(ctx, r.audio)
	if err != nil {
		return nil, err
	}

	r.item.Transcript = &t.Text

	return nil, r.w.repo.SaveTranscript(ctx, r.itemID, domain.Transcript{Text: t.Text, Language: t.Language, Seconds: t.Seconds})
}

func (r *run) understand(ctx context.Context) (*outcome, error) {
	if r.item.UnderstoodDepth == depthFull || r.item.UnderstoodDepth == r.depth {
		r.saved = domain.Saved{
			Title: r.item.Title, Summary: r.item.Summary, SummaryOriginal: r.item.SummaryOriginal, OCRText: r.item.OCRText, Tags: r.item.Tags,
		}

		return nil, nil //nolint:nilnil // see above
	}

	autoFile, folders, err := r.autoFileContext(ctx)
	if err != nil {
		return nil, err
	}

	system, user := buildUnderstandPrompt(UnderstandInput{
		AutoFile: autoFile, Folders: folders,
		Platform: r.item.Platform, Title: r.item.Title, AuthorName: r.item.AuthorName, AuthorHandle: r.item.AuthorHandle,
		Community: r.item.Community, SiteName: r.item.SiteName, SourceTags: r.item.SourceTags, SourceSummary: r.item.SourceSummary,
		Caption: r.item.Caption, PageText: r.item.PageText, Transcript: lo.FromPtr(r.item.Transcript), Images: r.frames,
	})

	resp, err := r.w.ai.Complete(ctx, ports.CompleteRequest{
		Model: r.w.cfg.AI.Models.Understand, Purpose: "understand", System: system, Prompt: user, Images: r.frames,
		MaxTokens: understandTokens, JSONSchema: understandSchema,
	})
	if err != nil {
		return nil, err
	}

	if resp.Refused {
		return &outcome{statusNeedsRetry, reasonRefusal}, nil
	}

	var raw understandOut
	if err := json.Unmarshal(resp.JSON, &raw); err != nil {
		return nil, fmt.Errorf("%w: understand output: %w", ports.ErrAIPermanent, err)
	}

	return nil, r.saveUnderstood(ctx, capUnderstand(raw), autoFile)
}

func (r *run) autoFileContext(ctx context.Context) (eligible bool, names []string, err error) {
	eligible, err = r.w.repo.AutoFileEligible(ctx, r.itemID)
	if err != nil || !eligible {
		return false, nil, err
	}

	folders, err := r.w.folders.List(ctx, collections.ListFilter{Limit: promptFolders})
	if err != nil {
		return false, nil, err
	}

	return true, lo.Map(folders.Items, func(c collections.Collection, _ int) string { return c.Name }), nil
}

func (r *run) fileInto(ctx context.Context, name string) error {
	if ok, err := r.w.repo.AutoFileEligible(ctx, r.itemID); err != nil || !ok {
		return err
	}

	if added, err := r.w.folders.AddItemByName(ctx, r.itemID, []string{name}, collections.AddedByAuto); err != nil || added > 0 {
		return err
	}

	n, err := r.w.folders.Count(ctx, collections.ListFilter{Origins: []string{string(collections.AddedByAuto)}})
	if err != nil || n >= maxAutoFolders {
		return err
	}

	if err := r.w.folders.CreateMissing(ctx, []string{name}, collections.AddedByAuto); err != nil {
		return err
	}

	_, err = r.w.folders.AddItemByName(ctx, r.itemID, []string{name}, collections.AddedByAuto)

	return err
}

func (r *run) saveUnderstood(ctx context.Context, u understood, autoFile bool) error {
	keyPoints, err := json.Marshal(u.KeyPoints)
	if err != nil {
		return fmt.Errorf("pipeline: key points: %w", err)
	}

	var structured json.RawMessage

	if u.Structured != nil {
		if structured, err = json.Marshal(u.Structured); err != nil {
			return fmt.Errorf("pipeline: structured: %w", err)
		}
	}

	saved, err := r.w.repo.SaveUnderstood(ctx, r.itemID, domain.Understood{
		Title: u.Title, Summary: u.Summary, Language: u.Language, ContentType: u.ContentType, Depth: r.depth,
		SummaryOriginal: u.SummaryOriginal, OCRText: u.OCRText, KeyPoints: keyPoints, Structured: structured, Tags: u.Tags,
	})
	if err != nil {
		return err
	}

	r.saved = *saved

	if !autoFile || u.Folder == "" {
		return nil
	}

	if err := db.WithGroupTx(ctx, r.w.pool, func(ctx context.Context) error { return r.fileInto(ctx, u.Folder) }); err != nil {
		r.w.logger.Warn("auto_file_failed", zap.String("item_id", r.itemID), zap.Error(err))
	}

	return nil
}

func (r *run) embed(ctx context.Context) (outcome, error) {
	vecs, err := r.w.ai.Embed(ctx, []string{EmbedText(EmbedFields{
		Title: r.saved.Title, Summary: r.saved.Summary, SummaryOriginal: r.saved.SummaryOriginal, Tags: r.saved.Tags,
		Note: r.item.Note, Caption: r.item.Caption, OCRText: r.saved.OCRText, Transcript: lo.FromPtr(r.item.Transcript), PageText: r.item.PageText,
	})}, embedDocument)
	if err != nil {
		return outcome{}, err
	}

	vec, ok := lo.First(vecs)
	if !ok {
		return outcome{}, fmt.Errorf("%w: no embedding returned", ports.ErrAIPermanent)
	}

	r.vec = vec

	return r.ready(), nil
}

func (r *run) finish(ctx context.Context, out outcome) error {
	final := items.Changes{Status: &out.status, Depth: &r.depth, ProcessedAt: new(time.Now())}
	if out.status != statusBlocked {
		final.Error = &out.reason
	}

	err := db.WithGroupTx(ctx, r.w.pool, func(ctx context.Context) error {
		if r.vec != nil {
			if err := r.w.repo.SaveEmbeddings(ctx, r.w.cfg.AI.Models.Embed, []domain.Embedding{{ItemID: r.itemID, Vector: r.vec}}); err != nil {
				return err
			}
		}
		if err := r.change(ctx, final); err != nil {
			return err
		}

		if r.item.Source != sourceTelegram {
			return nil
		}

		return r.w.queue.Insert(ctx, jobs.TelegramItemReady{UserID: r.userID, ItemID: r.itemID}, nil)
	})
	if err != nil {
		return err
	}

	if err := r.w.store.Delete(r.key("")); err != nil {
		r.w.logger.Warn("media_delete_failed", zap.String("item_id", r.itemID), zap.Error(err))
	}

	ms := time.Since(r.start).Milliseconds()
	r.w.logger.Info("item_processed", zap.String("item_id", r.itemID), zap.String("status", out.status), zap.String("depth", r.depth), zap.Int64("duration_ms", ms))
	r.w.analytics.Track(ctx, "item_processed", map[string]any{"status": out.status, "depth": r.depth, "duration_ms": ms})

	return nil
}

func (r *run) settle(ctx context.Context, job *river.Job[jobs.ProcessItem], err error) error {
	var (
		canceled    *rivertype.JobCancelError
		unavailable *ports.AIUnavailableError
	)

	switch {
	case errors.As(err, &canceled):
		return err
	case errors.As(err, &unavailable):
		return r.snooze(ctx, time.Until(unavailable.RetryAt))
	case errors.Is(err, ports.ErrAIDisabled):
		return r.snooze(ctx, disabledSnooze)
	case errors.Is(err, ports.ErrAIPermanent):
		return r.finish(ctx, outcome{statusFailed, reasonAIPermanent})
	case job.Attempt >= job.MaxAttempts:
		if finishErr := r.finish(ctx, outcome{statusFailed, reasonAIUnavailable}); finishErr != nil {
			return errors.Join(err, finishErr)
		}
	}

	return err
}

func (r *run) snooze(ctx context.Context, d time.Duration) error {
	if err := r.change(ctx, items.Changes{Only: types.Only{Statuses: []string{statusProcessing}}, Status: new(statusQueued)}); err != nil {
		return err
	}

	return river.JobSnooze(max(d, minSnooze))
}

const reembedBatch = 64

var errEmbedCount = errors.New("embedding count differs from the texts sent")

type reembedWorker struct {
	river.WorkerDefaults[jobs.Reembed]

	repo  domain.Repository
	items items.Repository
	ai    ports.AIService
	model string
}

func RegisterReembed(repo domain.Repository, itemRepository items.Repository, ai ports.AIService, model string) func(*river.Workers) {
	w := &reembedWorker{repo: repo, items: itemRepository, ai: ai, model: model}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *reembedWorker) Work(ctx context.Context, job *river.Job[jobs.Reembed]) error {
	ctx = types.WithUserID(ctx, job.Args.UserID)

	if len(job.Args.ItemIDs) > 0 {
		return w.reembed(ctx, job.Args.ItemIDs)
	}

	for filter := (items.ListFilter{UnderstoodDepths: []string{depthText, depthFull}, Limit: reembedBatch}); ; {
		page, err := w.items.List(ctx, filter)
		if err != nil {
			return err
		}

		if err := w.reembed(ctx, lo.Map(page.Items, func(c items.Card, _ int) string { return c.ID })); err != nil || !page.HasMore {
			return err
		}

		filter.Cursor = page.NextCursor
	}
}

func (w *reembedWorker) reembed(ctx context.Context, ids []string) error {
	for _, chunk := range lo.Chunk(ids, reembedBatch) {
		batch, err := w.repo.Items(ctx, chunk)
		if err != nil {
			return err
		}

		if err := w.embed(ctx, batch); err != nil {
			return snooze(err)
		}
	}

	return nil
}

func (w *reembedWorker) embed(ctx context.Context, all []domain.Item) error {
	text := func(s domain.Item) string {
		return EmbedText(EmbedFields{
			Title: s.Title, Summary: s.Summary, SummaryOriginal: s.SummaryOriginal, Tags: s.Tags,
			Note: s.Note, Caption: s.Caption, OCRText: s.OCRText, Transcript: lo.FromPtr(s.Transcript), PageText: s.PageText,
		})
	}
	batch := lo.Filter(all, func(s domain.Item, _ int) bool { return text(s) != "" })

	if len(batch) == 0 {
		return nil
	}

	texts := lo.Map(batch, func(s domain.Item, _ int) string { return text(s) })

	vectors, err := w.ai.Embed(ctx, texts, embedDocument)
	if err != nil {
		return err
	}

	if len(vectors) != len(batch) {
		return errEmbedCount
	}

	return w.repo.SaveEmbeddings(ctx, w.model, lo.Map(batch, func(s domain.Item, i int) domain.Embedding {
		return domain.Embedding{ItemID: s.ID, Vector: vectors[i]}
	}))
}

func snooze(err error) error {
	if unavailable, ok := errors.AsType[*ports.AIUnavailableError](err); ok {
		return river.JobSnooze(max(time.Until(unavailable.RetryAt), minSnooze))
	}

	return err
}
