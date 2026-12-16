package imports

import (
	"archive/zip"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"maps"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/imports"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	keyPlatform   = "platform"
	fileTimeout   = 5 * time.Minute
	maxPosts      = 20_000
	itemBatch     = 1_000
	linkBatch     = 5_000
	statusParsing = "parsing"

	statusUploaded = "uploaded"
	statusFailed   = "failed"

	messageNoPosts  = "We couldn't find any saved posts in this file."
	messageTooBig   = "This export is too big to read. Export only your saved items and try again."
	messageExpired  = "The upload expired. Please upload the file again."
	messageInternal = "Something went wrong reading this file. Please try again."
)

var (
	errTooManyPosts  = errors.New("imports: too many posts")
	errNoPosts       = errors.New("imports: no posts found")
	errUploadExpired = errors.New("imports: upload expired")
)

type ImportFileWorker struct {
	river.WorkerDefaults[jobs.ImportFile]

	service *importService
}

func (*ImportFileWorker) Timeout(*river.Job[jobs.ImportFile]) time.Duration { return fileTimeout }

func (w *ImportFileWorker) Work(ctx context.Context, job *river.Job[jobs.ImportFile]) error {
	a := job.Args

	work, err := w.claim(ctx, a)
	if errors.Is(err, repo.ErrGone) {
		return river.JobCancel(err)
	}

	if err != nil || work.Status == "" {
		return err
	}

	err = w.run(ctx, a, *work)
	if err == nil {
		return nil
	}

	if message := failMessage(err); message != "" {
		return w.fail(ctx, a, *work, message)
	}

	if job.Attempt < job.MaxAttempts {
		return err
	}

	w.service.analytics.CaptureError(ctx, err, map[string]string{"kind": "import_file", keyPlatform: work.Platform})

	return w.fail(ctx, a, *work, messageInternal)
}

func failMessage(err error) string {
	switch {
	case errors.Is(err, errNoPosts):
		return messageNoPosts
	case errors.Is(err, errTooManyPosts), errors.Is(err, errExportTooLarge):
		return messageTooBig
	case errors.Is(err, errUploadExpired):
		return messageExpired
	}

	return ""
}

func (w *ImportFileWorker) claim(ctx context.Context, a jobs.ImportFile) (*domain.Work, error) {
	var work domain.Work

	err := db.WithUser(ctx, w.service.pool, a.UserID, func(tx pgx.Tx) error {
		loaded, err := repo.Load(ctx, tx, a.ImportID)
		if err != nil {
			return err
		}

		if loaded.Status != statusUploaded && loaded.Status != statusParsing {
			return nil
		}

		work = *loaded

		return repo.SetStatus(ctx, tx, a.ImportID, statusParsing, "")
	})
	if err != nil {
		return nil, err
	}

	return &work, nil
}

func (w *ImportFileWorker) fail(ctx context.Context, a jobs.ImportFile, work domain.Work, message string) error {
	err := db.WithUser(ctx, w.service.pool, a.UserID, func(tx pgx.Tx) error {
		return repo.SetStatus(ctx, tx, a.ImportID, statusFailed, message)
	})
	if err != nil {
		return err
	}

	w.service.logger.Warn("import_failed", zap.String("import_id", a.ImportID), zap.String(keyPlatform, work.Platform), zap.String("reason", message))
	w.service.analytics.Track(ctx, a.UserID, "import_finished", map[string]any{keyPlatform: work.Platform, "count": 0, "failed": 0})

	return nil
}

type tally struct{ found, inserted, restored, collections int }

func (w *ImportFileWorker) run(ctx context.Context, a jobs.ImportFile, work domain.Work) error {
	entries, found, err := w.parse(ctx, work)
	if err != nil {
		return err
	}

	t, err := w.persist(ctx, a, entries)
	if err != nil {
		return err
	}

	t.found = found
	w.cleanup(ctx, a)

	w.service.logger.Info("import_parsed",
		zap.String("import_id", a.ImportID), zap.String(keyPlatform, work.Platform), zap.Int("found", t.found),
		zap.Int("inserted", t.inserted), zap.Int("restored", t.restored), zap.Int("skipped", t.found-t.inserted-t.restored),
		zap.Int("collections", t.collections))

	return nil
}

