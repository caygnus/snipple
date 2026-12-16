package imports

import (
	"archive/zip"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"strings"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/collections"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	ierr "github.com/omkar273/snipple/server/internal/errors"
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
	statusRunning  = "running"
	statusFailed   = "failed"

	messageNoPosts  = "We couldn't find any saved posts in this file."
	messageTooBig   = "This export is too big to read. Export only your saved items and try again."
	messageExpired  = "The upload expired. Please upload the file again."
	messageInternal = "Something went wrong reading this file. Please try again."
)

var activeStatuses = []string{statusUploaded, statusParsing, statusRunning}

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
	ctx = types.WithUserID(ctx, a.UserID)

	work, err := w.claim(ctx, a)
	if ierr.Is(err, ierr.CodeNotFound) {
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

	err := db.WithGroupTx(ctx, w.service.pool, func(ctx context.Context) error {
		loaded, err := w.service.repo.Lock(ctx, a.ImportID)
		if err != nil {
			return err
		}

		if loaded.Status != statusUploaded && loaded.Status != statusParsing {
			return nil
		}

		work = *loaded

		_, err = w.service.repo.Update(ctx, a.ImportID, domain.Changes{Status: new(statusParsing), Error: new("")})

		return err
	})
	if err != nil {
		return nil, err
	}

	return &work, nil
}

func (w *ImportFileWorker) fail(ctx context.Context, a jobs.ImportFile, work domain.Work, message string) error {
	if _, err := w.service.repo.Update(ctx, a.ImportID, domain.Changes{Status: new(statusFailed), Error: &message}); err != nil {
		return err
	}

	w.service.logger.Warn("import_failed", zap.String("import_id", a.ImportID), zap.String(keyPlatform, work.Platform), zap.String("reason", message))
	w.service.analytics.Track(ctx, "import_finished", map[string]any{keyPlatform: work.Platform, "count": 0, "failed": 0})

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

	err := db.WithGroupTx(ctx, w.service.pool, func(ctx context.Context) error {
		t = tally{}

		if err := w.insertItems(ctx, a, entries, &t); err != nil {
			return err
		}

		if err := w.fileFolders(ctx, entries, &t); err != nil {
			return err
		}

		_, err := w.service.repo.Update(ctx, a.ImportID, domain.Changes{Status: new(statusRunning), Total: &t.inserted})

		return err
	})

	return t, err
}

func (w *ImportFileWorker) insertItems(ctx context.Context, a jobs.ImportFile, entries []entry, t *tally) error {
	for _, batch := range lo.Chunk(entries, itemBatch) {
		rows := lo.Map(batch, func(e entry, _ int) items.NewItem {
			return items.NewItem{
				ID: types.GenerateUIDWithPrefix(types.PrefixItem), URL: e.post.URL, CanonicalURL: e.canonical,
				Platform: e.post.Platform, Columns: items.ColumnsOf(e.post),
			}
		})

		placed, err := w.service.repo.AddItems(ctx, a.ImportID, rows)
		if err != nil {
			return err
		}

		restored := lo.CountBy(placed, func(p domain.Placed) bool { return p.Restored })
		t.restored += restored
		t.inserted += len(placed) - restored
	}

	return nil
}

func (w *ImportFileWorker) fileFolders(ctx context.Context, entries []entry, t *tally) error {
	links := lo.FlatMap(entries, func(e entry, _ int) []domain.FolderLink {
		return lo.Map(e.post.Collections, func(c string, _ int) domain.FolderLink {
			return domain.FolderLink{Folder: c, CanonicalURL: e.canonical}
		})
	})
	if len(links) == 0 {
		return nil
	}

	names := lo.Map(
		lo.UniqBy(links, func(l domain.FolderLink) string { return strings.ToLower(l.Folder) }),
		func(l domain.FolderLink, _ int) string { return l.Folder },
	)
	t.collections = len(names)

	if err := w.service.folders.CreateMissing(ctx, names, collections.AddedByImport); err != nil {
		return err
	}

	for _, batch := range lo.Chunk(links, linkBatch) {
		if err := w.service.repo.LinkItems(ctx, batch); err != nil {
			return err
		}
	}

	return nil
}

func (w *ImportFileWorker) cleanup(ctx context.Context, a jobs.ImportFile) {
	if err := w.service.store.Delete("imports/" + a.ImportID + "/"); err != nil {
		w.service.logger.Warn("import_upload_cleanup_failed", zap.String("import_id", a.ImportID), zap.Error(err))
	}

	if _, err := w.service.repo.Update(ctx, a.ImportID, domain.Changes{UploadPath: new("")}); err != nil {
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
