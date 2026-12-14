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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	domain "github.com/omkar273/snipple/server/internal/domain/pipeline"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/pipeline"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/quota"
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

	reasonNoContent     = "no_content"
	reasonRefusal       = "refusal"
	reasonAIUnavailable = "ai_unavailable"
	reasonAIPermanent   = "ai_permanent"

	quotaSaves        ports.QuotaKind = "saves"
	quotaAudioSeconds ports.QuotaKind = "audio_seconds"
	embedDocument     ports.EmbedKind = "document"

	maxAutoFolders     = 50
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

	pool   *pgxpool.Pool
	ai     ports.AI
	quota  *quota.Service
	store  *media.Store
	reg    *sources.Registry
	cfg    *config.Configuration
	an     *analytics.Client
	logger *zap.Logger
}

func newProcessWorker(
	pool *pgxpool.Pool, ai ports.AI, q *quota.Service, store *media.Store, reg *sources.Registry,
	cfg *config.Configuration, an *analytics.Client, logger *zap.Logger,
) *processWorker {
	return &processWorker{pool: pool, ai: ai, quota: q, store: store, reg: reg, cfg: cfg, an: an, logger: logger}
}

func Register(p service.Params, ai ports.AI, q *quota.Service, store *media.Store, reg *sources.Registry) func(*river.Workers) {
	w := newProcessWorker(p.Pool, ai, q, store, reg, p.Config, p.Analytics, p.Logger)

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (*processWorker) Timeout(*river.Job[jobs.ProcessItem]) time.Duration { return workTimeout }

func (w *processWorker) Work(ctx context.Context, job *river.Job[jobs.ProcessItem]) error {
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

func (r *run) tx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	return db.WithUser(ctx, r.w.pool, r.userID, fn) //nolint:wrapcheck // the job logger records the failure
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
	err := r.tx(ctx, func(tx pgx.Tx) error {
		item, err := repo.LoadItem(ctx, tx, r.userID, r.itemID)
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		r.item = item

		return repo.SetProcessing(ctx, tx, r.userID, r.itemID)
	})
	if errors.Is(err, repo.ErrItemNotFound) {
		return river.JobCancel(err)
	}

	r.wasBlocked = r.item.Status == statusBlocked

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
		return err //nolint:wrapcheck // the key is built from an item id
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
			return err //nolint:wrapcheck // see above
		}

		b, err := os.ReadFile(path) //nolint:gosec // the path is built from a validated key
		if err != nil {
			return fmt.Errorf("pipeline: read frame: %w", err)
		}

		r.frames = append(r.frames, b)
	}

	audio, err := r.w.store.Path(r.key(audioFile))
	if err != nil {
		return err //nolint:wrapcheck // see above
	}

	if _, err := os.Stat(audio); err == nil {
		r.audio = audio
	}

	return nil
}

func (r *run) hasMedia() bool {
	a, known := r.w.reg.Lookup(r.item.Platform)

	return known && a.Info().HasMedia
}

func (r *run) hasContent() bool {
	return r.audio != "" || len(r.frames) > 0 || r.item.Caption != "" || r.item.SourceSummary != "" || r.item.PageText != "" ||
		(r.item.Transcript != nil && *r.item.Transcript != "")
}

func (r *run) reserve(ctx context.Context, kind ports.QuotaKind, n int64, mark func(context.Context, pgx.Tx, uuid.UUID, string) error) (bool, error) {
	var ok bool

	err := r.tx(ctx, func(tx pgx.Tx) error {
		var err error

		if ok, err = r.w.quota.ReserveTx(ctx, tx, r.userID, kind, n); err != nil || !ok {
			return err //nolint:wrapcheck // see above
		}

		return mark(ctx, tx, r.userID, r.itemID)
	})

	return ok, err
}