func (w *ImportFileWorker) parse(ctx context.Context, work domain.Work) ([]entry, int, error) {
	if work.UploadPath == "" {
		return nil, 0, errUploadExpired
	}

	f, err := w.service.store.Open(work.UploadPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, errUploadExpired
	}

	if err != nil {
		return nil, 0, err
	}

	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}

	fsys, err := w.fsys(f, info.Size(), work.Filename)
	if err != nil {
		return nil, 0, err
	}

	c := &collector{registry: w.service.registry, byURL: map[string]int{}}

	if err := w.read(ctx, fsys, work, c.add); err != nil {
		return nil, 0, err
	}

	if len(c.entries) == 0 {
		return nil, 0, errNoPosts
	}

	return c.entries, c.found, nil
}

func (*ImportFileWorker) fsys(f io.ReaderAt, size int64, name string) (*limitFS, error) {
	head, err := readHead(f, size, sniffBytes)
	if err != nil {
		return nil, err
	}

	if !isZip(head) {
		return newFileFS(f, size, name), nil
	}

	zr, err := openZip(f, size)
	if errors.Is(err, errExportTooLarge) {
		return nil, err
	}

	if err != nil {
		return nil, errNoPosts
	}

	return newZipFS(zr), nil
}

func (w *ImportFileWorker) read(ctx context.Context, fsys *limitFS, work domain.Work, emit func(sources.SavedPost) error) error {
	if work.Format == postFormat {
		if fsys.zip != nil {
			return errNoPosts
		}

		r, err := fsys.Open(fsys.name)
		if err != nil {
			return err
		}

		defer func() { _ = r.Close() }()

		return sources.ParsePostFile(r, emit)
	}

	a, _ := w.service.registry.Lookup(work.Platform)

	p, ok := a.(sources.ExportParser)
	if !ok {
		return errNoPosts
	}

	return p.Parse(ctx, fsys, emit)
}

type entry struct {
	canonical string
	post      sources.SavedPost
}

type collector struct {
	registry *sources.Registry
	byURL    map[string]int
	entries  []entry
	found    int
}

func (c *collector) add(p sources.SavedPost) error {
	c.found++

	if c.found > maxPosts {
		return errTooManyPosts
	}

	p, ref, err := sources.Normalize(p, c.registry)
	if err != nil {
		return nil //nolint:nilerr // a post that does not normalise is skipped and counted
	}

	p = clampPost(p)

	i, seen := c.byURL[ref.Canonical]
	if !seen {
		c.byURL[ref.Canonical] = len(c.entries)
		c.entries = append(c.entries, entry{canonical: ref.Canonical, post: p})

		return nil
	}

	first := &c.entries[i].post
	first.Collections = lo.Uniq(append(first.Collections, p.Collections...))

	if p.SavedAt != nil && (first.SavedAt == nil || p.SavedAt.Before(*first.SavedAt)) {
		first.SavedAt = p.SavedAt
	}

	return nil
}

func cut(s string, n uint) string { return lo.Substring(s, 0, n) }

func clampPost(p sources.SavedPost) sources.SavedPost {
	p.Title = cut(p.Title, 500)
	p.Text = cut(p.Text, 200_000)
	p.Transcript = cut(p.Transcript, 200_000)
	p.Summary = cut(p.Summary, 2_000)
	p.Tags = lo.Map(lo.Slice(p.Tags, 0, 50), func(t string, _ int) string { return cut(t, 100) })
	p.Collections = lo.FilterMap(lo.Slice(p.Collections, 0, 20), func(c string, _ int) (string, bool) {
		c = cut(strings.TrimSpace(c), 100)

		return c, c != ""
	})
	p.Media = lo.Slice(p.Media, 0, 20)
	p.Captions = lo.Slice(p.Captions, 0, 10)

	return p
}

