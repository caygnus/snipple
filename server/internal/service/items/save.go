package items

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"
	"golang.org/x/time/rate"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/collections"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	maxFolderNames = 20
	statusQueued   = "queued"
)

var retryable = []string{"failed", "needs_retry", "blocked"}

type upload struct {
	form      *dto.UploadItemForm
	frameExts []string
}

type pending struct {
	req     dto.CreateItemRequest
	upload  *upload
	item    domain.NewItem
	names   []string
	info    sources.Info
	hasText bool
	wrote   bool
}

func (s *itemService) SaveURL(ctx context.Context, url, source string) (*ports.SaveResult, error) {
	req := dto.CreateItemRequest{URL: url, Source: source}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	_, res, err := s.save(ctx, req, nil)

	return res, err
}

func (s *itemService) Create(ctx context.Context, req dto.CreateItemRequest) (*domain.Card, *ports.SaveResult, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, err
	}

	if err := s.limiter.check(types.UserID(ctx)); err != nil {
		return nil, nil, err
	}

	return s.save(ctx, req, nil)
}

func (s *itemService) Upload(ctx context.Context, form *dto.UploadItemForm) (*domain.Card, *ports.SaveResult, error) {
	req, err := form.Item()
	if err != nil {
		return nil, nil, err
	}

	if err := req.Validate(); err != nil {
		return nil, nil, err
	}

	if err := form.Validate(); err != nil {
		return nil, nil, err
	}

	frameExts, err := checkMedia(form)
	if err != nil {
		return nil, nil, err
	}

	if err := s.limiter.check(types.UserID(ctx)); err != nil {
		return nil, nil, err
	}

	return s.save(ctx, *req, &upload{form: form, frameExts: frameExts})
}

func (s *itemService) save(ctx context.Context, req dto.CreateItemRequest, up *upload) (card *domain.Card, res *ports.SaveResult, err error) {
	p, err := s.prepare(req, up)
	if err != nil {
		return nil, nil, err
	}

	err = db.WithGroupTx(ctx, s.pool, func(ctx context.Context) (err error) {
		card, res, err = s.saveIn(ctx, p)

		return err
	})
	if err != nil {
		if p.wrote {
			if delErr := s.store.Delete("items/" + p.item.ID + "/"); delErr != nil {
				s.logger.Warn("save_media_cleanup_failed", zap.String("item_id", p.item.ID))
			}
		}

		return nil, nil, err
	}

	s.logger.Info("item_saved", zap.String("item_id", res.ItemID), zap.String("platform", p.item.Platform),
		zap.String("source", p.item.Source), zap.Bool("duplicate", res.Duplicate),
		zap.Bool("requeued", res.Requeued), zap.Bool("restored", res.Restored))

	if !res.Duplicate || res.Restored {
		s.analytics.Track(ctx, "item_saved", map[string]any{"platform": p.item.Platform, "source": p.item.Source})
	}

	return card, res, nil
}

func (s *itemService) prepare(req dto.CreateItemRequest, up *upload) (*pending, error) {
	post, ref, err := sources.Normalize(req.SavedPost, s.registry)
	switch {
	case errors.Is(err, sources.ErrInvalidPlatform):
		return nil, ierr.Wrap(err, ierr.CodeBadPlatform, "platform must be a lowercase slug")
	case err != nil:
		return nil, ierr.Wrap(err, ierr.CodeBadURL, "url is not a public http(s) address")
	}

	cols := domain.ColumnsOf(post)
	cols.ThumbnailURL = req.ThumbnailURL

	var info sources.Info
	if a, known := s.registry.Lookup(post.Platform); known {
		info = a.Info()
	}

	return &pending{
		req:    req,
		upload: up,
		item: domain.NewItem{
			ID: types.GenerateUIDWithPrefix(types.PrefixItem), URL: ref.Original, CanonicalURL: ref.Canonical,
			Platform: post.Platform, Source: req.Source, Columns: cols,
		},
		names:   folderNames(post.Collections),
		info:    info,
		hasText: post.Text != "" || post.Summary != "" || post.Transcript != "",
	}, nil
}

func (s *itemService) saveIn(ctx context.Context, p *pending) (*domain.Card, *ports.SaveResult, error) {
	card, duplicate, err := s.repo.Create(ctx, p.item)
	if err != nil {
		return nil, nil, err
	}

	res := &ports.SaveResult{ItemID: p.item.ID, Status: statusQueued, Title: p.req.Title}

	if duplicate {
		if card, res, err = s.refill(ctx, p); err != nil {
			return nil, nil, err
		}
	}

	if err := s.file(ctx, p, res.ItemID); err != nil {
		return nil, nil, err
	}

	if !duplicate || res.Requeued {
		if err := s.enqueue(ctx, p); err != nil {
			return nil, nil, err
		}
	}

	return card, res, nil
}

func (s *itemService) file(ctx context.Context, p *pending, itemID string) error {
	if folderID := string(p.req.CollectionID); folderID != "" {
		if _, err := s.folders.AddItems(ctx, folderID, []string{itemID}); err != nil {
			return err
		}
	}

	if len(p.names) == 0 {
		return nil
	}

	if err := s.folders.CreateMissing(ctx, p.names, collections.AddedByUser); err != nil {
		return err
	}

	_, err := s.folders.AddItemByName(ctx, itemID, p.names, collections.AddedByUser)

	return err
}

