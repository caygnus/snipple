package imports

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/imports"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	maxActive   = 3
	maxFilename = 200
	defaultName = "export"
)

//nolint:gochecknoglobals // a var only so a verification can lower the cap
var maxUpload int64 = 100 << 20

type ImportService interface {
	Create(ctx context.Context, userID uuid.UUID, file Upload, size int64, filename, platformHint string) (domain.Import, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Import, error)
	Get(ctx context.Context, userID uuid.UUID, id string) (domain.Import, error)
	Platforms() []Platform
	IconHandler() http.Handler
}

type importService struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	registry    *sources.Registry
	store       *media.Store
	cfg         *config.Configuration
	analytics   *analytics.Client
	logger      *zap.Logger
}

func NewImportService(p service.Params, riverClient *river.Client[pgx.Tx], registry *sources.Registry, store *media.Store) ImportService {
	return &importService{
		pool: p.Pool, riverClient: riverClient, registry: registry, store: store, cfg: p.Config, analytics: p.Analytics, logger: p.Logger,
	}
}

type Upload interface {
	io.Reader
	io.ReaderAt
}

func storedName(filename string) string {
	name := lo.Substring(path.Base(filename), 0, maxFilename)

	return lo.Ternary(name == "." || name == "/" || name == "", defaultName, name)
}

func (s *importService) Create(ctx context.Context, userID uuid.UUID, file Upload, size int64, filename, platformHint string) (domain.Import, error) {
	head, err := readHead(file, size, sniffBytes)
	if err != nil {
		return domain.Import{}, err
	}

	if !supportedType(head) {
		return domain.Import{}, ierr.New(ierr.CodeUnsupportedFile, "upload a .zip, .json, .ndjson or .csv file")
	}

	name := storedName(filename)

	slug, err := s.detectOrHint(file, size, name, platformHint)
	if err != nil {
		return domain.Import{}, err
	}

	format := formatOf(slug)

	if err := s.checkActive(ctx, userID); err != nil {
		return domain.Import{}, err
	}

	id := types.GenerateUIDWithPrefix(types.PrefixImport)
	dir, key := "imports/"+id+"/", "imports/"+id+"/upload"

	if _, err := s.store.Put(ctx, key, file, maxUpload); err != nil {
		s.discard(dir)

		if errors.Is(err, media.ErrTooLarge) {
			return domain.Import{}, ierr.Wrap(err, ierr.CodeFileTooLarge, "the file is over 100 MB")
		}

		return domain.Import{}, err
	}

	if err := s.insert(ctx, userID, id, slug, format, name, key); err != nil {
		s.discard(dir)

		return domain.Import{}, err
	}

	s.analytics.Track(ctx, userID, "import_started", map[string]any{keyPlatform: slug, "format": format})

	return s.Get(ctx, userID, id)
}

func (s *importService) detectOrHint(file io.ReaderAt, size int64, name, hint string) (string, error) {
	slug, _, err := detect(file, size, name, s.registry)
	if !errors.Is(err, ErrUnrecognised) {
		return slug, err
	}

	if hint == snippleSlug || lo.ContainsBy(parsers(s.registry), func(p parser) bool { return p.slug == hint }) {
		return hint, nil
	}

	return "", ierr.Wrap(err, ierr.CodeUnrecognisedExport, "this file is not a supported export")
}

func (s *importService) checkActive(ctx context.Context, userID uuid.UUID) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := repo.CountActive(ctx, tx)
		if err != nil {
			return err
		}

		if n >= maxActive {
			return ierr.New(ierr.CodeTooManyImports, "finish or wait for your current imports before starting another")
		}

		return nil
	})
}

func (s *importService) insert(ctx context.Context, userID uuid.UUID, id, slug, format, name, key string) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		if err := repo.Insert(ctx, tx, id, slug, format, name, key); err != nil {
			return err
		}

		_, err := s.riverClient.InsertTx(ctx, tx, jobs.ImportFile{UserID: userID, ImportID: id}, nil)

		return err
	})
}

func (s *importService) discard(dir string) {
	if err := s.store.Delete(dir); err != nil {
		s.logger.Warn("import_upload_cleanup_failed", zap.String("dir", dir), zap.Error(err))
	}
}