func (w *ImportFileWorker) persist(ctx context.Context, a jobs.ImportFile, entries []entry) (tally, error) {
	var t tally

	err := db.WithUser(ctx, w.service.pool, a.UserID, func(tx pgx.Tx) error {
		t = tally{}

		if err := insertItems(ctx, tx, a, entries, &t); err != nil {
			return err
		}

		if err := fileFolders(ctx, tx, entries, &t); err != nil {
			return err
		}

		return repo.MarkRunning(ctx, tx, a.ImportID, t.inserted)
	})

	return t, err
}

func insertItems(ctx context.Context, tx pgx.Tx, a jobs.ImportFile, entries []entry, t *tally) error {
	for _, batch := range lo.Chunk(entries, itemBatch) {
		rows := lo.Map(batch, func(e entry, _ int) items.NewItem {
			return items.NewItem{
				ID: types.GenerateUIDWithPrefix(types.PrefixItem), URL: e.post.URL, CanonicalURL: e.canonical,
				Platform: e.post.Platform, Columns: items.ColumnsOf(e.post),
			}
		})

		placed, err := repo.InsertItems(ctx, tx, a.ImportID, rows)
		if err != nil {
			return err
		}

		restored := lo.CountBy(placed, func(p domain.Placed) bool { return p.Restored })
		t.restored += restored
		t.inserted += len(placed) - restored
	}

	return nil
}

type link struct{ folder, item string }

func fileFolders(ctx context.Context, tx pgx.Tx, entries []entry, t *tally) error {
	spellings := lo.Uniq(lo.FlatMap(entries, func(e entry, _ int) []string { return e.post.Collections }))
	if len(spellings) == 0 {
		return nil
	}

	names := lo.UniqBy(spellings, strings.ToLower)
	t.collections = len(names)

	newIDs := lo.Map(names, func(_ string, _ int) string { return types.GenerateUIDWithPrefix(types.PrefixFolder) })
	if err := repo.InsertFolders(ctx, tx, newIDs, names); err != nil {
		return err
	}

	folderIDs, err := repo.FolderIDs(ctx, tx, spellings)
	if err != nil {
		return err
	}

	itemIDs := map[string]string{}

	for _, batch := range lo.Chunk(entries, itemBatch) {
		ids, err := repo.ActiveItemIDs(ctx, tx, lo.Map(batch, func(e entry, _ int) string { return e.canonical }))
		if err != nil {
			return err
		}

		maps.Copy(itemIDs, ids)
	}

	links := lo.FlatMap(entries, func(e entry, _ int) []link {
		return lo.FilterMap(e.post.Collections, func(c string, _ int) (link, bool) {
			folder, okFolder := folderIDs[c]
			item, okItem := itemIDs[e.canonical]

			return link{folder, item}, okFolder && okItem
		})
	})

	for _, batch := range lo.Chunk(links, linkBatch) {
		err := repo.LinkItems(ctx, tx, lo.Map(batch, func(l link, _ int) string { return l.folder }), lo.Map(batch, func(l link, _ int) string { return l.item }))
		if err != nil {
			return err
		}
	}

	return nil
}

func (w *ImportFileWorker) cleanup(ctx context.Context, a jobs.ImportFile) {
	if err := w.service.store.Delete("imports/" + a.ImportID + "/"); err != nil {
		w.service.logger.Warn("import_upload_cleanup_failed", zap.String("import_id", a.ImportID), zap.Error(err))
	}

	err := db.WithUser(ctx, w.service.pool, a.UserID, func(tx pgx.Tx) error { return repo.ClearUpload(ctx, tx, a.ImportID) })
	if err != nil {
		w.service.logger.Warn("import_upload_clear_failed", zap.String("import_id", a.ImportID), zap.Error(err))
	}
}

const (
	maxEntryBytes = 64 << 20
	maxTotalBytes = 256 << 20
	maxOpens      = 500
	maxZipEntries = 10_000

	eocdSize      = 22
	eocdMaxBack   = eocdSize + 1<<16
	eocdCountAt   = 10
	eocdCommentAt = 20
	zip64Count    = 0xFFFF
	eocdSignature = "PK\x05\x06"
	opOpen        = "open"
)