func (s *itemService) refill(ctx context.Context, p *pending) (*domain.Card, *ports.SaveResult, error) {
	ex, err := s.repo.LockByCanonicalURL(ctx, p.item.CanonicalURL)
	if err != nil {
		return nil, nil, err
	}

	requeue, restore := lo.Contains(retryable, ex.Status), ex.RecordStatus == types.RecordArchived

	card, err := s.repo.Fill(ctx, ex.ID, p.item.Columns, restore, requeue)
	if err != nil {
		return nil, nil, err
	}

	p.item.ID, p.hasText = ex.ID, p.hasText || ex.HasText

	return card, &ports.SaveResult{
		ItemID: ex.ID, Duplicate: true, Requeued: requeue, Restored: restore,
		Status: lo.Ternary(requeue, statusQueued, ex.Status), Title: cmp.Or(ex.Title, p.req.Title),
	}, nil
}

func (s *itemService) enqueue(ctx context.Context, p *pending) error {
	hasAudio, hasFrames := false, false

	if p.upload != nil {
		hasAudio, hasFrames = p.upload.form.Audio.IsSet, len(p.upload.form.Frames) > 0
		p.wrote = true

		if err := s.writeMedia(ctx, p.item.ID, p.upload); err != nil {
			return err
		}
	}

	return s.queue.Insert(ctx, firstJob(types.UserID(ctx), p, hasAudio, hasFrames), nil)
}

func folderNames(names []string) []string {
	names = lo.Compact(lo.Map(names, func(n string, _ int) string { return strings.TrimSpace(n) }))

	return lo.Slice(lo.UniqBy(names, strings.ToLower), 0, maxFolderNames)
}

func firstJob(userID uuid.UUID, p *pending, hasAudio, hasFrames bool) river.JobArgs { //nolint:ireturn // River takes any job args
	itemID := p.item.ID

	switch {
	case hasAudio:
		return jobs.FetchItem{UserID: userID, ItemIDs: []string{itemID}, Want: "prepare", Live: true}
	case hasFrames || (p.hasText && !p.info.HasMedia):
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

func (l *limiter) check(userID uuid.UUID) error {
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

	if !u.r.AllowN(now, 1) {
		return ierr.New(ierr.CodeRateLimited, "too many saves, try again in a minute")
	}

	return nil
}

const sniffBytes = 512

var (
	frameExts  = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}
	audioTypes = []string{"video/mp4", "video/webm", "application/ogg"}
)

func checkMedia(form *dto.UploadItemForm) (frameExts []string, err error) {
	if form.Audio.IsSet {
		if err := checkAudio(form.Audio); err != nil {
			return nil, err
		}
	}

	return frameExtensions(form.Frames)
}

func checkAudio(r io.ReadSeeker) error {
	head, err := sniff(r)
	if err != nil {
		return err
	}

	if !isAudio(head) {
		return ierr.New(ierr.CodeUnsupportedMedia, "audio must be an audio or MP4 file")
	}

	return nil
}

func frameExtensions(frames []huma.FormFile) ([]string, error) {
	exts := make([]string, 0, len(frames))

	for _, f := range frames {
		head, err := sniff(f)
		if err != nil {
			return nil, err
		}

		ext, ok := frameExts[http.DetectContentType(head)]
		if !ok {
			return nil, ierr.New(ierr.CodeUnsupportedMedia, "frames must be JPEG, PNG or WebP images")
		}

		exts = append(exts, ext)
	}

	return exts, nil
}

func sniff(r io.ReadSeeker) ([]byte, error) {
	head := make([]byte, sniffBytes)

	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read upload head: %w", err)
	}

	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind upload: %w", err)
	}

	return head[:n], nil
}

func isAudio(head []byte) bool {
	t := http.DetectContentType(head)

	return strings.HasPrefix(t, "audio/") || lo.Contains(audioTypes, t) || (len(head) >= 8 && bytes.Equal(head[4:8], []byte("ftyp")))
}

func (s *itemService) writeMedia(ctx context.Context, itemID string, up *upload) error {
	if up.form.Audio.IsSet {
		if err := s.put(ctx, "items/"+itemID+"/upload-audio", up.form.Audio, dto.MaxAudioBytes, ierr.CodeAudioTooLarge); err != nil {
			return err
		}
	}

	for i, f := range up.form.Frames {
		if err := s.put(ctx, fmt.Sprintf("items/%s/frame-%d.%s", itemID, i+1, up.frameExts[i]), f, dto.MaxFrameBytes, ierr.CodeFrameTooLarge); err != nil {
			return err
		}
	}

	return nil
}

func (s *itemService) put(ctx context.Context, key string, r io.Reader, maxBytes int64, tooLarge ierr.Code) error {
	_, err := s.store.Put(ctx, key, r, maxBytes)
	if errors.Is(err, media.ErrTooLarge) {
		return ierr.Wrap(err, tooLarge, "upload is too large")
	}

	return err
}