func (s *importService) list(ctx context.Context, userID uuid.UUID, id string) ([]domain.Import, error) {
	var out []domain.Import

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		rows, err := repo.List(ctx, tx, id)
		out = rows

		return err
	})

	return out, err
}

func (s *importService) List(ctx context.Context, userID uuid.UUID) ([]domain.Import, error) {
	return s.list(ctx, userID, "")
}

func (s *importService) Get(ctx context.Context, userID uuid.UUID, id string) (domain.Import, error) {
	rows, err := s.list(ctx, userID, id)
	if err != nil {
		return domain.Import{}, err
	}

	im, ok := lo.First(rows)
	if !ok {
		return domain.Import{}, ierr.New(ierr.CodeNotFound, "import not found")
	}

	return im, nil
}

const iconPath = "/platform-icons/"

var iconName = regexp.MustCompile(`^[a-z0-9-]+\.svg$`)

type Platform struct {
	Slug    string
	Name    string
	IconURL string
}

func (s *importService) Platforms() []Platform {
	out := lo.Map(s.registry.All(), func(i sources.Info, _ int) Platform {
		return Platform{Slug: i.Slug, Name: i.Name, IconURL: s.cfg.Server.PublicURL + iconPath + i.Slug + ".svg"}
	})

	slices.SortFunc(out, func(a, b Platform) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })

	return out
}

func (s *importService) IconHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("slug")
		if !iconName.MatchString(name) {
			http.NotFound(w, r)

			return
		}

		a, ok := s.registry.Lookup(strings.TrimSuffix(name, ".svg"))
		if !ok {
			http.NotFound(w, r)

			return
		}

		h := w.Header()
		h.Set("Content-Type", "image/svg+xml")
		h.Set("Cache-Control", "public, max-age=86400")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")

		_, _ = w.Write(a.Info().Icon)
	})
}

const (
	sniffBytes  = 512
	headBytes   = 4 << 10
	postFormat  = "snipple.post.v1"
	snippleSlug = "snipple"
)

var ErrUnrecognised = errors.New("not a supported export")

func readHead(r io.ReaderAt, size int64, n int) ([]byte, error) {
	head := make([]byte, min(int64(n), size))

	read, err := r.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	return head[:read], nil
}

func isZip(head []byte) bool { return bytes.HasPrefix(head, []byte("PK\x03\x04")) }

func supportedType(head []byte) bool {
	return isZip(head) || strings.HasPrefix(http.DetectContentType(head), "text/plain; charset=utf-8")
}

type parser struct {
	slug string
	sources.ExportParser
}

func parsers(reg *sources.Registry) []parser {
	return lo.FilterMap(reg.All(), func(info sources.Info, _ int) (parser, bool) {
		a, _ := reg.Lookup(info.Slug)
		p, ok := a.(sources.ExportParser)

		return parser{info.Slug, p}, ok
	})
}

func match(ps []parser, name string, head []byte) (string, bool) {
	p, ok := lo.Find(ps, func(p parser) bool { return p.Detect(name, head) })

	return p.slug, ok
}

func formatOf(slug string) string { return lo.Ternary(slug == snippleSlug, postFormat, slug+"-export") }

func detect(r io.ReaderAt, size int64, filename string, reg *sources.Registry) (slug, format string, err error) {
	head, err := readHead(r, size, headBytes)
	if err != nil {
		return "", "", err
	}

	ps := parsers(reg)

	if isZip(head) {
		slug, ok := detectZip(r, size, ps)

		return slug, formatOf(slug), lo.Ternary(ok, nil, ErrUnrecognised)
	}

	if slug, ok := match(ps, filename, head); ok {
		return slug, formatOf(slug), nil
	}

	if sources.LooksLikePostFile(head) {
		return snippleSlug, postFormat, nil
	}

	return "", "", ErrUnrecognised
}

func detectZip(r io.ReaderAt, size int64, ps []parser) (string, bool) {
	zr, err := openZip(r, size)
	if err != nil {
		return "", false
	}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			continue
		}

		head, _ := io.ReadAll(io.LimitReader(rc, headBytes))
		_ = rc.Close()

		if slug, ok := match(ps, f.Name, head); ok {
			return slug, true
		}
	}

	return "", false
}

const (
	tickInterval = 30 * time.Second
	metaSuffix   = ":meta"
	metaBatch    = 50

	captionPerUser, captionTotal = 20, 100
	batchPerUser, batchTotal     = 50, 200
	singlePerUser, singleTotal   = 10, 40
)