func (r *run) chargeSave(ctx context.Context) (*outcome, error) {
	if r.item.SavesCharged || (r.item.Source == sourceImport && r.jobDepth == depthText) {
		return nil, nil //nolint:nilnil // no outcome means the next step runs
	}

	ok, err := r.reserve(ctx, quotaSaves, 1, repo.MarkSavesCharged)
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

		ok, err := r.reserve(ctx, quotaAudioSeconds, seconds, repo.MarkAudioCharged)
		if err != nil || !ok {
			return lo.Ternary(ok, nil, &outcome{status: statusOverQuota}), err
		}

		r.item.AudioCharged = true
	}

	t, err := r.w.ai.Transcribe(ctx, r.audio, r.userID)
	if err != nil {
		return nil, err //nolint:wrapcheck // settle classifies AI errors
	}

	err = r.tx(ctx, func(tx pgx.Tx) error {
		return repo.SaveTranscript(ctx, tx, r.userID, r.itemID, domain.Transcript{Text: t.Text, Language: t.Language, Seconds: t.Seconds})
	})
	r.item.Transcript = &t.Text

	return nil, err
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
		MaxTokens: understandTokens, JSONSchema: understandSchema, UserID: r.userID,
	})
	if err != nil {
		return nil, err //nolint:wrapcheck // settle classifies AI errors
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

func (r *run) autoFileContext(ctx context.Context) (eligible bool, folders []string, err error) { //nolint:nonamedreturns // named results tell the two apart
	err = r.tx(ctx, func(tx pgx.Tx) error {
		if eligible, err = repo.AutoFileEligible(ctx, tx, r.userID, r.itemID); err != nil || !eligible {
			return err //nolint:wrapcheck // see above
		}

		folders, err = repo.ActiveFolderNames(ctx, tx, r.userID)

		return err //nolint:wrapcheck // see above
	})

	return eligible, folders, err
}

func (r *run) autoFile(ctx context.Context, tx pgx.Tx, name string) {
	sp, err := tx.Begin(ctx)
	if err == nil {
		if err = r.fileInto(ctx, sp, name); err != nil {
			_ = sp.Rollback(ctx)
		} else {
			err = sp.Commit(ctx)
		}
	}

	if err != nil {
		r.w.logger.Warn("auto_file_failed", zap.String("item_id", r.itemID), zap.Error(err))
	}
}

func (r *run) fileInto(ctx context.Context, tx pgx.Tx, name string) error {
	if ok, err := repo.AutoFileEligible(ctx, tx, r.userID, r.itemID); err != nil || !ok {
		return err //nolint:wrapcheck // the caller logs it
	}

	if linked, err := repo.LinkAutoFolder(ctx, tx, r.userID, r.itemID, name); err != nil || linked {
		return err //nolint:wrapcheck // see above
	}

	n, err := repo.CountAutoFolders(ctx, tx, r.userID)
	if err != nil || n >= maxAutoFolders {
		return err //nolint:wrapcheck // see above
	}

	if err := repo.InsertAutoFolder(ctx, tx, r.userID, types.GenerateUIDWithPrefix(types.PrefixFolder), name); err != nil {
		return err //nolint:wrapcheck // see above
	}

	_, err = repo.LinkAutoFolder(ctx, tx, r.userID, r.itemID, name)

	return err //nolint:wrapcheck // see above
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

	return r.tx(ctx, func(tx pgx.Tx) error {
		saved, err := repo.SaveUnderstood(ctx, tx, r.userID, r.itemID, domain.Understood{
			Title: u.Title, Summary: u.Summary, Language: u.Language, ContentType: u.ContentType, Depth: r.depth,
			SummaryOriginal: u.SummaryOriginal, OCRText: u.OCRText, KeyPoints: keyPoints, Structured: structured, Tags: u.Tags,
		})
		r.saved = saved

		if err == nil && autoFile && u.Folder != "" {
			r.autoFile(ctx, tx, u.Folder)
		}

		return err //nolint:wrapcheck // see above
	})
}

func (r *run) embed(ctx context.Context) (outcome, error) {
	vecs, err := r.w.ai.Embed(ctx, []string{EmbedText(EmbedFields{
		Title: r.saved.Title, Summary: r.saved.Summary, SummaryOriginal: r.saved.SummaryOriginal, Tags: r.saved.Tags,
		Note: r.item.Note, Caption: r.item.Caption, OCRText: r.saved.OCRText, Transcript: lo.FromPtr(r.item.Transcript), PageText: r.item.PageText,
	})}, embedDocument)
	if err != nil {
		return outcome{}, err //nolint:wrapcheck // settle classifies AI errors
	}

	vec, ok := lo.First(vecs)
	if !ok {
		return outcome{}, fmt.Errorf("%w: no embedding returned", ports.ErrAIPermanent)
	}

	r.vec = vec

	return r.ready(), nil
}

func (r *run) finish(ctx context.Context, out outcome) error {
	err := r.tx(ctx, func(tx pgx.Tx) error {
		if r.vec != nil {
			if err := repo.UpsertEmbedding(ctx, tx, r.userID, r.itemID, r.w.cfg.AI.Models.Embed, r.vec); err != nil {
				return err //nolint:wrapcheck // see above
			}
		}

		if err := repo.Finalize(ctx, tx, r.userID, r.itemID, out.status, out.reason, r.depth); err != nil {
			return err //nolint:wrapcheck // see above
		}

		if r.item.Source != sourceTelegram {
			return nil
		}

		_, err := river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, jobs.TelegramItemReady{UserID: r.userID, ItemID: r.itemID}, nil)

		return err //nolint:wrapcheck // see above
	})
	if err != nil {
		return err
	}

	if err := r.w.store.Delete(r.key("")); err != nil {
		r.w.logger.Warn("media_delete_failed", zap.String("item_id", r.itemID), zap.Error(err))
	}

	ms := time.Since(r.start).Milliseconds()
	r.w.logger.Info("item_processed", zap.String("item_id", r.itemID), zap.String("status", out.status), zap.String("depth", r.depth), zap.Int64("duration_ms", ms))
	r.w.an.Track(ctx, r.userID, "item_processed", map[string]any{"status": out.status, "depth": r.depth, "duration_ms": ms})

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
	if err := r.tx(ctx, func(tx pgx.Tx) error { return repo.RequeueProcessing(ctx, tx, r.userID, r.itemID) }); err != nil {
		return err
	}

	return river.JobSnooze(max(d, minSnooze))
}