var errExportTooLarge = errors.New("imports: export too large")

type limitFS struct {
	zip  *zip.Reader
	name string
	data *io.SectionReader

	opens int
	total int64
}

func openZip(r io.ReaderAt, size int64) (*zip.Reader, error) {
	if size > eocdSize {
		tail := make([]byte, min(size, eocdMaxBack))

		if _, err := r.ReadAt(tail, size-int64(len(tail))); err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}

		if n := entryCount(tail); n == zip64Count || n > maxZipEntries {
			return nil, errExportTooLarge
		}
	}

	return zip.NewReader(r, size)
}

func entryCount(tail []byte) int {
	for i := len(tail) - eocdSize; i >= 0; i-- {
		if string(tail[i:i+len(eocdSignature)]) != eocdSignature {
			continue
		}

		if comment := int(binary.LittleEndian.Uint16(tail[i+eocdCommentAt:])); i+eocdSize+comment <= len(tail) {
			return int(binary.LittleEndian.Uint16(tail[i+eocdCountAt:]))
		}
	}

	return 0
}

func newZipFS(zr *zip.Reader) *limitFS { return &limitFS{zip: zr} }

func newFileFS(r io.ReaderAt, size int64, name string) *limitFS {
	if !fs.ValidPath(name) || name == "." {
		name = defaultName
	}

	return &limitFS{name: name, data: io.NewSectionReader(r, 0, size)}
}

func (l *limitFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: opOpen, Path: name, Err: fs.ErrInvalid}
	}

	f, err := l.open(name)
	if err != nil {
		return nil, err
	}

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return f, err
	}

	l.opens++

	if l.opens > maxOpens || info.Size() < 0 || info.Size() > maxEntryBytes {
		_ = f.Close()

		return nil, &fs.PathError{Op: opOpen, Path: name, Err: errExportTooLarge}
	}

	return &guardedFile{File: f, fs: l}, nil
}

func (l *limitFS) open(name string) (fs.File, error) {
	if l.zip != nil {
		return l.zip.Open(name)
	}

	switch name {
	case ".":
		return &rootDir{fs: l}, nil
	case l.name:
		return &plainFile{info: fileInfo{name: l.name, size: l.data.Size()}, SectionReader: io.NewSectionReader(l.data, 0, l.data.Size())}, nil
	}

	return nil, &fs.PathError{Op: opOpen, Path: name, Err: fs.ErrNotExist}
}

type guardedFile struct {
	fs.File

	fs   *limitFS
	read int64
}

func (g *guardedFile) Read(p []byte) (int, error) {
	n, err := g.File.Read(p)
	g.read += int64(n)
	g.fs.total += int64(n)

	if g.read > maxEntryBytes || g.fs.total > maxTotalBytes {
		return 0, errExportTooLarge
	}

	return n, err
}

type fileInfo struct {
	name string
	size int64
	dir  bool
}

func (i fileInfo) Name() string     { return i.name }
func (i fileInfo) Size() int64      { return i.size }
func (fileInfo) ModTime() time.Time { return time.Time{} }
func (i fileInfo) IsDir() bool      { return i.dir }
func (fileInfo) Sys() any           { return nil }

func (i fileInfo) Mode() fs.FileMode {
	if i.dir {
		return fs.ModeDir | 0o555
	}

	return 0o444
}

type plainFile struct {
	*io.SectionReader

	info fileInfo
}

func (f *plainFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (*plainFile) Close() error                 { return nil }

type rootDir struct {
	fs   *limitFS
	done bool
}

func (*rootDir) Read([]byte) (int, error)   { return 0, io.EOF }
func (*rootDir) Close() error               { return nil }
func (*rootDir) Stat() (fs.FileInfo, error) { return fileInfo{name: ".", dir: true}, nil }

func (d *rootDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if d.done {
		return nil, lo.Ternary(n > 0, io.EOF, nil)
	}

	d.done = true

	return []fs.DirEntry{fs.FileInfoToDirEntry(fileInfo{name: d.fs.name, size: d.fs.data.Size()})}, nil
}