type ImportTickWorker struct {
	river.WorkerDefaults[jobs.ImportTick]

	service *importService
}

func Register(p service.Params, reg *sources.Registry, store *media.Store) func(*river.Workers) {
	s := &importService{pool: p.Pool, registry: reg, store: store, cfg: p.Config, analytics: p.Analytics, logger: p.Logger}

	return func(ws *river.Workers) {
		river.AddWorker(ws, &ImportFileWorker{service: s})
		river.AddWorker(ws, &ImportTickWorker{service: s})
	}
}

func PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{river.NewPeriodicJob(
		river.PeriodicInterval(tickInterval),
		func() (river.JobArgs, *river.InsertOpts) { return jobs.ImportTick{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)}
}

func (w *ImportTickWorker) Work(ctx context.Context, _ *river.Job[jobs.ImportTick]) error {
	var (
		queued   int
		finished []domain.Finished
	)

	err := db.WithSystem(ctx, w.service.pool, func(tx pgx.Tx) error {
		var err error

		if queued, err = w.enqueue(ctx, tx); err != nil {
			return err
		}

		finished, err = repo.FinishImports(ctx, tx)

		return err
	})
	if err != nil {
		return err
	}

	for _, f := range finished {
		w.service.analytics.Track(ctx, f.UserID, "import_finished", map[string]any{keyPlatform: f.Platform, "count": f.Count, "failed": f.Failed})
	}

	w.service.logger.Info("import_tick", zap.Int("queued", queued), zap.Int("finished", len(finished)))

	return nil
}

func (w *ImportTickWorker) lists(ctx context.Context, tx pgx.Tx) (meta, paused []string, err error) {
	keys, err := repo.PausedKeys(ctx, tx)
	if err != nil {
		return nil, nil, err
	}

	slugs := lo.Map(w.service.registry.All(), func(i sources.Info, _ int) string { return i.Slug })

	paused = lo.Filter(slugs, func(s string, _ int) bool { return lo.Contains(keys, s) })
	meta = lo.Filter(slugs, func(s string, _ int) bool {
		a, _ := w.service.registry.Lookup(s)
		_, ok := a.(sources.MetadataSource)

		return ok && !lo.Contains(keys, s+metaSuffix)
	})

	return meta, paused, nil
}

func (w *ImportTickWorker) enqueue(ctx context.Context, tx pgx.Tx) (int, error) {
	meta, paused, err := w.lists(ctx, tx)
	if err != nil {
		return 0, err
	}

	captions, err := repo.NextItems(ctx, tx, captionPerUser, captionTotal, nil, []string{}, true)
	if err != nil {
		return 0, err
	}

	batched, err := repo.NextItems(ctx, tx, batchPerUser, batchTotal, meta, paused, false)
	if err != nil {
		return 0, err
	}

	singles, err := repo.NextItems(ctx, tx, singlePerUser, singleTotal, nil, lo.Uniq(append(append([]string{}, meta...), paused...)), false)
	if err != nil {
		return 0, err
	}

	params := lo.Map(captions, func(p domain.Picked, _ int) river.InsertManyParams {
		return river.InsertManyParams{Args: jobs.ProcessItem{UserID: p.UserID, ItemID: p.ItemID, Depth: "text"}}
	})

	groups := lo.GroupBy(batched, func(p domain.Picked) [2]string { return [2]string{p.UserID.String(), p.Platform} })
	for _, group := range groups {
		for _, chunk := range lo.Chunk(group, metaBatch) {
			params = append(params, river.InsertManyParams{Args: jobs.FetchItem{
				UserID: chunk[0].UserID, Want: string(fetch.WantMetadata),
				ItemIDs: lo.Map(chunk, func(p domain.Picked, _ int) string { return p.ItemID }),
			}})
		}
	}

	params = append(params, lo.Map(singles, func(p domain.Picked, _ int) river.InsertManyParams {
		return river.InsertManyParams{Args: jobs.FetchItem{UserID: p.UserID, ItemIDs: []string{p.ItemID}, Want: string(fetch.WantMetadata)}}
	})...)

	if len(params) == 0 {
		return 0, nil
	}

	_, err = river.ClientFromContext[pgx.Tx](ctx).InsertManyTx(ctx, tx, params)

	return len(params), err
}
