package imports

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/fx"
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

type Service struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	registry    *sources.Registry
	store       *media.Store
	cfg         *config.Configuration
	analytics   *analytics.Client
	logger      *zap.Logger
}

type Params struct {
	fx.In
	service.Params

	RiverClient    *river.Client[pgx.Tx]
	SourceRegistry *sources.Registry
	MediaStore     *media.Store
}

func New(p Params) *Service {
	return &Service{
		pool: p.Pool, riverClient: p.RiverClient, registry: p.SourceRegistry, store: p.MediaStore, cfg: p.Config, analytics: p.Analytics, logger: p.Logger,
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

func (s *Service) Create(ctx context.Context, userID uuid.UUID, file Upload, size int64, filename, platformHint string) (domain.Import, error) {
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

		return domain.Import{}, err //nolint:wrapcheck // an unclassified storage error is a generic 500
	}

	if err := s.insert(ctx, userID, id, slug, format, name, key); err != nil {
		s.discard(dir)

		return domain.Import{}, err
	}

	s.analytics.Track(ctx, userID, "import_started", map[string]any{keyPlatform: slug, "format": format})

	return s.Get(ctx, userID, id)
}

func (s *Service) detectOrHint(file io.ReaderAt, size int64, name, hint string) (string, error) {
	slug, _, err := detect(file, size, name, s.registry)
	if !errors.Is(err, ErrUnrecognised) {
		return slug, err
	}

	if hint == snippleSlug || lo.ContainsBy(parsers(s.registry), func(p parser) bool { return p.slug == hint }) {
		return hint, nil
	}

	return "", ierr.Wrap(err, ierr.CodeUnrecognisedExport, "this file is not a supported export")
}

func (s *Service) checkActive(ctx context.Context, userID uuid.UUID) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := repo.CountActive(ctx, tx)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		if n >= maxActive {
			return ierr.New(ierr.CodeTooManyImports, "finish or wait for your current imports before starting another")
		}

		return nil
	})
}

func (s *Service) insert(ctx context.Context, userID uuid.UUID, id, slug, format, name, key string) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		if err := repo.Insert(ctx, tx, id, slug, format, name, key); err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		_, err := s.riverClient.InsertTx(ctx, tx, jobs.ImportFile{UserID: userID, ImportID: id}, nil)

		return err //nolint:wrapcheck // an unclassified queue error is a generic 500
	})
}

func (s *Service) discard(dir string) {
	if err := s.store.Delete(dir); err != nil {
		s.logger.Warn("import_upload_cleanup_failed", zap.String("dir", dir), zap.Error(err))
	}
}

func (s *Service) list(ctx context.Context, userID uuid.UUID, id string) ([]domain.Import, error) {
	var out []domain.Import

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		rows, err := repo.List(ctx, tx, id)
		out = rows

		return err //nolint:wrapcheck // repository errors are already classified
	})

	return out, err
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Import, error) {
	return s.list(ctx, userID, "")
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID, id string) (domain.Import, error) {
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

func (s *Service) Platforms() []Platform {
	out := lo.Map(s.registry.All(), func(i sources.Info, _ int) Platform {
		return Platform{Slug: i.Slug, Name: i.Name, IconURL: s.cfg.Server.PublicURL + iconPath + i.Slug + ".svg"}
	})

	slices.SortFunc(out, func(a, b Platform) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })

	return out
}

func (s *Service) IconHandler() http.Handler {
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
